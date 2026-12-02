"""Generate empty-state illustrations, the seasonal pattern tile, stickers and the contact sheet.

Run: python3 -I brand/tools/illustrations.py   (stdlib only; PNG via rsvg-convert)
Everything is seeded (hand.seed_of): same input, same bytes. Illustrations are transparent,
with a `-dark` variant (strokes Papel, paper objects Tinta) so they sit on both themes.
"""
import math, pathlib, subprocess, sys
sys.path.insert(0, str(pathlib.Path(__file__).parent))
from hand import *

ROOT = pathlib.Path(__file__).resolve().parents[1]
THEMES = {
    "": dict(ink=INK, paper=PAPER, crown=CROWN, seal=SEAL, soft=INK, softop=.12, tint=INK),
    "-dark": dict(ink=PAPER, paper=INK, crown=CROWN, seal=SEAL, soft=PAPER, softop=.12, tint=NIGHT),
}


class Scene:
    def __init__(s, name, t, sw=5):
        s.t, s.seed, s.i, s.sw, s.out = t, seed_of(name), 0, sw, []
    def nx(s): s.i += 1; return s.seed + s.i * 37
    def add(s, d, fill="none", stroke=None, sw=None, op=None, extra=""):
        st = s.t["ink"] if stroke is None else stroke
        s.out.append(f'<path d="{d}" fill="{fill}"' + (f' stroke="{st}" stroke-width="{sw or s.sw}" stroke-linecap="round" stroke-linejoin="round"' if st != "none" else "")
                     + (f' opacity="{op}"' if op else "") + (f" {extra}" if extra else "") + "/>")
    def poly(s, pts, fill="none", amp=1.1, step=14, **k): s.add(shape(pts, s.nx(), amp=amp, step=step), fill=fill, **k)
    def ln(s, pts, amp=.9, step=12, over=2, **k): s.add(line(pts, s.nx(), amp=amp, step=step, over=over), **k)
    def circ(s, cx, cy, r, fill="none", ry=None, rot=0, **k): s.add(ellipse(cx, cy, r, ry or r, s.nx(), rot=rot, var=1.6, n=11), fill=fill, **k)
    def star(s, cx, cy, R, r, fill=None, rot=-90, **k): s.poly(star_pts(cx, cy, R, r, rot=rot), fill=fill or s.t["crown"], amp=.5, step=9, **{"sw": 3.5, **k})
    def sparkle(s, cx, cy, r, **k):
        s.ln([(cx, cy - r), (cx, cy + r)], sw=3.5, amp=.2, over=0, **k); s.ln([(cx - r, cy), (cx + r, cy)], sw=3.5, amp=.2, over=0, **k)
    def soft(s, d): s.add(d, fill=s.t["soft"], stroke="none", op=s.t["softop"])
    def shadow(s, cx, cy, rx, ry): s.soft(ellipse(cx, cy, rx, ry, s.nx(), var=3))
    def g(s, tf, fn): s.out.append(f'<g transform="{tf}">'); fn(); s.out.append("</g>")
    def svg(s, w=320, h=240): return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}">{"".join(s.out)}</svg>\n'


def crown_shape(s, cx, cy, w, h, sw=3.5):
    x0, x1, y1, y0 = cx - w / 2, cx + w / 2, cy + h / 2, cy - h / 2
    s.poly([(x0, y1), (x0 + .03 * w, y0 + .35 * h), (x0 + .27 * w, y0 + .62 * h), (cx, y0), (x1 - .27 * w, y0 + .62 * h), (x1 - .03 * w, y0 + .35 * h), (x1, y1)],
           fill=s.t["crown"], amp=.5, step=8, sw=sw)


def envelope(s, x, y, w, h, flap=True, fill=None):
    s.poly([(x, y), (x + w, y), (x + w, y + h), (x, y + h)], fill=fill or s.t["paper"])
    if flap: s.ln([(x + 3, y + 4), (x + w / 2, y + h * .58), (x + w - 3, y + 4)], sw=4)


def sin_deseos(s):
    s.shadow(160, 208, 104, 9)
    s.poly([(72, 124), (160, 62), (248, 124)], fill=s.t["crown"])
    s.poly([(96, 132), (98, 82), (222, 80), (224, 132)], fill=s.t["paper"], amp=1.4)
    for y, x1 in ((100, 200), (118, 176)): s.ln([(120, y), (x1, y)], sw=3, op=.4, extra='stroke-dasharray="1 9"')
    envelope(s, 72, 124, 176, 78); s.out.pop(); s.out.pop()
    s.poly([(72, 124), (248, 124), (248, 202), (72, 202)], fill=s.t["paper"])
    s.ln([(76, 128), (160, 178), (244, 128)], sw=4)
    s.poly([(270, 206), (276, 174), (294, 120), (306, 126), (284, 178)], fill=s.t["seal"], amp=.8)  # pencil
    s.poly([(270, 206), (276, 174), (284, 178)], fill=s.t["paper"], amp=.4, sw=3.5)
    s.sparkle(58, 70, 8); s.star(262, 70, 11, 5); s.sparkle(40, 140, 5); s.circ(282, 92, 3.5, fill=s.t["seal"], sw=2.5)


def sin_familia(s):
    s.shadow(160, 210, 126, 9)
    s.circ(64, 188, 22, ry=20, fill=s.t["soft"], stroke=s.t["ink"], extra='fill-opacity=".14"'); s.ln([(64, 210), (64, 196)], sw=4)
    s.circ(256, 186, 22, ry=20, fill=s.t["soft"], stroke=s.t["ink"], extra='fill-opacity=".14"'); s.ln([(256, 210), (256, 194)], sw=4)
    s.poly([(190, 86), (190, 52), (208, 52), (208, 100)], fill=s.t["paper"])
    s.poly([(102, 116), (218, 116), (218, 208), (102, 208)], fill=s.t["paper"])
    s.poly([(88, 122), (160, 60), (232, 122)], fill=s.t["seal"])
    crown_shape(s, 160, 46, 36, 24)
    s.poly([(146, 208), (146, 166), (152, 154), (160, 150), (168, 154), (174, 166), (174, 208)], fill=s.t["paper"])
    s.circ(167, 184, 2.4, fill=s.t["ink"], stroke="none")
    for x in (123, 197):
        s.circ(x, 160, 12, fill=s.t["crown"], sw=4); s.ln([(x, 150), (x, 170)], sw=3, over=0); s.ln([(x - 10, 160), (x + 10, 160)], sw=3, over=0)
    s.ln([(160, 214), (152, 226), (170, 236)], sw=3.5, op=.5, extra='stroke-dasharray="1 9"')
    s.sparkle(40, 80, 7); s.star(280, 96, 9, 4)


def invitacion_caducada(s):
    s.shadow(150, 214, 104, 8)
    s.g("rotate(-6 140 140)", lambda: (
        envelope(s, 54, 84, 176, 112),
        s.circ(142, 148, 15, fill=s.t["seal"], sw=4), s.ln([(137, 140), (143, 148), (136, 156)], sw=3, amp=.3, over=0)))
    s.circ(236, 164, 38, fill=s.t["crown"], sw=5.5)
    s.circ(236, 164, 29, fill=s.t["paper"], sw=3)
    s.ln([(236, 164), (236, 144)], sw=5, amp=.3, over=0); s.ln([(236, 164), (250, 172)], sw=5, amp=.3, over=0)
    s.circ(236, 164, 3, fill=s.t["ink"], stroke="none")
    for dx, dy in ((0, -23), (23, 0), (0, 23), (-23, 0)): s.circ(236 + dx, 164 + dy, 1.6, fill=s.t["ink"], stroke="none")
    for x, y, r in ((46, 60, 4), (78, 40, 3), (270, 70, 4), (24, 110, 3)): s.circ(x, y, r, fill=s.t["seal"], sw=2.5)
    s.sparkle(100, 52, 6)


def no_encontrado(s):
    s.shadow(160, 218, 118, 7)
    def env():
        envelope(s, -52, -34, 104, 68)
        s.ln([(-30, 44), (-14, 52)], sw=3, over=0)
    s.g("translate(190 108) rotate(24)", env)
    for pts in (((20, 84), (62, 78), (104, 86), (132, 78), (146, 66), (136, 58), (128, 68)),
                ((10, 118), (58, 112), (100, 120), (122, 114)),
                ((34, 148), (78, 144), (112, 150), (130, 142), (140, 130), (132, 124))):
        s.ln(pts, sw=4.5, amp=.8)
    s.ln([(26, 198), (60, 176), (92, 160), (120, 152)], sw=3.5, op=.5, extra='stroke-dasharray="1 10"')
    for x in (232, 244, 256): s.ln([(x, 214), (x + 3, 202)], sw=3.5, amp=.2, over=0)
    s.star(76, 44, 11, 5); s.sparkle(268, 52, 7); s.circ(280, 150, 4, fill=s.t["seal"], sw=2.5); s.sparkle(30, 190, 5)


def sin_conexion(s):
    s.shadow(168, 208, 112, 8)
    s.poly([(58, 152), (264, 166), (128, 178)], fill=s.t["paper"], amp=.7)
    s.poly([(128, 178), (264, 166), (140, 204)], fill=s.t["paper"], amp=.7)
    s.poly([(128, 178), (264, 166), (140, 204)], fill=s.t["soft"], stroke="none", op=.22)
    s.ln([(60, 154), (128, 178), (140, 204)], sw=3.5, amp=.4)
    s.ln([(30, 210), (86, 208)], sw=4); s.ln([(190, 212), (290, 210)], sw=4)
    for x in (44, 262): s.ln([(x, 210), (x - 5, 198)], sw=3.5, amp=.2, over=0); s.ln([(x, 210), (x + 1, 196)], sw=3.5, amp=.2, over=0); s.ln([(x, 210), (x + 7, 199)], sw=3.5, amp=.2, over=0)
    s.ln([(50, 40), (86, 74), (110, 112), (112, 138)], sw=3.5, op=.55, extra='stroke-dasharray="1 10"')
    for r, op in ((26, 1), (16, .9)): s.add(line([(240 + r * math.cos(math.radians(a)), 84 + r * math.sin(math.radians(a))) for a in range(-135, -44, 22)], s.nx(), amp=.3, step=8, over=0), sw=4.5)
    s.circ(240, 84, 3, fill=s.t["ink"], stroke="none"); s.ln([(212, 100), (270, 50)], sw=5.5, stroke=s.t["seal"], amp=.3)
    s.star(70, 100, 10, 4.5); s.circ(290, 120, 3.5, fill=s.t["crown"], sw=2.5)


def carta_completa(s):
    s.shadow(160, 214, 92, 8)
    s.g("rotate(-3 160 130)", lambda: (
        s.poly([(98, 62), (222, 62), (226, 202), (94, 202)], fill=s.t["paper"], amp=1.4),
        [(s.star(120, y, 9, 4, fill=s.t["crown"]), s.ln([(140, y), (140 + w, y)], sw=4.5)) for y, w in ((96, 66), (126, 50), (156, 62), (184, 38))]))
    s.g("rotate(-8 160 52)", lambda: crown_shape(s, 160, 52, 72, 44, sw=5))
    for x in (130, 160, 190): pass
    s.circ(125, 28, 6, fill=s.t["seal"], sw=3); s.circ(160, 16, 7, fill=s.t["seal"], sw=3); s.circ(195, 28, 6, fill=s.t["seal"], sw=3)
    s.ln([(60, 70), (40, 100), (62, 124), (44, 154)], sw=4, amp=.8, stroke=s.t["seal"])
    s.ln([(260, 66), (282, 98), (258, 124), (278, 152)], sw=4, amp=.8, stroke=s.t["crown"])
    s.star(56, 190, 11, 5); s.star(268, 188, 10, 4.5); s.sparkle(84, 36, 6); s.sparkle(244, 34, 6)
    s.circ(46, 52, 3.5, fill=s.t["crown"], sw=2.5); s.circ(280, 60, 3.5, fill=s.t["seal"], sw=2.5)


ILLU = dict(zip(("sin-deseos", "sin-familia", "invitacion-caducada", "no-encontrado", "sin-conexion", "todo-reservado"),
                (sin_deseos, sin_familia, invitacion_caducada, no_encontrado, sin_conexion, carta_completa)))


def illustration(name, suf):
    s = Scene(name, THEMES[suf]); ILLU[name](s); return s.svg()


# ---------- pattern ----------
def pattern(dark):
    ink, bg, op = (PAPER, NIGHT, .38) if dark else (INK, PAPER, .42)
    T = 240; s = Scene("estrellas" + ("-dark" if dark else ""), dict(ink=ink, paper=bg, crown=CROWN, seal=SEAL, soft=ink, softop=.1), sw=3)
    motifs = {}
    def motif(key, fn):
        s.out = []; fn(); motifs[key] = "".join(s.out)
    def star():
        s.poly(star_pts(0, 0, 11, 5), fill=CROWN, amp=.4, step=8, sw=3)
    def star2():
        s.poly(star_pts(0, 0, 8, 3.6, rot=-80), fill="none", amp=.4, step=8, sw=3)
    def crown():
        crown_shape(s, 0, 0, 30, 20, sw=3)
    def env():
        s.poly([(-14, -9), (14, -9), (14, 9), (-14, 9)], fill="none", amp=.4, step=8, sw=3); s.ln([(-12, -7), (0, 2), (12, -7)], sw=3, amp=.3, step=8, over=.5)
    def dot():
        s.circ(0, 0, 3.4, fill=SEAL, sw=2)
    motif("star", star); motif("star2", star2); motif("crown", crown); motif("env", env); motif("dot", dot)
    items = [("star", 38, 40, 0, 1), ("env", 140, 28, -12, 1), ("crown", 200, 88, 8, 1), ("star2", 96, 96, 14, 1), ("dot", 44, 124, 0, 1),
             ("env", 52, 190, 10, 1), ("star", 150, 168, 20, 1), ("crown", 120, 222, -6, 1), ("dot", 214, 160, 0, 1), ("star2", 212, 218, -10, 1), ("dot", 172, 114, 0, 1)]
    uses = []
    for k, x, y, r, sc in items:
        for dx in (-T, 0, T):
            for dy in (-T, 0, T):
                if -22 < x + dx < T + 22 and -22 < y + dy < T + 22:
                    uses.append(f'<use href="#m-{k}" transform="translate({x+dx} {y+dy}) rotate({r})"/>')
    defs = "".join(f'<g id="m-{k}">{v}</g>' for k, v in motifs.items())
    inner = f'<defs>{defs}</defs><rect width="{T}" height="{T}" fill="{bg}"/><g opacity="{.6 if dark else .55}">{"".join(uses)}</g>'
    return inner, T


def pattern_svg(dark):
    inner, T = pattern(dark)
    # strokes of the outline motifs are dimmed through a wrapper opacity on the stroke only: keep fills at full colour
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {T} {T}" width="{T}" height="{T}">{inner}</svg>\n'


# ---------- stickers ----------
B = 7  # paper border


class Sticker:
    def __init__(s, name): s.s = Scene(name, THEMES[""], sw=6); s.layers = []
    def __getattr__(s, k): return getattr(s.s, k)
    def svg(s, tf="", w=160):
        art = "".join(s.s.out)
        # border layers: every path again, as a fat Papel stroke (+ a faint Tinta halo)
        import re
        def fat(extra, col, op=None):
            def f(m):
                sw = float(m.group(2)) if m.group(2) else 0
                return f'<path d="{m.group(1)}" fill="{col}" stroke="{col}" stroke-width="{sw + extra}" stroke-linecap="round" stroke-linejoin="round"' + (f' opacity="{op}"' if op else "") + "/>"
            return re.sub(r'<path d="([^"]+)" fill="[^"]*"(?: stroke="[^"]*" stroke-width="([\d.]+)")?[^>]*/>', f, art)
        return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {w}" width="{w}" height="{w}"><g transform="{tf}">'
                f'{fat(2*B+5, INK, .22)}{fat(2*B, PAPER)}{art}</g></svg>\n')


def st_corona(k):
    k.poly([(30, 116), (34, 62), (60, 90), (80, 46), (100, 90), (126, 62), (130, 116)], fill=CROWN, amp=.5, step=10, stroke=INK)
    k.poly([(30, 112), (130, 112), (128, 130), (32, 130)], fill=CROWN, amp=.5, step=12)
    for x, y in ((34, 56), (80, 40), (126, 56)): k.circ(x, y, 7.5, fill=SEAL, sw=3)
    k.circ(80, 121, 4.5, fill=SEAL, sw=2.5)


def st_carta(k):
    k.g("rotate(-8 80 84)", lambda: (
        k.poly([(28, 52), (132, 52), (132, 118), (28, 118)], fill=PAPER, amp=.6), k.ln([(32, 56), (80, 92), (128, 56)], sw=5),
        k.circ(80, 94, 11, fill=SEAL, sw=4), k.star(80, 94, 5, 2.4, fill=CROWN, sw=1.5)))
    k.poly([(120, 36), (140, 38), (138, 58), (118, 56)], fill=CROWN, amp=.3, step=8, sw=3.5)


def st_regalo(k):
    k.poly([(40, 78), (120, 78), (120, 134), (40, 134)], fill=SEAL, amp=.6)
    k.poly([(32, 62), (128, 62), (128, 80), (32, 80)], fill=SEAL, amp=.6)
    k.poly([(72, 62), (88, 62), (88, 134), (72, 134)], fill=CROWN, amp=.4, sw=4)
    k.poly([(80, 62), (60, 38), (46, 48), (80, 62)], fill=CROWN, amp=.4, step=8, sw=4.5)
    k.poly([(80, 62), (100, 38), (114, 48), (80, 62)], fill=CROWN, amp=.4, step=8, sw=4.5)


def st_estrella(k):
    k.poly(star_pts(80, 86, 56, 25), fill=CROWN, amp=.8, step=12, sw=6)
    k.ln([(66, 78), (72, 66)], sw=3.5, amp=.2, over=0, stroke=PAPER)
    k.circ(70, 92, 3, fill=INK, stroke="none"); k.circ(90, 92, 3, fill=INK, stroke="none"); k.ln([(73, 102), (80, 107), (87, 102)], sw=3, amp=.2, over=0)


def st_camello(k):
    k.ln([(44, 98), (30, 100), (26, 114)], sw=5)  # tail
    for x, y in ((50, 142), (68, 144), (96, 144), (112, 140)): k.ln([(x, 106), (x - 2, y)], sw=7)
    k.poly([(36, 92), (46, 76), (58, 56), (66, 68), (78, 74), (88, 52), (98, 72), (112, 82), (118, 96), (110, 110), (80, 112), (46, 108)], fill=CROWN, amp=.6, step=9)
    k.ln([(114, 84), (122, 64), (126, 44)], sw=11, stroke=INK, over=0); k.ln([(114, 84), (122, 64), (126, 44)], sw=2, stroke=CROWN, over=0)
    k.poly([(116, 34), (134, 30), (150, 40), (146, 50), (126, 52)], fill=CROWN, amp=.5, step=8, sw=4.5)
    k.circ(135, 38, 2.2, fill=INK, stroke="none"); k.ln([(122, 32), (120, 22)], sw=4)
    k.poly([(62, 86), (96, 84), (98, 112), (62, 114)], fill=SEAL, amp=.4, step=8, sw=4)
    k.ln([(64, 94), (96, 92)], sw=3, stroke=CROWN, amp=.2, over=0); k.star(80, 103, 5, 2.4, fill=CROWN, sw=1.5)


def st_roscon(k):
    k.add(ellipse(80, 84, 58, 46, k.nx(), var=1.8, n=12) + " " + ellipse(80, 86, 24, 17, k.nx(), var=1, n=9), fill=CROWN, extra='fill-rule="evenodd"')
    for a, c in ((200, SEAL), (250, PAPER), (300, SEAL), (350, PAPER), (40, SEAL), (90, PAPER), (140, SEAL)):
        x, y = 80 + 41 * math.cos(math.radians(a)), 85 + 31 * math.sin(math.radians(a))
        k.circ(x, y, 7, ry=5, rot=a + 90, fill=c, sw=3)
    for a in range(0, 360, 36):
        x, y = 80 + 41 * math.cos(math.radians(a + 18)), 85 + 31 * math.sin(math.radians(a + 18))
        k.circ(x, y, 1.6, fill=INK, stroke="none")


STICK = dict(corona=st_corona, carta=st_carta, regalo=st_regalo, estrella=st_estrella, camello=st_camello, roscon=st_roscon)


def sticker(name):
    k = Sticker("sticker-" + name); STICK[name](k)
    return k.svg("rotate(%d 80 80)" % {"corona": -4, "carta": 0, "regalo": 4, "estrella": -6, "camello": 0, "roscon": 5}[name])


# ---------- sheet ----------
def sheet():
    W, pw = 2060, 1030; parts = []; y0 = 0
    for half, (suf, bg, fg) in enumerate((("", PAPER, INK), ("-dark", NIGHT, PAPER))):
        x0 = half * pw; parts.append(f'<rect x="{x0}" y="0" width="{pw}" height="1180" fill="{bg}"/>')
        parts.append(f'<text x="{x0+24}" y="34" font-family="Helvetica" font-size="16" font-weight="bold" fill="{fg}">{"Luz" if half == 0 else "Oscuro"} · estados vacíos 320 × 240</text>')
        for i, n in enumerate(ILLU):
            x, y = x0 + 24 + (i % 3) * 330, 50 + (i // 3) * 262
            parts.append(f'<svg x="{x}" y="{y}" width="320" height="240" viewBox="0 0 320 240">{illustration(n, suf).split(">", 1)[1].rsplit("</svg>", 1)[0]}</svg>')
            parts.append(f'<text x="{x+4}" y="{y+250}" font-family="Helvetica" font-size="12" fill="{fg}" opacity=".6">{n}{suf}</text>')
        inner, T = pattern(half == 1); pid = f"p{half}"
        parts.append(f'<defs><pattern id="{pid}" width="{T}" height="{T}" patternUnits="userSpaceOnUse" x="{x0+24}" y="590">{inner.replace("id=" + chr(34) + "m-", "id=" + chr(34) + f"{pid}m-").replace("#m-", f"#{pid}m-")}</pattern></defs>')
        parts.append(f'<text x="{x0+24}" y="582" font-family="Helvetica" font-size="12" fill="{fg}" opacity=".6">estrellas{suf}</text>')
        parts.append(f'<rect x="{x0+24}" y="590" width="{pw-48}" height="240" fill="url(#{pid})"/>')
        parts.append(f'<text x="{x0+24}" y="866" font-family="Helvetica" font-size="12" fill="{fg}" opacity=".6">pegatinas 160 × 160</text>')
        for i, n in enumerate(STICK):
            body = sticker(n).split(">", 1)[1].rsplit("</svg>", 1)[0]
            parts.append(f'<svg x="{x0+24+i*166}" y="876" width="160" height="160" viewBox="0 0 160 160">{body}</svg>')
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="1060" viewBox="0 0 {W} 1060">{"".join(parts)}</svg>'
    tmp = ROOT / "illustrations" / ".sheet.svg"; tmp.write_text(svg)
    subprocess.run(["rsvg-convert", str(tmp), "-o", str(ROOT / "illustrations" / "illustrations-sheet.png")], check=True); tmp.unlink()


def main():
    for d in ("illustrations", "patterns", "stickers"): (ROOT / d).mkdir(exist_ok=True)
    for n in ILLU:
        for suf in THEMES: (ROOT / "illustrations" / f"{n}{suf}.svg").write_text(illustration(n, suf))
    for dark in (False, True): (ROOT / "patterns" / f"estrellas{'-dark' if dark else ''}.svg").write_text(pattern_svg(dark))
    for n in STICK: (ROOT / "stickers" / f"{n}.svg").write_text(sticker(n))
    sheet()


if __name__ == "__main__": main()
