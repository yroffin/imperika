"""Makes the people of Imperika with Blender and MPFB (ADR 0021). See README.md.

blender -b --python-exit-code 1 --python make.py -- <downloads> <out.glb> [<folder for a look>]

All come from the same body: they share the faces, the suit and its pictures. Each has their own shape, skin and walk.
"""
import glob
import os
import sys
import tempfile

import bmesh
import bpy
import numpy as np
from mathutils import Matrix, Vector
from mathutils.bvhtree import BVHTree

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
sys.dont_write_bytecode = True
import walk  # noqa: E402
from fewer import fewer  # noqa: E402
from glb import Glb  # noqa: E402
from bl_ext.user_default.mpfb.services.humanservice import HumanService  # noqa: E402
from bl_ext.user_default.mpfb.services.targetservice import TargetService  # noqa: E402

DOWNLOADS, OUT, *LOOK = sys.argv[sys.argv.index("--") + 1:]
WORK = LOOK[0] if LOOK else tempfile.mkdtemp()

# Two women and two men. Tall is in the tiles of the 3D view: 0.85 is 1.70 m. The page knows who wears which haircut.
PEOPLE = [
    {"shape": {"gender": 0.0, "age": 0.55, "muscle": 0.58, "weight": 0.44, "height": 0.55, "proportions": 0.75}, "tall": 0.845,
     "origins": {"asian": 0.1, "caucasian": 0.8, "african": 0.1}, "skin": "young_caucasian_female", "brows": "eyebrow010",
     "hair": ["ponytail01", "bob02"]},
    {"shape": {"gender": 1.0, "age": 0.62, "muscle": 0.6, "weight": 0.47, "height": 0.5, "proportions": 0.75}, "tall": 0.88,
     "origins": {"asian": 0.1, "caucasian": 0.8, "african": 0.1}, "skin": "middleage_caucasian_male", "brows": "eyebrow012",
     "hair": ["short02", "short01"]},
    {"shape": {"gender": 0.0, "age": 0.58, "muscle": 0.6, "weight": 0.47, "height": 0.58, "proportions": 0.75}, "tall": 0.835,
     "origins": {"asian": 0.25, "caucasian": 0.25, "african": 0.5}, "skin": "young_african_female", "brows": "eyebrow005",
     "hair": ["braid01"]},
    {"shape": {"gender": 1.0, "age": 0.55, "muscle": 0.62, "weight": 0.45, "height": 0.48, "proportions": 0.75}, "tall": 0.865,
     "origins": {"asian": 0.55, "caucasian": 0.25, "african": 0.2}, "skin": "young_asian_male", "brows": "eyebrow001",
     "hair": ["short04"]},
]
FACES = {"body": 5000, "suit": 7000, "eyes": 500, "shoes": 900}
HAIR_FACES = 2400
# What is left of them from afar.
FAR_BODY, FAR_HAIR = 3900, 1000
DRAFT = "DRAFT" in os.environ  # quick and coarse, to try something
HALF = 2 if DRAFT else 1
# The sides of the pictures: the suit and what goes with it, the skin of each, their hair.
SUIT_SIZE, SKIN_SIZE, HAIR_SIZE = 2048 // HALF, 1024 // HALF, 768
# Whose colour a point takes. The page knows the same list: TONE in web/src/render/people.ts.
OWN, SUIT, SKIN, BOOTS, LIGHT, PERSONAL, HAIR = range(7)

scene = bpy.context.scene
for one in list(bpy.data.objects):
    bpy.data.objects.remove(one)


def only(*objects):
    bpy.ops.object.select_all(action="DESELECT")
    for one in objects:
        one.select_set(True)
    bpy.context.view_layer.objects.active = objects[-1]


def places(mesh):
    out = np.empty(len(mesh.vertices) * 3)
    mesh.vertices.foreach_get("co", out)
    return out.reshape(-1, 3)


def move(mesh, points):
    mesh.vertices.foreach_set("co", points.ravel())
    mesh.update()


def triangles(mesh):
    return sum(len(face.vertices) - 2 for face in mesh.polygons)


def picture_of(one):
    """The picture of colours of an asset, as numbers from 0 to 1, evenly spaced for the eye."""
    image = next(n.image for n in one.data.materials[0].node_tree.nodes if n.type == "TEX_IMAGE" and n.name == "diffuseTexture")
    out = np.empty(len(image.pixels), "f")
    image.pixels.foreach_get(out)
    return out.reshape(image.size[1], image.size[0], 4)


linear = lambda c: np.where(c <= 0.04045, c / 12.92, ((c + 0.055) / 1.055) ** 2.4)  # noqa: E731
even = lambda c: np.where(c <= 0.0031308, c * 12.92, 1.055 * c ** (1 / 2.4) - 0.055)  # noqa: E731


def image_from(name, pixels, colour=True):
    image = bpy.data.images.new(name, pixels.shape[1], pixels.shape[0], alpha=True)
    image.colorspace_settings.name = "sRGB" if colour else "Non-Color"
    image.alpha_mode = "CHANNEL_PACKED"
    image.pixels.foreach_set(pixels.astype("f").ravel())
    image.update()
    return image


def image_of_skin(one):
    """Only what differs from the usual skin: its colour comes from the theme."""
    pixels = picture_of(one).copy()
    uv = np.empty(len(one.data.loops) * 2)
    one.data.uv_layers[0].data.foreach_get("uv", uv)
    uv = np.clip(uv.reshape(-1, 2), 0, 0.9999)
    rows, columns = (uv[:, 1] * pixels.shape[0]).astype(int), (uv[:, 0] * pixels.shape[1]).astype(int)
    mean = np.median(linear(pixels[rows, columns, :3]), axis=0)
    against = np.maximum(linear(pixels[..., :3]) / mean, 1e-4)
    bright = against @ (0.35, 0.5, 0.15)
    pixels[..., :3] = even(np.clip((bright[..., None] ** 0.65 * against ** 0.35) * 0.5, 0, 1))
    return image_from("skin", pixels)


def weights(one, names):
    """How much each point follows each bone."""
    table = np.zeros((len(one.data.vertices), len(names)))
    known = {g.index: names.index(g.name) for g in one.vertex_groups if g.name in names}
    for i, vertex in enumerate(one.data.vertices):
        for g in vertex.groups:
            if g.group in known:
                table[i, known[g.group]] = g.weight
    total = table.sum(1, keepdims=True)
    assert (total > 0).all(), f"{one.name}: points follow no bone"
    return table / total


def follow(points, table, matrices):
    all4 = np.c_[points, np.ones(len(points))]
    return np.einsum("vb,bij,vj->vi", table, matrices, all4)[:, :3]


def neighbours(mesh):
    pairs = np.empty(len(mesh.edges) * 2, int)
    mesh.edges.foreach_get("vertices", pairs)
    a, b = pairs.reshape(-1, 2).T
    return np.r_[a, b], np.r_[b, a], np.bincount(pairs, minlength=len(mesh.vertices))[:, None]


def evened(values, mesh, share, times):
    a, b, count = neighbours(mesh)
    for _ in range(times):
        total = np.zeros_like(values)
        np.add.at(total, a, values[b])
        values = values + share * (total / count - values)
    return values


def without(mesh, chosen, context):
    """Takes points or faces away."""
    cut = bmesh.new()
    cut.from_mesh(mesh)
    of = cut.verts if context == "VERTS" else cut.faces
    of.ensure_lookup_table()
    bmesh.ops.delete(cut, geom=[of[i] for i in np.flatnonzero(chosen)], context=context)
    cut.to_mesh(mesh)
    cut.free()


def box(at, size, tone, round_=0.012):
    bpy.ops.mesh.primitive_cube_add(size=1, location=at)
    one = bpy.context.object
    one.scale = size
    bpy.ops.object.transform_apply(location=True, scale=True)
    only(one)
    bevel = one.modifiers.new("round", "BEVEL")
    bevel.width, bevel.segments = round_, 2
    bpy.ops.object.modifier_apply(modifier="round")
    bpy.ops.object.shade_auto_smooth()
    for each in list(one.modifiers):
        bpy.ops.object.modifier_apply(modifier=each.name)
    one.vertex_groups.new(name="spine_03").add(range(len(one.data.vertices)), 1, "REPLACE")
    one["tone"], one["shine"] = tone, 90
    return one


def modelled(who):
    """One of the people in full detail, standing: arms down, hands half closed."""
    shape = TargetService.get_default_macro_info_dict()
    shape.update(who["shape"], race=who["origins"])
    body = HumanService.create_human(macro_detail_dict=shape)
    # Calm faces: as they come, they frown.
    for name, share in (("mouth/mouth-angles-up", 0.35), ("eyebrows/eyebrows-angle-up", 0.45), ("eyebrows/eyebrows-trans-up", 0.25)):
        TargetService.load_target(body, TargetService.target_full_path(name.split("/")[1]), weight=share, name=name.split("/")[1])
    rig = HumanService.add_builtin_rig(body, "game_engine")
    HumanService.set_character_skin(f"{DOWNLOADS}/system/skins/{who['skin']}/{who['skin']}.mhmat", body, skin_type="MAKESKIN")

    def wear(folder, kind):
        return HumanService.add_mhclo_asset(glob.glob(f"{DOWNLOADS}/{folder}/*.mhclo")[0], body, asset_type=kind, subdiv_levels=0)

    parts = {
        "eyes": wear("system/eyes/high-poly", "Eyes"),
        "brows": wear(f"system/eyebrows/{who['brows']}", "Eyebrows"),
        "lashes": wear("system/eyelashes/eyelashes02", "Eyelashes"),
        **{name: wear(f"system/hair/{name}", "Hair") for name in who["hair"]},
        "suit": wear("suits/clothes/elvs_racing_fire_suit_female1", "Clothes"),
        "shoes": wear("system/clothes/shoes03", "Clothes"),
        "body": body,
    }
    only(body)
    TargetService.bake_targets(body)
    for one in [m for m in body.modifiers if m.type == "MASK"]:
        bpy.ops.object.modifier_apply(modifier=one.name)
    # The outside of an eye is clear, and we draw nothing clear: only what is under it is kept.
    eyes = parts["eyes"].data
    clear = picture_of(parts["eyes"])[..., 3]
    middles = [np.mean([eyes.uv_layers[0].data[i].uv for i in face.loop_indices], axis=0) for face in eyes.polygons]
    without(eyes, [clear[int(v % 1 * clear.shape[0]), int(u % 1 * clear.shape[1])] < 0.5 for u, v in middles], "FACES")

    bones = {b.name: (b.parent.name if b.parent else None, np.array(b.head_local), np.array(b.tail_local)) for b in rig.data.bones}
    names = list(bones)
    soles, top = places(parts["shoes"].data), places(parts[who["hair"][0]].data)[:, 2].max()
    ground = soles[:, 2].min()
    person = walk.Body(bones, top - ground, ground, soles[:, 1].max())
    at_first = {name: places(one.data) for name, one in parts.items()}
    standing = person.pose()
    stand = np.array([standing[n] for n in names])
    for name, one in parts.items():
        move(one.data, follow(at_first[name], weights(one, names), stand))
    # Shoulders are rounded once the arms are down.
    suit = parts["suit"].data
    high = {side: walk.at(standing["upperarm_" + side], bones["upperarm_" + side][1]) for side in "lr"}
    points = places(suit)
    near = np.max([np.clip(1 - (np.linalg.norm(points - (t + (0, 0, 0.03)), axis=1) / 0.17) ** 2, 0, 1) for t in high.values()], axis=0)
    move(suit, evened(points, suit, 0.5 * near[:, None], 10))
    for one in parts.values():
        for each in list(one.modifiers):
            one.modifiers.remove(each)
        one.parent = None
        one.matrix_world = Matrix()
    # Their size on the deck, and steps as long as the page counts them: 1.40 m for all.
    scale = who["tall"] / (places(parts[who["hair"][0]].data)[:, 2].max() - ground)
    person.stride = walk.TWO_STEPS / 2 / scale
    while True:
        person.reach = 0
        moments = [person.pose(i / walk.FRAMES) for i in range(walk.FRAMES)]
        if person.reach <= 0.985:
            break
        person.sink += 0.003  # legs a little short for these steps: they bend a little more
    print("PERSON", who["skin"], "scale", round(scale, 4), "sink", round(person.sink, 3), flush=True)
    return {"who": who, "parts": parts, "bones": bones, "names": names, "at_first": at_first, "standing": standing, "moments": moments,
            "resting": [person.pose(rest=i / walk.RESTING) for i in range(walk.RESTING)],
            "high": high["l"][2], "scale": scale, "ground": ground, "gear": packed(parts["suit"].data, high["l"][2], 0.88 if who["shape"]["gender"] < 0.5 else 0.98)}


def packed(suit, high, k):
    """The backpack and the small box on the chest."""
    points = places(suit)
    back = points[(abs(points[:, 0]) < 0.1) & (points[:, 2] > high - 0.35) & (points[:, 2] < high - 0.02), 1].max()
    chest = points[(points[:, 0] < -0.04) & (points[:, 0] > -0.1) & (abs(points[:, 2] - high + 0.125) < 0.03), 1].min()
    middle = high - 0.17
    return [
        box((0, back + 0.03, middle), (0.25 * k, 0.07, 0.36 * k), BOOTS, 0.02),
        box((0, back + 0.068, middle + 0.02), (0.21 * k, 0.05, 0.27 * k), SUIT, 0.02),
        box((0, back + 0.095, middle + 0.10 * k), (0.212 * k, 0.006, 0.018), PERSONAL, 0.002),
        box((-0.115 * k, back + 0.05, middle - 0.03), (0.035, 0.05, 0.25 * k), BOOTS, 0.014),
        box((0.115 * k, back + 0.05, middle - 0.03), (0.035, 0.05, 0.25 * k), BOOTS, 0.014),
        box((0.03 * k, back + 0.096, middle - 0.05), (0.05, 0.006, 0.012), LIGHT, 0.002),
        box((-0.075 * k, chest - 0.004, high - 0.125), (0.07, 0.022, 0.045), BOOTS, 0.006),
        box((-0.06 * k, chest - 0.016, high - 0.118), (0.022, 0.003, 0.006), LIGHT, 0.001),
    ]


# ---- the people in full detail
people = [modelled(who) for who in PEOPLE]
first = people[0]
bones, names = first["bones"], first["names"]
shoulder = bones["upperarm_l"][1]
# What the suit hides is not kept, or it would come through. The same points for all: they have the same faces.
skin_points = first["at_first"]["body"]
# Along the arm, for it is bent: how far a point is behind the wrist.
behind = np.full(len(skin_points), -1.0)
for side, half in (("l", skin_points[:, 0] > 0), ("r", skin_points[:, 0] < 0)):
    elbow, wrist = bones["lowerarm_" + side][1], bones["hand_" + side][1]
    along = (wrist - elbow) / np.linalg.norm(wrist - elbow)
    behind[half] = ((wrist - skin_points) @ along)[half]
low = skin_points[:, 2] < shoulder[2] + 0.02
hidden = low & (behind > 0.03)
# What is left of the arm goes into the sleeve: thinner there, or it would come through its folds.
inside = np.clip((behind - 0.002) / 0.015, 0, 1) * low
for one in people:
    skin = places(one["parts"]["body"].data)
    for side, half in (("l", skin_points[:, 0] > 0), ("r", skin_points[:, 0] < 0)):
        elbow, wrist = (walk.at(one["standing"][name + side], one["bones"][name + side][1]) for name in ("lowerarm_", "hand_"))
        along = (wrist - elbow) / np.linalg.norm(wrist - elbow)
        middle = elbow + ((skin - elbow) @ along)[:, None] * along
        skin += (0.4 * inside * half)[:, None] * (middle - skin)
    move(one["parts"]["body"].data, skin)
    without(one["parts"]["body"].data, hidden, "VERTS")
fine = first["parts"]["suit"]
# Where each point of the suit was modelled, without its folds: colours follow it, and their edges stay straight.
# Evened then swollen back, many times: folds go, and the shape does not shrink.
unfolded = first["at_first"]["suit"]
for _ in range(150):
    unfolded = evened(evened(unfolded, fine.data, 0.5, 1), fine.data, -0.52, 1)
fine.data.attributes.new("flat", "FLOAT_VECTOR", "POINT").data.foreach_set("vector", unfolded.ravel())
# The lips: their colour does not come from the skin alone.
body = first["parts"]["body"]
slot = next(i for i, m in enumerate(body.data.materials) if m.name.endswith("lips"))
red = np.zeros(len(body.data.vertices))
for face in body.data.polygons:
    if face.material_index == slot:
        red[list(face.vertices)] = 1
body.data.attributes.new("lips", "FLOAT", "POINT").data.foreach_set("value", red)


# ---- fewer faces: made on the first, then carried to the others
def lighter(one, most, even_sides=False):
    light = one.copy()
    light.data = one.data.copy()
    scene.collection.objects.link(light)
    now = triangles(light.data)
    if now > most:
        only(light)
        fewer = light.modifiers.new("fewer", "DECIMATE")
        fewer.ratio, fewer.use_symmetry = most / now, even_sides
        bpy.ops.object.modifier_apply(modifier="fewer")
    # Only triangles: a face of four points could be cut one way to be painted, and the other way to be drawn.
    cut = bmesh.new()
    cut.from_mesh(light.data)
    bmesh.ops.triangulate(cut, faces=cut.faces)
    cut.to_mesh(light.data)
    cut.free()
    only(light)
    bpy.ops.object.shade_smooth()
    return light


def carried(light, model, others):
    """Where the points of a light part of the first go on the others: each keeps its place on the same face."""
    points, faces = places(model.data), []
    for face in model.data.polygons:
        v = list(face.vertices)
        faces += [(v[0], v[i], v[i + 1]) for i in range(1, len(v) - 1)]
    faces = np.array(faces)
    tree = BVHTree.FromPolygons(points.tolist(), faces.tolist())
    mine = places(light.data)
    found = [tree.find_nearest(Vector(p)) for p in mine]
    corner = faces[[f[2] for f in found]]
    a, b, c = (points[corner[:, i]] for i in range(3))
    near = np.array([f[0] for f in found])
    area = lambda p, q, r: np.linalg.norm(np.cross(q - p, r - p), axis=1)  # noqa: E731
    share = np.c_[area(near, b, c), area(near, c, a), area(near, a, b)] + 1e-15
    share /= share.sum(1, keepdims=True)
    out = [mine]
    for other in others:
        there = other if isinstance(other, np.ndarray) else places(other.data)
        assert len(there) == len(points), "not the same points"
        out.append(np.einsum("vk,vkj->vj", share, there[corner]) + mine - near)
    return out


light, shapes = {}, {}
for name, most in FACES.items():
    model = first["parts"][name]
    light[name] = lighter(model, most, name in ("body", "suit"))
    shapes[name] = carried(light[name], model, [p["parts"][name] for p in people[1:]])
# Arms away from the body, where the suit is painted: else a sleeve leaves its colour on the hip it touches.
apart, even_places = carried(light["suit"], fine, [first["at_first"]["suit"], unfolded])[1:]
light["suit"].data.attributes["flat"].data.foreach_set("vector", even_places.ravel())
for i, one in enumerate(first["gear"]):
    light[f"gear{i}"] = one
    shapes[f"gear{i}"] = [places(p["gear"][i].data) for p in people]
for name, tone, shine in (("body", SKIN, 125), ("eyes", OWN, 40), ("suit", SUIT, 180), ("shoes", BOOTS, 105)):
    light[name]["tone"], light[name]["shine"] = tone, shine

# ---- two sheets: one for the skin and the eyes, one for all that is worn alike
bare = [light["body"], light["eyes"]]
worn = [one for name, one in light.items() if name not in ("body", "eyes")]
for one in worn:
    if one is not light["suit"] and one is not light["shoes"]:
        only(one)
        bpy.ops.object.mode_set(mode="EDIT")
        bpy.ops.mesh.select_all(action="SELECT")
        bpy.ops.uv.smart_project()
        bpy.ops.object.mode_set(mode="OBJECT")
for sheet in (bare, worn):
    for one in sheet:
        one.data.uv_layers.active = one.data.uv_layers.new(name="sheet")
    for step in ("even", "pack"):
        only(*sheet)
        bpy.ops.object.mode_set(mode="EDIT")
        bpy.ops.mesh.select_all(action="SELECT")
        bpy.ops.uv.select_all(action="SELECT")
        bpy.ops.uv.average_islands_scale() if step == "even" else bpy.ops.uv.pack_islands(margin=0.004, rotate=True)
        bpy.ops.object.mode_set(mode="OBJECT")
        if step == "pack":
            continue
        for one in sheet:
            uv, corner = np.empty(len(one.data.loops) * 2), np.empty(len(one.data.loops), int)
            one.data.uv_layers["sheet"].data.foreach_get("uv", uv)
            one.data.loops.foreach_get("vertex_index", corner)
            grow = np.full(len(corner), 1.0)
            if one is light["body"]:  # hands need less than the face
                grow[places(one.data)[corner, 2] < first["high"] - 0.1] = 0.6
            elif one in worn and one is not light["suit"]:
                grow[:] = 0.7
            one.data.uv_layers["sheet"].data.foreach_set("uv", (uv.reshape(-1, 2) * grow[:, None]).ravel())


# ---- what is painted
class Paint:
    """A material that gives a light of its own, to be baked: its details, its masks or its relief."""

    def __init__(self, name):
        self.material = bpy.data.materials.new(name)
        self.material.use_nodes = True
        self.nodes, self.links = self.material.node_tree.nodes, self.material.node_tree.links
        self.nodes.clear()
        self.out = self.nodes.new("ShaderNodeOutputMaterial")
        self.light, self.relief = self.nodes.new("ShaderNodeEmission"), self.nodes.new("ShaderNodeBsdfDiffuse")

    def math(self, op, a, b=0.0, c=0.0):
        node = self.nodes.new("ShaderNodeMath")
        node.operation = op
        for socket, value in zip(node.inputs, (a, b, c)):
            self.put(value, socket)
        return node.outputs[0]

    def put(self, value, socket):
        if isinstance(value, (int, float, np.floating, tuple)):
            socket.default_value = value
        else:
            self.links.new(value, socket)

    def step(self, value, edge, wide=0.0012):
        return self.math("ADD", self.math("MULTIPLY", self.math("SUBTRACT", value, edge), 1 / (2 * wide)), 0.5)

    def inside(self, value, low, high, wide=0.0012):
        return self.both(self.kept(self.step(value, low, wide)), self.math("SUBTRACT", 1.0, self.kept(self.step(value, high, wide))))

    def kept(self, value):
        return self.math("MINIMUM", self.math("MAXIMUM", value, 0.0), 1.0)

    def both(self, a, b):
        return self.math("MULTIPLY", a, b)

    def either(self, *many):
        out = many[0]
        for one in many[1:]:
            out = self.math("MAXIMUM", out, one)
        return out

    def shade(self, far=0.07):
        node = self.nodes.new("ShaderNodeAmbientOcclusion")
        node.inputs["Distance"].default_value, node.samples = far, 16
        return self.math("POWER", node.outputs["AO"], 0.8)

    def colours(self, r, g, b):
        node = self.nodes.new("ShaderNodeCombineColor")
        for socket, value in zip(node.inputs, (r, g, b)):
            self.put(value, socket)
        return node.outputs[0]

    def times(self, colour, share):
        node = self.nodes.new("ShaderNodeVectorMath")
        node.operation = "SCALE"
        self.links.new(colour, node.inputs[0])
        self.put(share, node.inputs["Scale"])
        return node.outputs[0]

    def show(self, what):
        if what == "relief":
            self.links.new(self.relief.outputs[0], self.out.inputs[0])
        else:
            for link in list(self.light.inputs["Color"].links):
                self.links.remove(link)
            self.put(getattr(self, what), self.light.inputs["Color"])
            self.links.new(self.light.outputs[0], self.out.inputs[0])

    def bump(self, height, distance, strength=1.0):
        node = self.nodes.new("ShaderNodeBump")
        node.inputs["Distance"].default_value, node.inputs["Strength"].default_value = distance, strength
        self.links.new(height, node.inputs["Height"])
        self.links.new(node.outputs[0], self.relief.inputs["Normal"])


def pictured(name, image, layer, relief=0.0, far=0.07, share=1.0):
    paint = Paint(name)
    uv, tex = paint.nodes.new("ShaderNodeUVMap"), paint.nodes.new("ShaderNodeTexImage")
    uv.uv_map, tex.image = layer, image
    paint.links.new(uv.outputs[0], tex.inputs[0])
    paint.detail = paint.times(tex.outputs[0], paint.math("MULTIPLY", paint.shade(far), share))
    paint.masks = paint.pieces = (0.0, 0.0, 0.0, 1.0)
    if relief:
        paint.bump(tex.outputs[0], relief)
    return paint


def plain(name):
    paint = Paint(name)
    grey = paint.math("MULTIPLY", paint.shade(), 0.5)
    paint.detail, paint.masks = paint.colours(grey, grey, grey), (0.0, 0.0, 0.0, 1.0)
    paint.pieces = paint.masks
    return paint


def cloth():
    """The suit: green for the person's own colour, blue for charcoal, red for what is dark and flat."""
    p = Paint("cloth")
    node, split = p.nodes.new("ShaderNodeAttribute"), p.nodes.new("ShaderNodeSeparateXYZ")
    node.attribute_name = "flat"
    p.links.new(node.outputs["Vector"], split.inputs[0])
    side, z = p.math("ABSOLUTE", split.outputs[0]), split.outputs[2]
    hip, knee = bones["pelvis"][1][2], bones["calf_l"][1][2]
    out, elbow = shoulder[0], bones["lowerarm_l"][1][0]
    torso = p.both(p.kept(p.step(side, 0.13)), p.kept(p.step(z, hip + 0.095)))
    outside = lambda a, b: p.both(torso, p.inside(side, a, b))  # noqa: E731
    # The stripe of each leg follows its bones, on the outside.
    joints = [bones[name][1] for name in ("thigh_l", "calf_l", "foot_l")]

    def middle_of_leg(axis):
        value = joints[0][axis]
        for above, under in zip(joints, joints[1:]):
            down = p.kept(p.math("MULTIPLY", p.math("SUBTRACT", above[2], z), 1 / (above[2] - under[2])))
            value = p.math("ADD", value, p.math("MULTIPLY", down, under[axis] - above[axis]))
        return value
    ahead = p.math("SUBTRACT", split.outputs[1], middle_of_leg(1))
    stripe = p.both(p.both(p.inside(ahead, -0.032, 0.032), p.kept(p.step(side, middle_of_leg(0)))), p.inside(z, 0.0, hip + 0.125))
    # The collar and the belt are pieces of their own on the sheet of the garment.
    sheet, spot = p.nodes.new("ShaderNodeUVMap"), p.nodes.new("ShaderNodeSeparateXYZ")
    sheet.uv_map = garment
    p.links.new(sheet.outputs[0], spot.inputs[0])
    piece = lambda left, right, low, up: p.both(p.inside(spot.outputs[0], left, right, 1e-4), p.inside(spot.outputs[1], low, up, 1e-4))  # noqa: E731
    collar, belt = piece(0.066, 0.341, 0.609, 0.654), piece(0.660, 0.686, 0.003, 0.471)
    not_hips = p.kept(p.step(z, shoulder[2] - 0.12))  # nor under the arms
    personal = p.both(outside(out - 0.022, out + 0.062), not_hips)
    charcoal = p.either(outside(elbow - 0.02, 9.0), p.inside(z, knee - 0.075, knee + 0.095), stripe)
    strap = p.either(
        p.both(p.inside(side, 0.066, 0.094), p.inside(z, hip + 0.115, 9.0)),
        p.both(p.inside(z, shoulder[2] - 0.165, shoulder[2] - 0.143), p.kept(p.math("SUBTRACT", 1.0, p.step(side, 0.094)))),
    )
    ankle = p.math("SUBTRACT", 1.0, p.kept(p.step(z, 0.135)))
    line = lambda value, edge, wide=0.0022: p.inside(value, edge - wide, edge + wide, 0.0008)  # noqa: E731
    seams = p.either(
        p.both(line(side, 0.0, 0.0028), p.kept(p.step(z, hip - 0.05))),
        line(z, knee - 0.075), line(z, knee + 0.095), line(z, 0.135),
        p.both(p.both(torso, not_hips), p.either(line(side, out - 0.022), line(side, out + 0.062))), p.both(torso, line(side, elbow - 0.02)),
    )
    dark = p.either(strap, ankle, p.math("MULTIPLY", seams, 0.8))
    grey = p.math("MULTIPLY", p.shade(0.045), 0.5)
    p.detail, p.masks, p.pieces = p.colours(grey, grey, grey), p.colours(dark, personal, charcoal), p.colours(belt, collar, 0.0)
    noise = p.nodes.new("ShaderNodeTexNoise")
    noise.inputs["Scale"].default_value, noise.inputs["Detail"].default_value = 26, 3
    p.links.new(node.outputs["Vector"], noise.inputs["Vector"])
    height = p.math("MULTIPLY", noise.outputs[0], 1.3)
    p.bump(height, 0.0035)
    return p


garment = fine.data.uv_layers[0].name
under = {name: light[name].data.uv_layers[0].name for name in ("body", "eyes")}


def skins(image):
    skin = pictured("skin", image, under["body"])
    lips, tint = skin.nodes.new("ShaderNodeAttribute"), skin.nodes.new("ShaderNodeVectorMath")
    lips.attribute_name, tint.operation = "lips", "MULTIPLY"
    skin.links.new(skin.detail, tint.inputs[0])
    fade = lambda to: skin.math("SUBTRACT", 1.0, skin.math("MULTIPLY", lips.outputs["Fac"], 1 - to))  # noqa: E731
    skin.links.new(skin.colours(fade(0.9), fade(0.66), fade(0.66)), tint.inputs[1])
    skin.detail = tint.outputs[0]
    return skin


scene.render.engine = "CYCLES"
scene.cycles.device, scene.cycles.samples, scene.cycles.use_denoising = "CPU", 1 if DRAFT else 4, False
for one in bpy.data.objects:
    one.hide_render = True


def baked(sheet, what, paints):
    """Paints parts on a sheet: (what is painted, how, the part in full detail if there is one)."""
    for one, paint, model in paints:
        for each in {one, model} - {None}:
            each.data.materials.clear()
            each.data.materials.append(paint.material)
            each.data.polygons.foreach_set("material_index", np.zeros(len(each.data.polygons), int))
        target = paint.nodes.new("ShaderNodeTexImage")
        target.image = sheet
        paint.nodes.active = target
        paint.show(what)
        shown = {one, model or one}
        for each in shown:
            each.hide_render = False
        only(*([model, one] if model else [one]))
        bpy.ops.object.bake(type="NORMAL" if what == "relief" else "EMIT", use_clear=False, margin=6,
                            use_selected_to_active=bool(model), cage_extrusion=0.012, max_ray_distance=0.04)
        for each in shown:
            each.hide_render = True
        paint.nodes.remove(target)
    return sheet


def blank(name, size, colour, grey=(0.5, 0.5, 0.5, 1)):
    sheet = bpy.data.images.new(name, size, size)
    sheet.colorspace_settings.name = "sRGB" if colour else "Non-Color"
    sheet.generated_color = grey
    return sheet


# The eyes are picked before their pictures go with their materials.
eyes_of = [image_from("eyes", picture_of(p["parts"]["eyes"])) for p in people]
skin_of = [image_of_skin(p["parts"]["body"]) for p in people]
grown = {}  # the pictures of what grows: read now, for the same reason
for p in people:
    for name in ("brows", "lashes", *p["who"]["hair"]):
        grown[id(p), name] = picture_of(p["parts"][name])
suits = [(light["suit"], cloth(), fine)] + [(one, plain(one.name), None) for one in worn if one is not light["suit"]]
lines, pieces = (np.empty(SUIT_SIZE * SUIT_SIZE * 4, "f") for _ in range(2))
arms_down = places(fine.data)
move(fine.data, first["at_first"]["suit"])
move(light["suit"].data, apart)
sheets = {
    "detail": baked(blank("detail", SUIT_SIZE, True), "detail", suits),
    # Lines are drawn on the light suit itself, or they would wave. Only what is a piece of the garment comes from the fine one.
    "masks": baked(blank("masks", SUIT_SIZE, False, (0, 0, 0, 1)), "masks", [(one, paint, None) for one, paint, _ in suits]),
    "pieces": baked(blank("pieces", SUIT_SIZE, False, (0, 0, 0, 1)), "pieces", suits),
    "relief": baked(blank("relief", SUIT_SIZE // 2, False, (0.5, 0.5, 1, 1)), "relief", suits),
}


def mended(one, sheet):
    """Faces the painting left blank, very few, take the colours of the one beside them."""
    mesh, size = one.data, sheet.size[0]
    grey = np.empty(size * size * 4, "f")
    sheet.pixels.foreach_get(grey)
    grey = grey.reshape(size, size, 4)[..., 0]
    uv = np.empty(len(mesh.loops) * 2)
    mesh.uv_layers["sheet"].data.foreach_get("uv", uv)
    uv = uv.reshape(-1, 2)
    corners = np.array([list(face.loop_indices) for face in mesh.polygons])
    points = np.array([list(face.vertices) for face in mesh.polygons])
    middles = uv[corners].mean(1)
    # Looked at in seven places: a part left blank is enough to be seen.
    spots = [np.full(3, 1 / 3), *(np.roll((0.7, 0.15, 0.15), k) for k in range(3)), *(np.roll((0.1, 0.45, 0.45), k) for k in range(3))]
    at = np.clip((np.stack([np.einsum("k,fkj->fj", spot, uv[corners]) for spot in spots]) * size).astype(int), 0, size - 1)
    blank_ = (abs(grey[at[..., 1], at[..., 0]] - 0.5) < 0.015).sum(0) >= 1
    print("MENDED", int(blank_.sum()), "of", len(blank_), flush=True)
    while blank_.any():  # from the edges in
        found = {}
        for face in np.flatnonzero(blank_):
            beside = np.flatnonzero((np.isin(points, points[face]).sum(1) == 2) & ~blank_)
            if len(beside):
                together = [sum(np.abs(uv[corners[face]] - spot).sum(1).min() < 1e-6 for spot in uv[corners[other]]) for other in beside]
                found[face] = middles[beside[int(np.argmax(together))]]
        assert found, "blank faces with nothing painted beside them"
        for face, spot in found.items():
            # Very small there, but not a point: the relief needs to know which way is up.
            uv[corners[face]] = spot + 0.05 * (uv[corners[face]] - middles[face])
            middles[face] = spot
            blank_[face] = False
    mesh.uv_layers["sheet"].data.foreach_set("uv", uv.ravel())


mended(light["suit"], sheets["detail"])
move(fine.data, arms_down)
move(light["suit"].data, shapes["suit"][0])
sheets["masks"].pixels.foreach_get(lines)
sheets.pop("pieces").pixels.foreach_get(pieces)
lines, pieces = lines.reshape(-1, 4), pieces.reshape(-1, 4)
lines[:, 0] *= 1 - pieces[:, 1]  # no strap over the collar
sheets["masks"].pixels.foreach_set(np.maximum(lines, pieces).ravel())
print("BAKED suit", flush=True)
for i, (skin, eyes) in enumerate(zip(skin_of, eyes_of)):
    for name in ("body", "eyes"):  # shades follow the shape of each
        move(light[name].data, shapes[name][i])
    sheets[f"skin-{i + 1}"] = baked(blank("skin", SKIN_SIZE, True), "detail", [
        (light["body"], skins(skin), None), (light["eyes"], pictured("eyes", eyes, under["eyes"], 0, 0.004, 0.5), None)])
print("BAKED skins", flush=True)


# ---- the hair, with what grows on the face: one sheet for each haircut, with holes
def lay(hairs, pixels, x, y, wide, high_):
    rows = (np.arange(high_) + 0.5) / high_ * pixels.shape[0]
    columns = (np.arange(wide) + 0.5) / wide * pixels.shape[1]
    # A mean of the points around: hair is thinner than what is left of the picture.
    step = max(1, pixels.shape[0] // high_)
    total = 0
    for a in range(step):
        for b in range(step):
            r = np.clip(rows.astype(int) - step // 2 + a, 0, pixels.shape[0] - 1)
            c = np.clip(columns.astype(int) - step // 2 + b, 0, pixels.shape[1] - 1)
            total = total + pixels[np.ix_(r, c)]
    hairs[y:y + high_, x:x + wide] = total / step ** 2


def hair_sheet(p, name):
    hairs = np.zeros((HAIR_SIZE, HAIR_SIZE, 4), "f")
    grey4 = lambda grey, alpha: np.dstack([grey] * 3 + [alpha])  # noqa: E731
    head = grown[id(p), name]
    strands = linear(head[..., :3]).mean(-1)
    strands = np.clip((strands / np.median(strands[head[..., 3] > 0.5])) ** 0.65 * 0.5, 0, 1)  # softer: no stain up close
    lay(hairs, grey4(even(strands), head[..., 3]), 0, HAIR_SIZE // 4, HAIR_SIZE, HAIR_SIZE * 3 // 4)
    for i, (one, dark) in enumerate((("brows", 0.7), ("lashes", 0.35))):
        alpha = grown[id(p), one][..., 3]
        lay(hairs, grey4(np.full(alpha.shape, dark), alpha), i * HAIR_SIZE // 2, 0, HAIR_SIZE // 2, HAIR_SIZE // 4)
    return hairs


# ---- the file
KEPT = [n for n in names if n != "Root" and not n.startswith(walk.FINGERS)]
AXES = np.array([[1, 0, 0], [0, 0, 1], [0, -1, 0]])  # y up, facing +z


def on_deck(p, points):
    return points @ AXES.T * p["scale"] + (0, -p["ground"] * p["scale"], 0)


def grouped(one):
    """Fingers go with their hand, and each point follows four bones at most."""
    table = weights(one, names)
    out = np.zeros((len(table), len(KEPT)))
    for i, name in enumerate(names):
        to = "pelvis" if name == "Root" else f"hand_{name[-1]}" if name.startswith(walk.FINGERS) else name
        out[:, KEPT.index(to)] += table[:, i]
    if one is light["shoes"]:  # under the ankle, nothing follows the leg: soles stay flat
        low = places(one.data)[:, 2] < bones["foot_l"][1][2]
        for side in "lr":
            leg, foot = KEPT.index("calf_" + side), KEPT.index("foot_" + side)
            out[low, foot] += out[low, leg]
            out[low, leg] = 0
    order = np.argsort(-out, axis=1)[:, :4]
    best = np.take_along_axis(out, order, 1)
    whole = np.floor(best / best.sum(1, keepdims=True) * 255 + 0.5).astype(int)
    whole[:, 0] += 255 - whole.sum(1)
    return np.where(whole > 0, order, 0).astype("u1"), whole.astype("u1")


def gathered(many, owners, layer=None, spots=None):
    """The points of many parts as one, each once. Many: (part, its shape on each owner). Owners share all but shape."""
    columns = {key: [] for key in ("TEXCOORD_0", "JOINTS_0", "WEIGHTS_0", "_TONE")}
    own = [{"POSITION": [], "NORMAL": []} for _ in owners]
    for k, (one, shape) in enumerate(many):
        mesh = one.data
        mesh.calc_loop_triangles()
        corners, vertex = np.empty(len(mesh.loop_triangles) * 3, int), np.empty(len(mesh.loops), int)
        mesh.loop_triangles.foreach_get("loops", corners)
        mesh.loops.foreach_get("vertex_index", vertex)
        vertex = vertex[corners]
        uv = np.empty(len(mesh.loops) * 2)
        (mesh.uv_layers[layer] if layer else mesh.uv_layers[0]).data.foreach_get("uv", uv)
        x, y, w, h = spots[k] if spots else (0, 0, 1, 1)
        uv = np.clip(uv.reshape(-1, 2)[corners], 0, 1) * (w, h) + (x, y)
        joints, share = grouped(one)
        columns["TEXCOORD_0"].append(np.round(uv * 65535).astype("u2"))
        columns["JOINTS_0"].append(joints[vertex])
        columns["WEIGHTS_0"].append(share[vertex])
        columns["_TONE"].append(np.tile(np.array([one["tone"], one["shine"], 0, 0], "u1"), (len(corners), 1)))
        for p, mine, points in zip(owners, own, shape):
            move(mesh, points)
            normal = np.empty(len(mesh.loops) * 3)
            mesh.corner_normals.foreach_get("vector", normal)
            facing = normal.reshape(-1, 3)[corners] @ AXES.T
            mine["POSITION"].append(np.round(on_deck(p, points)[vertex] * 32767).astype("i2"))
            mine["NORMAL"].append(np.round(facing / np.linalg.norm(facing, axis=1, keepdims=True) * 127).astype("i1"))
    joined = {key: np.concatenate(value) for key, value in columns.items()}
    shapes_ = [{key: np.concatenate(value) for key, value in mine.items()} for mine in own]
    every = [*joined.values(), *(v for mine in shapes_ for v in mine.values())]
    raw = np.concatenate([np.ascontiguousarray(v).view("u1").reshape(len(v), -1) for v in every], axis=1)
    _, at, faces = np.unique(raw, axis=0, return_index=True, return_inverse=True)
    # In the order they are first drawn: it packs better, and the card reads it faster.
    order = np.argsort(at)
    rank = np.empty_like(order)
    rank[order] = np.arange(len(order))
    kept = at[order]
    print("MESH", many[0][0].name, "points", len(kept), "triangles", len(faces) // 3, flush=True)
    faces = rank[faces.ravel()].reshape(-1, 3)
    shared, owned = {k: v[kept] for k, v in joined.items()}, [{k: v[kept] for k, v in mine.items()} for mine in shapes_]
    # From afar, lashes are not seen: they are the last part of a haircut.
    seen, points = faces if not spots else faces[: len(faces) - triangles(many[-1][0].data)], owned[0]["POSITION"]
    _, same = np.unique(np.concatenate([mine["POSITION"] for mine in owned], axis=1), axis=0, return_inverse=True)
    far = fewer(points, same.ravel(), seen, FAR_HAIR if spots else FAR_BODY)
    print("FAR", many[0][0].name, len(far), flush=True)
    return shared, owned, faces, far


KINDS = {"POSITION": ("VEC3", True), "NORMAL": ("VEC3", True), "TEXCOORD_0": ("VEC2", True), "JOINTS_0": ("VEC4", False),
         "WEIGHTS_0": ("VEC4", True), "_TONE": ("VEC4", False)}
file = Glb()
near = []  # how many of the faces of each list are the ones seen up close


def added(owned, shared, faces, far, meshes):
    put = lambda columns: {key: file.accessor(v, *KINDS[key], 34962) for key, v in columns.items()}  # noqa: E731
    common, index = put(shared), file.faces(np.concatenate([faces, far]))  # both, one after the other
    for name, mine in zip(meshes, owned):
        file.mesh(name, {**put(mine), **common}, index)
    near.append(len(faces))


shared, owned, faces, far = gathered([(light[name], shapes[name]) for name in light], people, "sheet")
added(owned, shared, faces, far, [f"body-{i + 1}" for i in range(len(people))])
haircuts, cuts = [], {}
for i, p in enumerate(people):
    for name in p["who"]["hair"]:
        tops = [lighter(p["parts"][name], HAIR_FACES), p["parts"]["brows"], p["parts"]["lashes"]]
        for one, shine in zip(tops, (120, 200, 200)):
            one["tone"], one["shine"] = HAIR, shine
        haircuts.append(i)
        shared, owned, faces, far = gathered([(one, [places(one.data)]) for one in tops], [p], None, [(0, 0.25, 1, 0.75), (0, 0, 0.5, 0.25), (0.5, 0, 0.5, 0.25)])
        added(owned, shared, faces, far, [f"hair-{len(haircuts)}"])
        cuts[f"hair-{len(haircuts)}"] = hair_sheet(p, name)

# The bones of each moment, against the people as they stand: three rows of four numbers each. The first moment comes
# again at the end, so that a picture of them reads without a seam. Then the same for who stands.
moves = []
for p in people:
    turned = np.eye(4)
    turned[:3, :3], turned[1, 3] = AXES * p["scale"], -p["ground"] * p["scale"]
    back_again, undone = np.linalg.inv(turned), {n: np.linalg.inv(p["standing"][n]) for n in KEPT}
    table = np.array([[(turned @ m[n] @ undone[n] @ back_again)[:3] for n in KEPT] for m in [*p["moments"], p["moments"][0], *p["resting"], p["resting"][0]]])
    moves.append(file.accessor(table.astype("f2").view("u2"), "VEC4"))  # numbers of 16 bits, as the card takes them

for name, pixels in [(k, None) for k in sheets] + list(cuts.items()):
    if pixels is None:
        image = sheets[name]
        pixels = np.empty(len(image.pixels), "f")
        image.pixels.foreach_get(pixels)
        pixels = pixels.reshape(image.size[1], image.size[0], 4)
        pixels[..., 3] = 1
    # The first row of a picture is the lowest here, the highest in a file: turned, so that glTF reads it as we do.
    image = image_from("out-" + name, pixels[::-1], name not in ("masks", "relief"))
    path = os.path.join(WORK, name + ".webp")
    image.file_format = "WEBP"
    image.save(filepath=path, quality=76 if name in cuts else 82)
    print("PICTURE", name, image.size[0], os.path.getsize(path), flush=True)
    file.picture(name, path)
file.save(OUT, {"bones": KEPT, "moves": moves, "steps": walk.FRAMES, "resting": walk.RESTING, "near": near, "haircuts": haircuts})
print("FILE", os.path.getsize(OUT), "bones", len(KEPT))
