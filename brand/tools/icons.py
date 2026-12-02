"""Generate the 24 Familista hand-drawn icons, the sprite and the contact sheet.

Run: python3 -I brand/tools/icons.py   (stdlib only; PNG via rsvg-convert)
Add an icon: write a function returning items, register it in ICONS. Each item is
(kind, d-or-geometry, fill?) built with the helpers below; the seed is derived from the
icon name and the item index, so existing icons never change when you add one.
"""
import math, pathlib, subprocess, sys
sys.path.insert(0, str(pathlib.Path(__file__).parent))
from hand import *

ROOT = pathlib.Path(__file__).resolve().parents[1] / "icons"
FILL = ".18"  # fill-opacity for meaning-carrying fills


class Ctx:
    def __init__(s, name): s.seed, s.i, s.items = seed_of(name), 0, []
    def nx(s): s.i += 1; return s.seed + s.i * 31
    def L(s, *pts, over=.35, amp=.2): s.items.append(("s", line(pts, s.nx(), amp=amp, over=over)))
    def S(s, *pts, fill=False, amp=.2): s.items.append(("f" if fill else "s", shape(pts, s.nx(), amp=amp)))
    def C(s, cx, cy, r, fill=False, ry=None, rot=0): s.items.append(("f" if fill else "s", ellipse(cx, cy, r, ry or r, s.nx(), rot=rot, var=.18)))
    def D(s, cx, cy, r=1.1): s.items.append(("dot", ellipse(cx, cy, r, r, s.nx(), n=7, var=.1)))
    def star(s, cx, cy, R, r, fill=False, rot=-90): s.S(*star_pts(cx, cy, R, r, rot=rot), fill=fill)


def bow(c, cx, cy, k, tails=True):
    p = lambda x, y: (cx + x * k, cy + y * k)
    c.S(p(0, 0), p(-5, -4.6), p(-8.4, -2.6), p(-8, 1.2), p(-4.5, 3.2), fill=True)
    c.S(p(0, 0), p(5, -4.6), p(8.4, -2.6), p(8, 1.2), p(4.5, 3.2), fill=True)
    c.D(cx, cy, 1.2 * k + .3)
    if tails:
        c.L(p(-1, 2), p(-3.5, 9.5)); c.L(p(1, 2), p(3.5, 9.5))


def carta(c): c.S((3.5, 6), (20.5, 6), (20.5, 18.5), (3.5, 18.5), fill=True); c.L((4.5, 7.5), (12, 13.5), (19.5, 7.5))
def corona(c): c.S((4, 18.5), (3.5, 8), (8.5, 12.5), (12, 5.5), (15.5, 12.5), (20.5, 8), (20, 18.5), fill=True)
def regalo(c):
    c.S((4.5, 11.5), (19.5, 11.5), (19.5, 20.5), (4.5, 20.5), fill=True); c.S((3, 8), (21, 8), (21, 11.5), (3, 11.5))
    c.L((12, 8), (12, 20.5)); c.L((12, 8), (8, 3.8), (6.3, 5.8), (12, 8)); c.L((12, 8), (16, 3.8), (17.7, 5.8), (12, 8))
def deseo_estrella(c): c.star(12, 12.6, 9.6, 4.3, fill=True)
def enlace(c): c.C(8.8, 15.2, 5.6, ry=2.9, rot=-45); c.C(15.2, 8.8, 5.6, ry=2.9, rot=-45)
def nota(c):
    c.S((4.5, 3.5), (19.5, 3.5), (19.5, 14.5), (13.5, 20.5), (4.5, 20.5), fill=True)
    c.L((19.5, 14.5), (13.5, 14.5), (13.5, 20.5)); c.L((8, 8.5), (16, 8.5)); c.L((8, 12.5), (11, 12.5))
def familia(c):
    c.C(7, 7, 2.8, fill=True); c.C(17, 7, 2.8, fill=True)
    c.L((3, 18.5), (3.8, 14.8), (7, 13.4), (9.6, 14.4)); c.L((14.4, 14.4), (17, 13.4), (20.2, 14.8), (21, 18.5))
    c.C(12, 16.2, 2.2, fill=True)
def persona(c): c.C(12, 8, 3.6, fill=True); c.L((4.5, 20.5), (5.5, 16), (12, 14), (18.5, 16), (19.5, 20.5))
def perfil_gestionado(c):
    c.C(9.5, 9, 3.3, fill=True); c.L((3.5, 20.5), (4.5, 16.2), (9.5, 14.6), (14.5, 16.2), (15.5, 20.5))
    c.L((15.8, 14.5), (18.2, 10.8)); c.C(19, 9, 1.9, fill=True)
def anadir(c): c.L((12, 5), (12, 19)); c.L((5, 12), (19, 12))
def editar(c): c.S((4, 20), (5.2, 15.2), (15.6, 4.8), (19.4, 8.6), (8.8, 19), fill=True); c.L((13, 7.5), (16.5, 11))
def borrar(c):
    c.L((4, 6.5), (20, 6.5)); c.L((9.5, 6.5), (9.5, 4), (14.5, 4), (14.5, 6.5))
    c.S((6, 7.5), (18, 7.5), (17, 20.5), (7, 20.5), fill=True); c.L((10.3, 11), (10.3, 17)); c.L((13.7, 11), (13.7, 17))
def compartir(c): c.L((5, 13), (5, 20), (19, 20), (19, 13)); c.L((12, 15), (12, 3.8)); c.L((8, 7.8), (12, 3.8), (16, 7.8))
def invitar(c):
    c.C(9.5, 8.2, 3.4, fill=True); c.L((3, 20.5), (4, 16), (9.5, 14.4), (14, 15.4))
    c.L((18.5, 5.5), (18.5, 12)); c.L((15.3, 8.7), (21.7, 8.7))
def reservar(c): bow(c, 12, 8.6, 1)
def reservado(c): bow(c, 8.6, 7.6, .72, tails=False); c.L((9, 15.5), (13.2, 20), (21, 11))
def sorpresa(c):
    c.L((3, 10), (7, 14.6), (12, 16.2), (17, 14.6), (21, 10)); c.L((6.6, 15.4), (5.2, 18.4)); c.L((12, 16.6), (12, 20)); c.L((17.4, 15.4), (18.8, 18.4))
def ocasion(c):
    c.S((3.5, 5.5), (20.5, 5.5), (20.5, 20.5), (3.5, 20.5), fill=True); c.L((3.5, 10), (20.5, 10))
    c.L((8, 3), (8, 7)); c.L((16, 3), (16, 7)); c.star(12, 15.4, 3.9, 1.8, fill=True)
def ajustes(c):
    for y, k in ((6, 9), (12, 15), (18, 11)):
        c.L((4, y), (k - 2.2, y), over=0); c.L((k + 2.2, y), (20, y), over=0); c.C(k, y, 1.9, fill=True)
def sugerencia(c):
    c.S((3.5, 4.5), (20.5, 4.5), (20.5, 16), (10.5, 16), (6, 20.5), (6, 16), (3.5, 16), fill=True)
    c.L((12, 6.8), (12, 13.2), over=.1); c.L((8.8, 10), (15.2, 10), over=.1)
def salir(c): c.L((9, 4), (4.5, 4), (4.5, 20), (9, 20)); c.L((9, 12), (20, 12)); c.L((16, 8), (20, 12), (16, 16))
def buscar(c): c.C(10.5, 10.5, 6, fill=True); c.L((15, 15), (20.5, 20.5))
def cerrar(c): c.L((6, 6), (18, 18)); c.L((18, 6), (6, 18))
def menu(c): c.L((4, 6.5), (20, 6.5)); c.L((4, 12), (20, 12)); c.L((4, 17.5), (14, 17.5))


ICONS = {n.replace("_", "-"): f for n, f in dict(
    carta=carta, corona=corona, regalo=regalo, deseo_estrella=deseo_estrella, enlace=enlace, nota=nota, familia=familia,
    persona=persona, perfil_gestionado=perfil_gestionado, anadir=anadir, editar=editar, borrar=borrar, compartir=compartir,
    invitar=invitar, reservar=reservar, reservado=reservado, sorpresa=sorpresa, ocasion=ocasion, ajustes=ajustes,
    sugerencia=sugerencia, salir=salir, buscar=buscar, cerrar=cerrar, menu=menu).items()}


def body(name):
    c = Ctx(name); ICONS[name](c); out = []
    for k, d in c.items:
        if k == "s": out.append(f'<path d="{d}"/>')
        elif k == "f": out.append(f'<path d="{d}" fill="currentColor" fill-opacity="{FILL}"/>')
        else: out.append(f'<path d="{d}" fill="currentColor" stroke-width="1"/>')
    return "".join(out)


G = 'fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"'


def main():
    (ROOT / "svg").mkdir(parents=True, exist_ok=True); sym = []
    for n in ICONS:
        b = body(n)
        (ROOT / "svg" / f"{n}.svg").write_text(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" {G}>{b}</svg>\n')
        sym.append(f'<symbol id="i-{n}" viewBox="0 0 24 24" {G}>{b}</symbol>')
    (ROOT / "sprite.svg").write_text('<svg xmlns="http://www.w3.org/2000/svg" style="display:none">' + "\n".join(sym) + "</svg>\n")
    sheet()


def sheet():
    cw, ch, cols = 232, 128, 6; names = list(ICONS); rows = math.ceil(len(names) / cols)
    parts = []
    for half, (bg, fg, tx) in enumerate(((PAPER, INK, "#6b6760"), (NIGHT, PAPER, "#aeb6cc"))):
        y0 = half * (rows * ch + 40) + 0
        parts.append(f'<rect x="0" y="{y0}" width="{cols*cw}" height="{rows*ch+40}" fill="{bg}"/>')
        parts.append(f'<text x="16" y="{y0+26}" font-family="Helvetica" font-size="15" font-weight="bold" fill="{fg}">{"Tinta sobre Papel" if half == 0 else "Papel sobre tinta oscura"} · 16 / 20 / 24 / 48 px</text>')
        for i, n in enumerate(names):
            x, y = (i % cols) * cw, y0 + 40 + (i // cols) * ch; b = body(n); cx = x + 14
            parts.append(f'<text x="{x+14}" y="{y+18}" font-family="Helvetica" font-size="12" fill="{tx}">{n}</text>')
            for s in (16, 20, 24, 48):
                parts.append(f'<svg x="{cx}" y="{y+34+(48-s)/2:.0f}" width="{s}" height="{s}" viewBox="0 0 24 24" color="{fg}" {G}>{b}</svg>'); cx += s + 14
    H = 2 * (rows * ch + 40)
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{cols*cw}" height="{H}" viewBox="0 0 {cols*cw} {H}">{"".join(parts)}</svg>'
    (ROOT / ".sheet.svg").write_text(svg)
    subprocess.run(["rsvg-convert", str(ROOT / ".sheet.svg"), "-o", str(ROOT / "icons-sheet.png")], check=True)
    (ROOT / ".sheet.svg").unlink()


if __name__ == "__main__": main()
