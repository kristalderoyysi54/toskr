"""把应用图标原图拆成 14 层立体浮雕。

形状和颜色全部来自 native/resources/icon.png 的像素：按颜色分割，补全每层被前面遮住的部分，
解泊松方程把轮廓「充气」成高度，再沿轮廓裁成网格。正面看与图标一致，转动时是真的立体。

用法: python mark.py <icon.png> <输出目录>
输出: mark.bin（各层网格）+ mark.webp（距离场图集：R 墨线 / G 奶油色 / B 耳蜗）
"""
import json
import struct
import sys
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw
from scipy import ndimage as ndi
from scipy.sparse import coo_matrix
from scipy.sparse.linalg import spsolve
from skimage import color, measure
from skimage.morphology import convex_hull_image, disk

SRC, OUT = sys.argv[1], Path(sys.argv[2])
W = 1024
RIM = 20  # 图标描边的宽度（px）
STEP = 7  # 网格间距（px）
TEX = 0.75  # 图集相对图标的比例

img = np.asarray(Image.open(SRC).convert("RGBA")).astype(float) / 255
hsv = color.rgb2hsv(img[..., :3])
h, s, v, op = hsv[..., 0] * 360, hsv[..., 1], hsv[..., 2], img[..., 3] > 0.5
ink = op & (v < 0.42)
orange = op & (s > 0.52) & (v >= 0.42) & (h < 50)
sage = op & (h > 60) & (h < 150) & (s < 0.35) & ~ink
cream = op & ~ink & ~orange & ~sage
yy, xx = np.mgrid[0:W, 0:W]


def fill_from(m, hole):
    """hole 里的像素取最近的非墨像素的归属"""
    src = op & ~ink & ~hole
    j, i = ndi.distance_transform_edt(~src, return_distances=False, return_indices=True)
    return np.where(hole, m[j, i], m)


def hull(m, *pts):
    ys, xs = np.nonzero(m)
    return convex_hull_image(np.asarray(m) | poly_pts(pts))


def poly_pts(pts):
    a = np.zeros((W, W), bool)
    for x, y in pts:
        a[y, x] = True
    return a


def near(mask, x, y):
    """包含 (x, y) 的那一块"""
    lab = measure.label(mask, connectivity=1)
    assert lab[y, x], (x, y)
    return lab == lab[y, x]


def poly(pts):
    im = Image.new("1", (W, W))
    ImageDraw.Draw(im).polygon([tuple(p) for p in pts], fill=1)
    return np.asarray(im)


def grow(m, r):
    return ndi.distance_transform_edt(~m) <= r


def sdf(m, blur=1.4):
    d = ndi.distance_transform_edt(m) - ndi.distance_transform_edt(~m)
    return ndi.gaussian_filter(d, blur)


def rrect(x0, y0, x1, y1, r):
    qx, qy = np.abs(xx - (x0 + x1) / 2) - (x1 - x0) / 2 + r, np.abs(yy - (y0 + y1) / 2) - (y1 - y0) / 2 + r
    return np.hypot(np.maximum(qx, 0), np.maximum(qy, 0)) + np.minimum(np.maximum(qx, qy), 0) - r < 0


head_o, head_c = near(orange, 489, 440), near(cream, 381, 634)
low_o = near(orange, 268, 720)  # 举起的手臂和左下身子连在一起
eye_l, eye_r, nose = near(ink, 318, 520), near(ink, 469, 556), near(ink, 384, 552)
eye_l, eye_r = (ndi.binary_fill_holes(ndi.binary_closing(e, iterations=3)) for e in (eye_l, eye_r))  # 高光不是洞
nose = ndi.binary_fill_holes(nose) & (nose | (yy < 590))
mark_a, mark_b = near(ink, 735, 292), near(ink, 720, 870)
tail_o, tail_c = near(orange, 850, 500), near(cream, 923, 638)

# 手臂与身子的分界：两条墨线端点之间的豁口
arm_side = poly([(0, 400), (232, 400), (240, 640), (257, 662), (224, 674), (190, 720), (0, 720)])
arm_f = low_o & arm_side
torso = low_o & ~arm_side
ear = near(op & (h < 24) & (s > 0.8) & (v > 0.6) & (v < 0.9) & poly([(550, 370), (605, 370), (605, 450), (550, 450)]), 577, 412)
ear = ndi.binary_fill_holes(ndi.binary_opening(ear, iterations=2))

paw_zone = poly([(436, 800), (436, 752), (452, 716), (486, 700), (552, 700), (556, 728), (537, 742), (534, 772), (528, 800), (500, 818), (452, 812)])
face = head_o | head_c | torso | eye_l | eye_r | nose | (paw_zone & (yy < 783))
face = ndi.binary_fill_holes(face)
body_f = face & ~arm_f
body_ink = ink & grow(body_f, RIM + 3) & ~paw_zone & ~eye_l & ~eye_r & ~nose & (yy < 783)
body_ink &= ~poly([(0, 400), (206, 400), (214, 650), (196, 690), (0, 720)])  # 属于手臂的外沿
body_face = (body_f & ~body_ink) | (paw_zone & (yy < 783) & ~near(ink, 700, 235))
body_m = ndi.binary_fill_holes(body_f | body_ink)
body_m &= ~(arm_f & ~grow(torso | head_o, 2))
body_m = ndi.binary_opening(np.pad(body_m, 20, mode="edge"), disk(11))[20:-20, 20:-20] & (yy < 784)
head_c = fill_from(head_c, nose | eye_l | eye_r)

card_a = hull(near(cream, 688, 534), (596, 483), (596, 600), (703, 618))
card_b = hull(near(cream, 714, 665), (592, 567), (592, 800), (731, 800))
hand = measure.regionprops(near(cream, 109, 462).astype(int))[0]
held = np.zeros((W, W), bool)
held[hand.slice] = hand.image_convex
paw_f = orange & paw_zone & grow(near(orange, 489, 440) & paw_zone, 1) & (yy > 712)

arm_root = (xx - 268) ** 2 / 52**2 + (yy - 706) ** 2 / 40**2 < 1
tail_face = (tail_o | tail_c) & (xx > 822)
ext = np.zeros((W, W), bool)
ext[:, 742:828] = tail_face[:, 830:831]
ext_c = np.zeros((W, W), bool)
ext_c[:, 742:828] = tail_c[:, 830:831]

tile_m = rrect(82, 221, 822, 936, 96)
tile_f = rrect(102, 241, 802, 916, 76)

NONE = np.zeros((W, W), bool)
# 名字, 整层轮廓, 着色面（其余为墨线）, 奶油色区域, 耳蜗, 底面 z, 厚, 充气高度, 主色
L = [
    ("tail", grow(tail_face | ext, RIM) & ((xx > 790) | ext), (tail_face | ext), tail_c | ext_c, NONE, -92, 58, 62, "orange"),
    ("tile", tile_m, tile_f, NONE, NONE, 0, 172, 0, "sage"),
    ("markA", mark_a, NONE, NONE, NONE, 0, 4, 11, "ink"),
    ("markB", mark_b, NONE, NONE, NONE, 0, 4, 11, "ink"),
    ("cardA", grow(card_a, RIM - 1) & (yy < 790), card_a, NONE, NONE, 22, 16, 0, "cream"),
    ("cardB", grow(card_b, RIM - 1) & (yy < 790), card_b, NONE, NONE, 44, 16, 0, "cream"),
    ("held", grow(held, RIM - 1), held, NONE, NONE, 46, 18, 0, "cream"),
    ("arm", grow(arm_f, RIM) | arm_root, arm_f | arm_root, NONE, NONE, 74, 42, 34, "orange"),
    ("body", body_m, body_face, head_c, ear, 66, 66, 128, "orange"),
    ("eyeL", eye_l, NONE, NONE, NONE, 0, 6, 15, "ink"),
    ("eyeR", eye_r, NONE, NONE, NONE, 0, 6, 15, "ink"),
    ("nose", nose, NONE, NONE, NONE, 0, 5, 13, "ink"),
    ("paw", ndi.binary_opening(paw_f | (ink & grow(paw_f, RIM + 2) & (paw_zone | (yy > 795))), iterations=2), paw_f, NONE, NONE, 186, 34, 34, "orange"),
    ("bubble", grow(ndi.binary_fill_holes(near(cream, 184, 214)), RIM), near(cream, 184, 214), NONE, NONE, 58, 44, 44, "cream"),
]


def inflate(m, height, cut=None):
    """∇²u = -1，边界 u = 0；高度取 √u，像吹起来的搪胶"""
    if not height:
        return np.zeros((W, W))
    q = 4
    mm = m.copy()
    if cut is not None:  # 身子被柜台挡住：往下延长再解，切口处保持鼓起
        rows = mm[cut - 6]
        for y in range(cut - 6, min(W, cut + 90)):
            mm[y] |= rows
    small = mm[q // 2 :: q, q // 2 :: q]
    n = small.sum()
    idx = -np.ones(small.shape, int)
    idx[small] = np.arange(n)
    ys, xs = np.nonzero(small)
    I, J, V = [np.arange(n)], [np.arange(n)], [np.full(n, 4.0)]
    for dy, dx in ((0, 1), (0, -1), (1, 0), (-1, 0)):
        y2, x2 = np.clip(ys + dy, 0, small.shape[0] - 1), np.clip(xs + dx, 0, small.shape[1] - 1)
        ok = idx[y2, x2] >= 0
        I.append(np.arange(n)[ok]); J.append(idx[y2, x2][ok]); V.append(np.full(ok.sum(), -1.0))
    A = coo_matrix((np.concatenate(V), (np.concatenate(I), np.concatenate(J))), shape=(n, n)).tocsc()
    u = np.zeros(small.shape)
    u[small] = spsolve(A, np.ones(n))
    big = ndi.zoom(np.sqrt(u / u.max()), q, order=1)[:W, :W]
    return ndi.gaussian_filter(big, 5) * height


def mesh(m, height, step):
    """等距网格 + 沿轮廓裁切（行进方格），返回顶点与三角形，以及轮廓边"""
    f = ndi.gaussian_filter(sdf(m), 0.8)
    ys, xs = np.nonzero(m)
    x0, x1, y0, y1 = xs.min() - step, xs.max() + step, ys.min() - step, ys.max() + step
    gx, gy = np.arange(x0, x1 + step, step), np.arange(y0, y1 + step, step)
    S = ndi.map_coordinates(f, np.meshgrid(gy, gx, indexing="ij"), order=1, mode="nearest")
    verts, cache, tris, rim = [], {}, [], []

    def node(j, i):
        k = (j, i)
        if k not in cache:
            cache[k] = len(verts); verts.append((gx[i], gy[j]))
        return cache[k]

    def cross(a, b):
        k = (min(a, b), max(a, b))
        if k not in cache:
            sa, sb = S[a], S[b]
            t = sa / (sa - sb)
            cache[k] = len(verts)
            verts.append((gx[a[1]] + (gx[b[1]] - gx[a[1]]) * t, gy[a[0]] + (gy[b[0]] - gy[a[0]]) * t))
        return cache[k]

    for j in range(len(gy) - 1):
        for i in range(len(gx) - 1):
            c = [(j, i), (j, i + 1), (j + 1, i + 1), (j + 1, i)]
            ins = [S[k] > 0 for k in c]
            if not any(ins):
                continue
            ring, tag = [], []
            for a in range(4):
                b = (a + 1) % 4
                if ins[a]:
                    ring.append(node(*c[a])); tag.append(0)
                if ins[a] != ins[b]:
                    ring.append(cross(c[a], c[b])); tag.append(1 if ins[a] else 2)
            for k in range(1, len(ring) - 1):
                tris.append((ring[0], ring[k], ring[k + 1]))
            for k in range(len(ring)):
                if tag[k] == 1 and tag[(k + 1) % len(ring)] == 2:
                    rim.append((ring[k], ring[(k + 1) % len(ring)]))
    p = np.array(verts, float)
    z = ndi.map_coordinates(height, [p[:, 1], p[:, 0]], order=1, mode="nearest")
    return p, z, np.array(tris), np.array(rim)


def slopes(height, p):
    gy, gx = np.gradient(ndi.gaussian_filter(height, 2))
    at = lambda g: ndi.map_coordinates(g, [p[:, 1], p[:, 0]], order=1, mode="nearest")
    return at(gx), at(gy)


above = {}  # 上面压着的层，给下面的层烘接触阴影
for i, l in enumerate(L):
    acc = np.zeros((W, W))
    for u in L[i + 1 :]:
        if u[0] in ("markA", "markB", "eyeL", "eyeR", "nose"):
            continue
        gap = max(u[5] - u[6] - l[5], 0)
        acc = np.maximum(acc, ndi.gaussian_filter(np.roll(u[1].astype(float), (6, 4), (0, 1)), 13 + gap * 0.3) * (0.72 - min(gap / 300, 0.4)))
    above[l[0]] = acc

body_h = None
layers, blobs, rects = [], [], []
for name, m, f, c, e, z0, thick, puff, base in L:
    H = inflate(m, puff, 783 if name == "body" else None)
    if name == "body":
        body_h = H.copy()
    lift = body_h if name in ("eyeL", "eyeR", "nose") else np.zeros((W, W))
    step = 3 if name in ("eyeL", "eyeR", "nose", "markA", "markB") else 5 if name == "paw" else STEP * 2 if name == "tile" else STEP
    p, z, tris, rim = mesh(m, H + lift, step)
    gx, gy = slopes(H + lift, p)
    zb = z0 if lift is not body_h else 66
    ao = 1 - ndi.map_coordinates(above[name], [p[:, 1], p[:, 0]], order=1, mode="nearest")
    n = np.stack([-gx, gy, np.ones(len(p))], 1)
    n /= np.linalg.norm(n, axis=1, keepdims=True)
    P = np.stack([p[:, 0], p[:, 1], z + zb], 1)
    kind = np.zeros(len(p))
    # 侧壁：轮廓边往后拉出厚度
    a, b = rim[:, 0], rim[:, 1]
    d = p[b] - p[a]
    en = np.stack([-d[:, 1], d[:, 0]], 1)
    en /= np.linalg.norm(en, axis=1, keepdims=True) + 1e-9
    vn = np.zeros((len(p), 2))
    np.add.at(vn, a, en); np.add.at(vn, b, en)
    vn /= np.linalg.norm(vn, axis=1, keepdims=True) + 1e-9
    mid = (p[a] + p[b]) / 2 + en * 3
    inside = ndi.map_coordinates(m.astype(float), [mid[:, 1], mid[:, 0]], order=1)
    if inside.mean() > 0.5:
        vn = -vn
    used = np.unique(rim)
    remap = -np.ones(len(p), int)
    remap[used] = np.arange(len(used))
    k0 = len(P)
    zf, zk = P[used, 2], np.minimum(P[used, 2] - 1, zb - thick + lift[np.clip(p[used, 1].astype(int), 0, W - 1), np.clip(p[used, 0].astype(int), 0, W - 1)])
    wall_n = np.stack([vn[used, 0], -vn[used, 1], np.zeros(len(used))], 1)
    P = np.concatenate([P, np.stack([p[used, 0], p[used, 1], zf], 1), np.stack([p[used, 0], p[used, 1], zk], 1)])
    n = np.concatenate([n, wall_n, wall_n])
    ao = np.concatenate([ao, ao[used], ao[used] * 0.55])
    kind = np.concatenate([kind, np.ones(2 * len(used))])
    ra, rb, m2 = remap[a] + k0, remap[b] + k0, len(used)
    walls = np.concatenate([np.stack([ra, ra + m2, rb], 1), np.stack([rb, ra + m2, rb + m2], 1)])
    # 图标 y 向下，翻成向上后绕序反过来
    T = np.concatenate([tris[:, [0, 2, 1]], walls])
    layers.append(dict(name=name, base=base, nv=len(P), nt=len(T)))
    q = np.concatenate([np.round(P * 16), np.round(ao * 255)[:, None], kind[:, None]], 1).astype("<i2")
    q = np.concatenate([q, np.round(n * 32767).astype("<i2")], 1)
    blobs.append((q.tobytes(), T.astype("<u2").tobytes()))
    ys, xs = np.nonzero(m)
    rects.append((max(xs.min() - 6, 0), max(ys.min() - 6, 0), min(xs.max() + 7, W), min(ys.max() + 7, W)))
    s_ink = sdf(f) if f.any() else np.full((W, W), -10.0)
    s_c = sdf(c) if c.any() else np.full((W, W), -16.0)
    s_e = sdf(e) if e.any() else np.full((W, W), -16.0)
    layers[-1]["tex"] = np.stack([(s_ink + 24) / 40, (s_c + 20) / 40, (s_e + 20) / 40], -1).clip(0, 1)
    print(f"{name:7s} 顶点 {len(P):5d}  三角 {len(T):5d}")

# 排图集
AW = 1024
order = sorted(range(len(L)), key=lambda i: rects[i][1] - rects[i][3])
x = y = rowh = 0
for i in order:
    x0, y0, x1, y1 = rects[i]
    w, hh = int(np.ceil((x1 - x0) * TEX)), int(np.ceil((y1 - y0) * TEX))
    if x + w > AW:
        x, y, rowh = 0, y + rowh + 2, 0
    layers[i]["at"], layers[i]["size"] = (x, y), (w, hh)
    x += w + 2
    rowh = max(rowh, hh)
AH = int(np.ceil((y + rowh) / 4) * 4)
atlas = np.zeros((AH, AW, 3))
for i, l in enumerate(layers):
    x0, y0, x1, y1 = rects[i]
    w, hh = l["size"]
    gy, gx = np.meshgrid(y0 + (np.arange(hh) + 0.5) / TEX - 0.5, x0 + (np.arange(w) + 0.5) / TEX - 0.5, indexing="ij")
    for ch in range(3):
        atlas[l["at"][1] : l["at"][1] + hh, l["at"][0] : l["at"][0] + w, ch] = ndi.map_coordinates(l["tex"][..., ch], [gy, gx], order=1, mode="nearest")
    # 图标像素 → 图集 uv：uv = px * k + o
    l["uv"] = [TEX / AW, TEX / AH, (l["at"][0] - x0 * TEX) / AW, (l["at"][1] - y0 * TEX) / AH]
    ys, xs = np.nonzero(L[i][1])
    l["c"] = [float(xs.mean()), float(ys.mean())]
    for k in ("tex", "at", "size"):
        del l[k]
OUT.mkdir(parents=True, exist_ok=True)
Image.fromarray(np.round(atlas * 255).astype(np.uint8)).save(OUT / "mark.webp", lossless=True, quality=100, method=6)
head = json.dumps(layers).encode()
head += b" " * (-len(head) % 4)
with open(OUT / "mark.bin", "wb") as fp:
    fp.write(struct.pack("<I", len(head)) + head)
    for vb, ib in blobs:
        fp.write(vb + ib + b"\0" * (-len(ib) % 4))
print("图集", AW, AH, (OUT / "mark.webp").stat().st_size // 1024, "KB；网格", (OUT / "mark.bin").stat().st_size // 1024, "KB")
if len(sys.argv) > 3:  # 调试：把每层轮廓画出来
    dbg = Image.new("RGB", (W * 2, W * 2), "white")
    sheet = [np.where(l[1][..., None], np.where(l[2][..., None], np.where(l[3][..., None], (253, 235, 217), {"orange": (253, 140, 44), "sage": (212, 222, 198), "cream": (253, 235, 217), "ink": (60, 60, 60)}[l[8]]), (47, 42, 39)), 255).astype(np.uint8) for l in L]
    for i, a in enumerate(sheet):
        dbg.paste(Image.fromarray(a).resize((W // 2, W // 2)), ((i % 4) * W // 2, (i // 4) * W // 2))
    dbg.save(sys.argv[3])
