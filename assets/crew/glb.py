"""Writes a glTF file of our own: small whole numbers for the points (KHR_mesh_quantization), and the bones of each moment."""
import json
import struct

import numpy as np

KINDS = {np.dtype("int8"): 5120, np.dtype("uint8"): 5121, np.dtype("int16"): 5122, np.dtype("uint16"): 5123,
         np.dtype("uint32"): 5125, np.dtype("float32"): 5126}


class Glb:
    def __init__(self):
        self.data = bytearray()
        self.json = {"asset": {"version": "2.0", "generator": "assets/crew"}, "scene": 0, "scenes": [{"nodes": []}],
                     "extensionsUsed": ["KHR_mesh_quantization"], "extensionsRequired": ["KHR_mesh_quantization"],
                     "nodes": [], "meshes": [], "accessors": [], "bufferViews": [], "buffers": [{}]}

    def view(self, raw, **more):
        self.data += b"\0" * (-len(self.data) % 4)
        self.json["bufferViews"].append({"buffer": 0, "byteOffset": len(self.data), "byteLength": len(raw), **more})
        self.data += raw
        return len(self.json["bufferViews"]) - 1

    def accessor(self, values, kind, normalized=False, target=None):
        size = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4}[kind]
        rows = values.reshape(-1, size)
        more = {}
        if target == 34962 and rows.dtype.itemsize * size % 4:  # points start on whole words
            wide = -(-rows.dtype.itemsize * size // 4) * 4
            padded = np.zeros((len(rows), wide // rows.dtype.itemsize), rows.dtype)
            padded[:, :size] = rows
            more, raw = {"byteStride": wide}, padded.tobytes()
        else:
            raw = rows.tobytes()
        if target:
            more["target"] = target
        one = {"bufferView": self.view(raw, **more), "componentType": KINDS[rows.dtype], "count": len(rows), "type": kind}
        if normalized:
            one["normalized"] = True
        if kind == "VEC3" and target:
            low, high = rows.min(0), rows.max(0)
            one["min"], one["max"] = low.tolist(), high.tolist()
        self.json["accessors"].append(one)
        return len(self.json["accessors"]) - 1

    def faces(self, faces):
        return self.accessor(faces.astype("uint16" if faces.max() < 65535 else "uint32").ravel(), "SCALAR", target=34963)

    def mesh(self, name, attributes, faces):
        """Points and faces are given by their accessors: meshes may share them."""
        self.json["meshes"].append({"name": name, "primitives": [{"attributes": attributes, "indices": faces}]})
        self.json["nodes"].append({"name": name, "mesh": len(self.json["meshes"]) - 1})
        self.json["scenes"][0]["nodes"].append(len(self.json["nodes"]) - 1)

    def picture(self, name, path):
        with open(path, "rb") as file:
            raw = file.read()
        self.json.setdefault("images", []).append({"name": name, "bufferView": self.view(raw), "mimeType": "image/webp"})

    def save(self, path, extras):
        self.json["asset"]["extras"] = extras
        self.data += b"\0" * (-len(self.data) % 4)
        self.json["buffers"][0]["byteLength"] = len(self.data)
        text = json.dumps(self.json, separators=(",", ":")).encode()
        text += b" " * (-len(text) % 4)
        with open(path, "wb") as file:
            file.write(struct.pack("<III", 0x46546C67, 2, 28 + len(text) + len(self.data) - 0))
            file.write(struct.pack("<II", len(text), 0x4E4F534A) + text)
            file.write(struct.pack("<II", len(self.data), 0x004E4942) + self.data)
