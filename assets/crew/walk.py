"""How the people walk and stand: the place of each bone, computed from the lengths of a body (ADR 0021).

Blender's axes: metres, z up, people face -y. A pose gives each bone a 4x4 matrix, from where the body was modelled.
"""
import numpy as np

SIDES = (("l", 1), ("r", -1))
FRAMES = 32
# Moments of someone who stands: two breaths, and their weight goes from a leg to the other and back.
RESTING = 24
# Two steps, for someone of this height, in metres: the TWO_STEPS of web/src/render/walk.ts.
TWO_STEPS, HEIGHT = 1.40, 1.70
# The share of two steps a foot spends on the floor.
ON_FLOOR = 0.56
FINGERS = ("index", "middle", "ring", "pinky", "thumb")


def rotation(axis, angle):
    x, y, z = np.asarray(axis, float) / np.linalg.norm(axis)
    k = np.array([[0, -z, y], [z, 0, -x], [-y, x, 0]])
    return np.eye(3) + np.sin(angle) * k + (1 - np.cos(angle)) * k @ k


def between(a, b):
    a, b = a / np.linalg.norm(a), b / np.linalg.norm(b)
    axis = np.cross(a, b)
    return np.eye(3) if np.linalg.norm(axis) < 1e-9 else rotation(axis, np.arctan2(np.linalg.norm(axis), a @ b))


def around(point, turn):
    m = np.eye(4)
    m[:3, :3] = turn
    m[:3, 3] = point - turn @ point
    return m


def at(m, point):
    return m[:3, :3] @ point + m[:3, 3]


def smooth(x, a, b):
    t = np.clip((x - a) / (b - a), 0, 1)
    return t * t * (3 - 2 * t)


class Body:
    """bones: name -> (parent or None, head, tail), parents first. heel: how far back the shoe goes, as y."""

    def __init__(self, bones, tall, floor, heel):
        self.bones, self.floor, self.heel = bones, floor, heel
        self.size = tall / HEIGHT
        self.stride = TWO_STEPS * self.size
        self.sink = 0.0  # how much lower than usual they walk
        self.reach = 0.0  # the most a leg was stretched, as a share of its length

    def head(self, name):
        return self.bones[name][1]

    def pose(self, phase=None, rest=0.0):
        """Standing at this place of their rest, or walking at this place of the two steps, both from 0 to 1. The left heel
        touches the floor at 0."""
        s, walking = self.size, phase is not None
        turn = 2 * np.pi * (phase or 0)
        done = {}
        deg = np.radians
        # The pelvis is highest over the foot on the floor, goes to its side, and turns with the leg in front.
        # The left side is +x: turning it forwards, to -y, is a negative turn around z.
        lift, side, yaw, roll = 0.0, 0.0, 0.0, 0.0
        if walking:
            lift = s * (-0.046 - 0.017 * np.cos(2 * turn) - self.sink)
            side = s * 0.018 * np.sin(turn + 0.3)
            yaw, roll = -deg(6) * np.cos(turn), -deg(2.5) * np.sin(turn + 0.3)
        else:
            sway = np.sin(2 * np.pi * rest)
            lift, side, roll, yaw = s * (-0.006 - 0.004 * sway ** 2), s * 0.014 * sway, -deg(1.3) * sway, deg(1.5) * sway
        breath = 0 if walking else (1 - np.cos(4 * np.pi * rest)) / 2
        pelvis = around(self.head("pelvis"), rotation((0, 0, 1), yaw) @ rotation((0, 1, 0), roll))
        pelvis[:3, 3] += (side, 0, lift)

        def bend(name, turned):
            parent = done[self.bones[name][0]]
            done[name] = around(at(parent, self.head(name)), turned) @ parent

        def aim(name, way):
            parent = done[self.bones[name][0]]
            _, head, tail = self.bones[name]
            bend(name, between(parent[:3, :3] @ (tail - head), np.asarray(way, float)))

        for name, (parent, _, _) in self.bones.items():
            if parent is None:
                done[name] = np.eye(4)
            elif name == "pelvis":
                done[name] = pelvis
            elif name.startswith("spine"):
                # The chest turns against the pelvis, stays upright, and leans a little into the walk.
                lean = deg(1.3) if walking else -deg(0.5) * breath  # a breath lifts the chest
                bend(name, rotation((0, 0, 1), -yaw * 0.62) @ rotation((0, 1, 0), -roll / 3) @ rotation((1, 0, 0), lean))
            elif name == "neck_01":
                bend(name, rotation((0, 0, 1), yaw * 0.43) @ rotation((1, 0, 0), -deg(2) if walking else 0))
            elif name == "head":
                look = 0 if walking else deg(5) * np.sin(2 * np.pi * rest) + deg(2) * np.sin(4 * np.pi * rest)
                bend(name, rotation((0, 0, 1), yaw * 0.43 + look) @ rotation((1, 0, 0), -deg(1.9) if walking else deg(1.3) * breath))
            elif name.startswith("clavicle"):
                bend(name, rotation((0, 1, 0), (1 if name.endswith("l") else -1) * (deg(3) - deg(1.6) * breath)))
            elif name[:-2] in ("upperarm", "lowerarm", "hand"):
                x = 1 if name.endswith("l") else -1
                # An arm goes with the leg of the other side, a little late.
                forward = -x * np.cos(turn - 0.25) if walking else 0
                swing = deg(4 + 23 * forward) if walking else deg(1 + 1.2 * breath)
                elbow = deg(24 + 13 * forward) if walking else deg(13)
                if name.startswith("upperarm"):
                    aim(name, (x * 0.15, -np.sin(swing), -np.cos(swing)))
                elif name.startswith("lowerarm"):
                    aim(name, (x * 0.03, -np.sin(swing + elbow), -np.cos(swing + elbow)))
                else:
                    aim(name, (x * 0.02, -np.sin(swing + elbow * 0.8), -np.cos(swing + elbow * 0.8)))
            elif name.startswith(FINGERS):
                self.curl(name, bend, done)
            else:
                done[name] = done["pelvis"]  # legs: below
        for one, x in SIDES:
            self.leg(one, x, phase, done)
        return done

    def curl(self, name, bend, done):
        """Hands at rest are half closed, always in the same way: fingers then move with the hand."""
        side = name[-1]
        hand = done["hand_" + side]
        index, pinky = self.head("index_01_" + side), self.head("pinky_01_" + side)
        across = hand[:3, :3] @ (pinky - index)
        finger = name.split("_")[0]
        amount = {"thumb": 6, "index": 15, "middle": 19, "ring": 22, "pinky": 24}[finger]
        bend(name, rotation(across, (1 if side == "l" else -1) * np.radians(amount)))

    def foot(self, one, x, phase):
        """Where the ankle is, how far the heel is up, as an angle, and how far the toes are."""
        s = self.size
        ankle, ball = self.head("foot_" + one), self.head("ball_" + one)
        wide = x * s * (0.078 if phase is not None else 0.105)
        if phase is None:
            return np.array([wide, ankle[1], ankle[2]]), 0.0, 0.0
        p = (phase + (0 if x > 0 else 0.5)) % 1
        heel = np.array([ankle[0], self.heel - 0.015 * s, self.floor])
        tip = np.array([ankle[0], ball[1], ball[2]])  # the joint of the toes: they stay flat while the heel rises

        def down(q):
            """On the floor, the foot goes back at the pace of the body: it never slides."""
            back = self.stride * (q - ON_FLOOR / 2) + 0.03 * s
            up = np.radians(-20 * (1 - smooth(q, 0, 0.09)) + 46 * smooth(q, 0.33, 0.63))
            pivot = heel if up < 0 else tip
            place = pivot + rotation((1, 0, 0), up) @ (ankle - pivot) + (0, back - ankle[1], 0)
            place[0] = wide
            return place, up

        if p <= ON_FLOOR:
            place, up = down(p)
        else:
            # In the air: from where it leaves to where it lands, with the speed it has at both ends.
            t = (p - ON_FLOOR) / (1 - ON_FLOOR)
            (a, _), (b, _) = down(ON_FLOOR), down(0.0)
            step = 1e-3
            va = (down(ON_FLOOR)[0] - down(ON_FLOOR - step)[0]) / step * (1 - ON_FLOOR)
            vb = (down(step)[0] - down(0.0)[0]) / step * (1 - ON_FLOOR)
            place = (2*t**3 - 3*t**2 + 1) * a + (t**3 - 2*t**2 + t) * va + (3*t**2 - 2*t**3) * b + (t**3 - t**2) * vb
            place[2] += 0.045 * s * np.sin(np.pi * t)
            leaving = down(ON_FLOOR)[1]
            up = leaving * (1 - smooth(t, 0, 0.62)) + np.radians(-20) * smooth(t, 0.5, 1)
        toes = max(up, 0) * (1 if p <= ON_FLOOR else 1 - smooth(p, ON_FLOOR, ON_FLOOR + 0.12))
        return place, up, toes

    def leg(self, one, x, phase, done):
        hip0, knee0, ankle0 = (self.head(n + one) for n in ("thigh_", "calf_", "foot_"))
        place, up, toes = self.foot(one, x, phase)
        hip = at(done["pelvis"], hip0)
        a, b = np.linalg.norm(knee0 - hip0), np.linalg.norm(ankle0 - knee0)
        way = place - hip
        far = np.linalg.norm(way)
        self.reach = max(self.reach, far / (a + b))
        far = min(far, (a + b) * 0.9995)
        way /= np.linalg.norm(way)
        ahead = np.array([x * 0.06, -1.0, 0])
        ahead -= way * (ahead @ way)
        ahead /= np.linalg.norm(ahead)
        along = (a * a - b * b + far * far) / (2 * far)
        knee = hip + way * along + ahead * np.sqrt(max(a * a - along * along, 0))
        ankle = hip + way * far
        thigh = around(hip0, between(knee0 - hip0, knee - hip))
        thigh[:3, 3] += hip - hip0
        calf = around(knee0, between(ankle0 - knee0, ankle - knee))
        calf[:3, 3] += knee - knee0
        foot = around(ankle0, rotation((1, 0, 0), up))
        foot[:3, 3] += ankle - ankle0
        ball0 = self.head("ball_" + one)
        ball = at(foot, ball0)
        toe = around(ball0, rotation((1, 0, 0), up - toes))
        toe[:3, 3] += ball - ball0
        done["thigh_" + one], done["calf_" + one], done["foot_" + one], done["ball_" + one] = thigh, calf, foot, toe
