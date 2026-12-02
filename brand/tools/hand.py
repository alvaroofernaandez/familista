"""Shared hand-drawn helpers for icons, illustrations, patterns and stickers.

catmull / blob / wobbly are the same algorithms as brand/tools/build2.py (the logo
symbol generator), generalised with a decimals argument. Everything is seeded:
no randomness at runtime, same input = same bytes.
"""
import math, random

INK, CROWN, SEAL, PAPER, NIGHT = "#2D4E9C", "#F7C843", "#E94B3C", "#FFFDF6", "#1B2540"


def seed_of(name):
    """Stable integer seed from a name (Python's hash() is salted per process)."""
    return sum((i + 1) * ord(c) for i, c in enumerate(name)) * 7919 % 100003


def catmull(pts, closed=True, nd=2):
    n = len(pts); f = lambda v: f"{v:.{nd}f}".rstrip("0").rstrip(".")
    d = f"M{f(pts[0][0])} {f(pts[0][1])}"
    for i in range(n if closed else n - 1):
        p0 = pts[(i - 1) % n] if (closed or i > 0) else pts[i]
        p1, p2 = pts[i], pts[(i + 1) % n]
        p3 = pts[(i + 2) % n] if (closed or i + 2 < n) else p2
        c1 = (p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6)
        c2 = (p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6)
        d += f" C{f(c1[0])} {f(c1[1])} {f(c2[0])} {f(c2[1])} {f(p2[0])} {f(p2[1])}"
    return d + (" Z" if closed else "")


def blob(cx, cy, r, n, var, seed, nd=2):
    R = random.Random(seed)
    return catmull([(cx + (r + R.uniform(-var, var)) * math.cos(2 * math.pi * (i + R.uniform(-.15, .15)) / n),
                     cy + (r + R.uniform(-var, var)) * math.sin(2 * math.pi * (i + R.uniform(-.15, .15)) / n))
                    for i in range(n)], nd=nd)


def wobbly(pts, seed, amp=2.0, sub=4, nd=2):
    R = random.Random(seed); out = []
    for a, b in zip(pts, pts[1:]):
        for k in range(sub):
            t = k / sub
            out.append((a[0] + (b[0] - a[0]) * t + R.uniform(-amp, amp), a[1] + (b[1] - a[1]) * t + R.uniform(-amp, amp)))
    out.append(pts[-1]); return catmull(out, closed=False, nd=nd)


def _subdivide(pts, closed, step):
    out = []; seq = pts + [pts[0]] if closed else pts
    for a, b in zip(seq, seq[1:]):
        n = max(1, round(math.dist(a, b) / step))
        out += [(a[0] + (b[0] - a[0]) * k / n, a[1] + (b[1] - a[1]) * k / n) for k in range(n)]
    if not closed: out.append(pts[-1])
    return out


def line(pts, seed, amp=.2, step=3.5, over=.35, nd=2):
    """Open hand stroke through pts; the ends overshoot by `over` along the stroke direction."""
    pts = list(pts)
    if over:
        for i, j in ((0, 1), (-1, -2)):
            dx, dy = pts[i][0] - pts[j][0], pts[i][1] - pts[j][1]; L = math.hypot(dx, dy) or 1
            pts[i] = (pts[i][0] + dx / L * over, pts[i][1] + dy / L * over)
    sp = _subdivide(pts, False, step); R = random.Random(seed)
    sp = [sp[0]] + [(x + R.uniform(-amp, amp), y + R.uniform(-amp, amp)) for x, y in sp[1:-1]] + [sp[-1]]
    return catmull(sp, closed=False, nd=nd)


def shape(pts, seed, amp=.2, step=3.5, nd=2):
    """Closed hand-drawn outline through the corner points."""
    R = random.Random(seed)
    sp = [(x + R.uniform(-amp, amp), y + R.uniform(-amp, amp)) for x, y in _subdivide(list(pts), True, step)]
    return catmull(sp, closed=True, nd=nd)


def ellipse(cx, cy, rx, ry, seed, rot=0, var=.15, n=10, nd=2):
    R = random.Random(seed); c, s = math.cos(math.radians(rot)), math.sin(math.radians(rot)); pts = []
    for i in range(n):
        a = 2 * math.pi * (i + R.uniform(-.1, .1)) / n; k = 1 + R.uniform(-var, var) / max(rx, ry)
        x, y = rx * k * math.cos(a), ry * k * math.sin(a)
        pts.append((cx + x * c - y * s, cy + x * s + y * c))
    return catmull(pts, nd=nd)


def star_pts(cx, cy, R, r, n=5, rot=-90):
    return [(cx + (R if i % 2 == 0 else r) * math.cos(math.radians(rot + i * 180 / n)),
             cy + (R if i % 2 == 0 else r) * math.sin(math.radians(rot + i * 180 / n))) for i in range(2 * n)]
