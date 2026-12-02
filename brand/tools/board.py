import json, re, sys, pathlib
K = pathlib.Path(sys.argv[1]); SZ = json.load(open(K / "svg/_sizes.json")); META = json.load(open(K / "board/_meta.json")); LBL = {}; LBL['Crown yellow on Paper'] = 'Corona sobre Papel'; LBL['Paper on Seal red'] = 'Papel sobre Lacre'; LBL['Seal red on Paper'] = 'Lacre sobre Papel'; LBL['Ink on Crown yellow'] = 'Tinta sobre Corona'; LBL['Paper on Ink'] = 'Papel sobre Tinta'; LBL['Ink on Paper'] = 'Tinta sobre Papel'
I, A, B, P = "#2D4E9C", "#F7C843", "#E94B3C", "#FFFDF6"
def inner(n): return re.sub(r"^<svg[^>]*>|</svg>$", "", (K / "svg" / f"{n}.svg").read_text())
def put(n, x, y, mw, mh, align="mid"):
    w, h = SZ[n]; s = min(mw / w, mh / h); W, H = w * s, h * s
    ox = x if align == "left" else x + (mw - W) / 2
    return f'<svg x="{ox:.1f}" y="{y + (mh-H)/2:.1f}" width="{W:.1f}" height="{H:.1f}" viewBox="0 0 {w} {h}">{inner(n)}</svg>'
def T(x, y, t, size=18, col="#2b2b2b", w="normal", anchor="start"):
    return f'<text x="{x}" y="{y}" font-family="Helvetica" font-size="{size}" font-weight="{w}" fill="{col}" text-anchor="{anchor}">{t}</text>'
def card(x, y, w, h, fill="#FFFFFF", label=None):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="20" fill="{fill}"/>' + (T(x + 24, y + h - 22, label, 16, "#77736b") if label else "")
def slide(body, bg="#ECEAE6"): return f'<svg xmlns="http://www.w3.org/2000/svg" width="1920" height="1080" viewBox="0 0 1920 1080"><rect width="1920" height="1080" fill="{bg}"/>{body}</svg>'
out = {}
# 1 · cover
out["01-cover"] = slide(put("stacked", 660, 230, 600, 520) + T(960, 840, "La carta de toda la familia", 34, I, "bold", "middle")
    + T(960, 1020, "Familista · Identidad de marca · v1 · diciembre 2026", 18, "#8a857c", anchor="middle"), P)
# 2 · mockups
g = [T(80, 92, "En contexto", 40, "#1d1b19", "bold")]
X = [80, 680, 1280]; Y = [140, 600]; W, H = 560, 420
# a) browser tab
x, y = X[0], Y[0]; g.append(card(x, y, W, H, label="Pestaña del navegador · favicon"))
g.append(f'<rect x="{x+30}" y="{y+40}" width="{W-60}" height="250" rx="14" fill="#DEE1E6"/><path d="M{x+50} {y+100} V{y+66} Q{x+50} {y+54} {x+62} {y+54} H{x+290} Q{x+302} {y+54} {x+302} {y+66} V{y+100} Z" fill="#FFFFFF"/>'
         + put("symbol-small", x + 66, y + 64, 26, 26) + T(x + 102, y + 84, "Familista · La carta de Lucía", 15, "#222")
         + f'<rect x="{x+30}" y="{y+100}" width="{W-60}" height="52" fill="#FFFFFF"/><rect x="{x+50}" y="{y+110}" width="{W-100}" height="32" rx="16" fill="#F1F3F4"/>'
         + T(x + 70, y + 132, "familista.alvarofernandez.dev/lucia", 15, "#444") + f'<rect x="{x+30}" y="{y+152}" width="{W-60}" height="138" fill="{P}"/>' + put("horizontal", x + 60, y + 180, 220, 80, "left"))
# b) phone home screen
x, y = X[1], Y[0]; g.append(card(x, y, W, H, label="Pantalla de inicio · icono de app"))
g.append(f'<rect x="{x+170}" y="{y+30}" width="220" height="330" rx="34" fill="#22252B"/><rect x="{x+180}" y="{y+40}" width="200" height="310" rx="26" fill="#9FB3C8"/>')
for i in range(12):
    cx, cy = x + 196 + (i % 4) * 44, y + 70 + (i // 4) * 62
    g.append(put("app-icon", cx, cy, 36, 36) if i == 5 else f'<rect x="{cx}" y="{cy}" width="36" height="36" rx="9" fill="#FFFFFF" fill-opacity=".55"/>')
g.append(T(x + 284, y + 180, "Familista", 10, "#FFFFFF", anchor="middle"))
# c) app screen
x, y = X[2], Y[0]; g.append(card(x, y, W, H, label="Cabecera de la app · lista"))
g.append(f'<rect x="{x+30}" y="{y+30}" width="{W-60}" height="320" rx="16" fill="{P}" stroke="#E7E1D4"/>' + put("horizontal", x + 50, y + 46, 170, 50, "left")
         + f'<circle cx="{x+W-66}" cy="{y+71}" r="16" fill="{A}"/>' + T(x + W - 66, y + 77, "L", 16, I, "bold", "middle")
         + T(x + 50, y + 140, "La carta de Lucía", 24, I, "bold"))
for i, (t, s) in enumerate((("Bici con cesta", "decathlon.es"), ("Puzle de 1000 piezas", "Nota: de paisajes"), ("Botas de lluvia amarillas", "Talla 34"))):
    yy = y + 160 + i * 58
    g.append(f'<rect x="{x+50}" y="{yy}" width="{W-100}" height="48" rx="12" fill="#FFFFFF" stroke="#EDE7DA"/><circle cx="{x+74}" cy="{yy+24}" r="6" fill="{B}"/>'
             + T(x + 92, yy + 22, t, 16, "#222", "bold") + T(x + 92, yy + 40, s, 13, "#7a756c"))
# d) real envelope
x, y = X[0], Y[1]; g.append(card(x, y, W, H, "#E9E4DA", label="Sobre impreso · campaña de Reyes"))
g.append(f'<g transform="rotate(-4 {x+280} {y+190})"><rect x="{x+70}" y="{y+60}" width="420" height="260" rx="6" fill="{P}" stroke="#DCD3C3"/>'
         + f'<path d="M{x+70} {y+60} L{x+280} {y+200} L{x+490} {y+60}" fill="none" stroke="#E6DDCC" stroke-width="3"/>'
         + f'<rect x="{x+404}" y="{y+76}" width="70" height="80" fill="{I}"/>' + put("symbol-reversed", x + 410, y + 84, 58, 64)
         + T(x + 100, y + 250, "Para: Sus Majestades de Oriente", 17, I, "bold") + T(x + 100, y + 276, "De: toda la familia, vía familista", 15, "#55606f") + '</g>')
# e) share card
x, y = X[1], Y[1]; g.append(card(x, y, W, H, label="Vista previa del enlace de invitación"))
g.append(f'<rect x="{x+60}" y="{y+36}" width="440" height="300" rx="16" fill="#E7F6DE"/><rect x="{x+80}" y="{y+52}" width="400" height="150" rx="10" fill="{I}"/>'
         + put("horizontal-reversed", x + 110, y + 82, 340, 90) + f'<rect x="{x+80}" y="{y+202}" width="400" height="82" fill="#F4FAF0"/>'
         + T(x + 96, y + 232, "Únete a la familia García en Familista", 17, "#1d1b19", "bold") + T(x + 96, y + 258, "Escribe tu carta y mira la de los demás.", 14, "#555")
         + T(x + 96, y + 278, "familista.alvarofernandez.dev", 12, "#7a756c") + T(x + 470, y + 320, "12:04 ✓✓", 12, "#6e8a62", anchor="end"))
# f) avatar + sizes
x, y = X[2], Y[1]; g.append(card(x, y, W, H, label="Avatar social · tamaños mínimos"))
g.append(f'<circle cx="{x+130}" cy="{y+150}" r="80" fill="{I}"/>' + put("symbol-reversed", x + 80, y + 98, 100, 100)
         + T(x + 240, y + 140, "familista", 26, "#1d1b19", "bold") + T(x + 240, y + 168, "@familista · cartas a los Reyes en familia", 15, "#6b6760"))
for sz, dx in ((64, 60), (48, 150), (32, 222), (24, 278), (16, 326)):
    g.append(put("symbol-small" if sz <= 48 else "symbol", x + dx, y + 290 - sz / 2, sz, sz) + T(x + dx + sz / 2, y + 340, f"{sz}", 12, "#8a857c", anchor="middle"))
out["02-mockups"] = slide("".join(g))
# 3 · specs
g = [T(80, 92, "Uso del logo", 40, "#1d1b19", "bold")]
g.append(card(80, 130, 900, 420, label="Área de respeto: x = altura de la corona, por los cuatro lados"))
w, h = SZ["horizontal"]; s = 560 / w; lx, ly = 250, 250; xx = 60 * s
g.append(f'<rect x="{lx-xx:.0f}" y="{ly-xx:.0f}" width="{560+2*xx:.0f}" height="{h*s+2*xx:.0f}" fill="none" stroke="{B}" stroke-dasharray="8 6" stroke-width="2"/>'
         + put("horizontal", lx, ly, 560, h * s) + T(lx - xx / 2, ly + h * s / 2 + 6, "x", 20, B, "bold", "middle") + T(lx + 280, ly - xx / 2 + 7, "x", 20, B, "bold", "middle"))
g.append(card(1000, 130, 840, 420, label="Tamaños mínimos"))
for i, (n, lab, mw) in enumerate((("horizontal", "Horizontal · 120 px / 30 mm", 120), ("stacked", "Apilada · 72 px / 20 mm", 72), ("symbol", "Símbolo · 49 px o más", 56), ("symbol-small", "Corte pequeño · 16–48 px", 32))):
    yy = 180 + i * 88; g.append(put(n, 1040, yy, mw, 64, "left") + T(1220, yy + 38, lab, 18, "#333"))
g.append(card(80, 570, 1180, 450, label="Colores · contraste WCAG medido"))
names = (("Tinta", I, "I"), ("Corona", A, "A"), ("Lacre", B, "B"), ("Papel", P, "P"))
for i, (n, hx, k) in enumerate(names):
    xx2 = 110 + i * 285; rgb = META["rgb"][k]
    g.append(f'<rect x="{xx2}" y="600" width="255" height="150" rx="14" fill="{hx}" stroke="#DDD6C8"/>' + T(xx2, 782, n, 20, "#1d1b19", "bold")
             + T(xx2, 806, f"HEX {hx}", 15, "#444") + T(xx2, 828, f"RGB {rgb[0]} {rgb[1]} {rgb[2]}", 15, "#444") + T(xx2, 850, f"CMYK ≈ {META['cmyk'][k]}", 15, "#444"))
cy = 890
for k, v in META["contrast"].items():
    k = LBL.get(k, k)
    ok = "AA texto" if v >= 4.5 else ("solo gráficos / texto ≥ 24 px" if v >= 3 else "nunca para texto")
    g.append(T(110 if cy < 960 else 640, cy if cy < 960 else cy - 90, f"{k}: {v}:1 · {ok}", 15, "#333")); cy += 30
g.append(card(1280, 570, 560, 450, label="No hacer"))
bad = [("deformar", 'transform="scale(1.5 .7)"'), ("recolorear", 'style="filter:hue-rotate(140deg)"'), ("girar", 'transform="rotate(-18 128 128)"'), ("fondo sin contraste", None)]
for i, (lab, tr) in enumerate(bad):
    bx, by = 1310 + (i % 2) * 260, 600 + (i // 2) * 190
    bg = f'<rect x="{bx}" y="{by}" width="240" height="160" rx="12" fill="{A if tr is None else "#F6F3EC"}"/>'
    sym = inner("symbol") if tr is None or "filter" in tr else f'<g {tr}>{inner("symbol")}</g>'
    if tr and "filter" in tr: sym = sym.replace(I, "#3FA35B").replace(A, "#C77DFF")
    g.append(bg + f'<svg x="{bx+70}" y="{by+20}" width="100" height="100" viewBox="0 0 256 256" overflow="visible">{sym}</svg>'
             + f'<path d="M{bx+206} {by+12} l22 22 m0 -22 l-22 22" stroke="{B}" stroke-width="5" stroke-linecap="round"/>' + T(bx + 14, by + 148, lab, 14, "#333"))
out["03-specs"] = slide("".join(g))
for n, s in out.items(): (K / "board" / f"{n}.svg").write_text(s)
