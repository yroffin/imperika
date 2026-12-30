"""Fewer faces on the same points, for people seen from afar: only another list of faces goes in the file."""
import heapq

import numpy as np


def fewer(points, sheet, faces, most):
    """Joins points two by two, the least visible first, until few faces are left. A point only goes onto a neighbour, and
    takes with it all it is on the sheet of pictures: nothing tears, neither the shape nor the pictures.
    points: where each is. sheet: which points of the file are one and the same place, as a number. faces: by file points."""
    faces = [list(map(int, f)) for f in faces]
    place = np.asarray(sheet)
    at = {}
    for i, p in enumerate(place):
        at.setdefault(int(p), points[i].astype(float))
    twins = {}
    for i, p in enumerate(place):
        twins.setdefault(int(p), set()).add(i)
    size = max(np.ptp(points, axis=0))
    at = {p: v / size for p, v in at.items()}
    around = {}  # place -> faces
    alive = set()
    for k, f in enumerate(faces):
        if len({int(place[v]) for v in f}) == 3:
            alive.add(k)
            for v in f:
                around.setdefault(int(place[v]), set()).add(k)
    error = {p: np.zeros((4, 4)) for p in around}

    def plane(n, on, weight):
        q = np.append(n, -n @ on)
        return weight * np.outer(q, q)

    edges = {}
    for k in alive:
        a, b, c = (int(place[v]) for v in faces[k])
        n = np.cross(at[b] - at[a], at[c] - at[a])
        area = np.linalg.norm(n)
        if area > 1e-14:
            for p in (a, b, c):
                error[p] += plane(n / area, at[a], area)
        for x, y in ((a, b), (b, c), (c, a)):
            edges.setdefault((min(x, y), max(x, y)), []).append((k, n / max(area, 1e-14)))
    for (x, y), of in edges.items():
        if len(of) == 1:  # an open edge keeps its line
            along = at[y] - at[x]
            n = np.cross(along, of[0][1])
            long = np.linalg.norm(n)
            if long > 1e-12:
                for p in (x, y):
                    error[p] += plane(n / long, at[x], long * long * 4)

    def cost(p, q):
        v = np.append(at[q], 1)
        return float(v @ (error[p] + error[q]) @ v) + 1e-9 * float(np.sum((at[p] - at[q]) ** 2))

    version = {p: 0 for p in around}
    heap = []

    def offer(p, q):
        heapq.heappush(heap, (cost(p, q), p, q, version[p], version[q]))

    for x, y in edges:
        offer(x, y)
        offer(y, x)
    while len(alive) > most and heap:
        _, p, q, vp, vq = heapq.heappop(heap)
        if p not in around or q not in around or version[p] != vp or version[q] != vq:
            continue
        # Each of what p is on the sheet needs a neighbour that is q there too.
        goes, shared = {}, around[p] & around[q]
        for k in shared:
            f = faces[k]
            mine, other = (next(v for v in f if place[v] == w) for w in (p, q))
            goes.setdefault(mine, other)
        used = {v for k in around[p] for v in faces[k] if place[v] == p}
        if not shared or used - goes.keys():
            continue
        turned = False
        for k in around[p] - shared:
            f = [int(place[v]) for v in faces[k]]
            old = np.cross(at[f[1]] - at[f[0]], at[f[2]] - at[f[0]])
            g = [q if w == p else w for w in f]
            new = np.cross(at[g[1]] - at[g[0]], at[g[2]] - at[g[0]])
            if len(set(g)) < 3 or old @ new <= 0.2 * np.linalg.norm(old) * np.linalg.norm(new):
                turned = True
                break
        if turned:
            continue
        for k in shared:
            alive.discard(k)
            for v in faces[k]:
                around.get(int(place[v]), set()).discard(k)
        for k in around.pop(p):
            faces[k] = [goes[v] if place[v] == p else v for v in faces[k]]
            around[q].add(k)
        error[q] += error[p]
        version[q] += 1
        for w in {int(place[v]) for k in around[q] for v in faces[k]} - {q}:
            offer(q, w)
            offer(w, q)
    return np.array([faces[k] for k in sorted(alive)])
