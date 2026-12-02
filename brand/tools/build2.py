import json, math, random, sys, pathlib
WM = json.load(open(sys.argv[1])); OUT = pathlib.Path(sys.argv[2])

def catmull(pts, closed=True):
    n = len(pts); d = f"M{pts[0][0]:.1f} {pts[0][1]:.1f}"
    for i in range(n if closed else n - 1):
        p0 = pts[(i - 1) % n] if (closed or i > 0) else pts[i]
        p1, p2 = pts[i], pts[(i + 1) % n]
        p3 = pts[(i + 2) % n] if (closed or i + 2 < n) else p2
        c1 = (p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6)
        c2 = (p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6)
        d += f" C{c1[0]:.1f} {c1[1]:.1f} {c2[0]:.1f} {c2[1]:.1f} {p2[0]:.1f} {p2[1]:.1f}"
    return d + (" Z" if closed else "")

def blob(cx, cy, r, n, var, seed):
    R = random.Random(seed)
    return catmull([(cx + (r + R.uniform(-var, var)) * math.cos(2 * math.pi * (i + R.uniform(-.15, .15)) / n),
                     cy + (r + R.uniform(-var, var)) * math.sin(2 * math.pi * (i + R.uniform(-.15, .15)) / n)) for i in range(n)])

def wobbly(pts, seed, amp=2.0, sub=4):
    R = random.Random(seed); out = []
    for a, b in zip(pts, pts[1:]):
        for k in range(sub):
            t = k / sub
            out.append((a[0] + (b[0] - a[0]) * t + R.uniform(-amp, amp), a[1] + (b[1] - a[1]) * t + R.uniform(-amp, amp)))
    out.append(pts[-1]); return catmull(out, closed=False)

def stamp(x, y, w, h, r, nx, ny):
    d = f"M{x} {y}"
    for i in range(nx): cx = x + w * (i + .5) / nx; d += f" L{cx-r:.1f} {y} A{r} {r} 0 0 0 {cx+r:.1f} {y}"
    d += f" L{x+w} {y}"
    for i in range(ny): cy = y + h * (i + .5) / ny; d += f" L{x+w} {cy-r:.1f} A{r} {r} 0 0 0 {x+w} {cy+r:.1f}"
    d += f" L{x+w} {y+h}"
    for i in range(nx): cx = x + w - w * (i + .5) / nx; d += f" L{cx+r:.1f} {y+h} A{r} {r} 0 0 0 {cx-r:.1f} {y+h}"
    d += f" L{x} {y+h}"
    for i in range(ny): cy = y + h - h * (i + .5) / ny; d += f" L{x} {cy+r:.1f} A{r} {r} 0 0 0 {x} {cy-r:.1f}"
    return d + " Z"

RJ = 'stroke-linejoin="round" stroke-linecap="round"'
def s1(c): return (f'<path fill="{c["A"]}" stroke="{c["A"]}" stroke-width="18" {RJ} d="M46 120 L60 62 L96 96 L128 50 L160 96 L196 62 L210 120 Z"/>'
    f'<g fill="{c["A"]}"><circle cx="60" cy="56" r="17"/><circle cx="128" cy="42" r="19"/><circle cx="196" cy="56" r="17"/></g>'
    f'<rect x="26" y="108" width="204" height="122" rx="30" fill="{c["I"]}"/>'
    f'<path d="M56 132 L128 182 L200 132" fill="none" stroke="{c["P"]}" stroke-width="16" {RJ}/>')
def s2(c): return (f'<path fill="{c["I"]}" fill-rule="evenodd" d="M44 62 H212 Q228 62 228 78 V194 Q228 210 212 210 H44 Q28 210 28 194 V78 Q28 62 44 62 Z M50 72 Q44 72 44 78 V194 Q44 200 50 200 H206 Q212 200 212 194 V78 Q212 72 206 72 Z"/>'
    f'<path d="M48 80 L128 142 L208 80" fill="none" stroke="{c["I"]}" stroke-width="9" {RJ}/>'
    f'<path fill="{c["B"]}" d="{blob(128, 150, 42, 11, 3.5, 7)}"/>'
    f'<path fill="{c["P"]}" stroke="{c["P"]}" stroke-width="5" {RJ} d="M104 162 L108 134 L119 147 L128 128 L137 147 L148 134 L152 162 Z"/>')
def s3(c): return ('<g transform="translate(30 0) skewX(-11)">'
    f'<g transform="rotate(10 168 90)"><path fill="{c["A"]}" stroke="{c["A"]}" stroke-width="14" {RJ} d="M118 112 L126 60 L150 86 L170 50 L190 86 L214 60 L222 112 Z"/><g fill="{c['B']}"><circle cx="126" cy="52" r="11"/><circle cx="170" cy="41" r="12"/><circle cx="214" cy="52" r="11"/></g></g>'
    f'<rect x="28" y="102" width="188" height="120" rx="16" fill="{c["B"]}"/>'
    f'<path d="M50 124 L122 174 L194 124" fill="none" stroke="{c["P"]}" stroke-width="15" {RJ}/></g>')
def s4(c): return (f'<path fill="{c["B"]}" d="M36 112 V60 L82 92 L128 38 L174 92 L220 60 V112 Z"/>'
    f'<rect x="36" y="124" width="184" height="96" fill="{c["I"]}"/>'
    f'<path fill="{c["A"]}" stroke="{c["P"]}" stroke-width="7" stroke-linejoin="miter" d="M36 124 L128 190 L220 124 Z"/>')
def s5(c): return (f'<path fill="{c["B"]}" d="{blob(128, 128, 114, 13, 6, 3)}"/>'
    f'<circle cx="128" cy="128" r="93" fill="none" stroke="{c["P"]}" stroke-width="3"/>'
    f'<path fill="{c["P"]}" stroke="{c["P"]}" stroke-width="8" {RJ} d="M78 108 L88 74 L107 92 L128 62 L149 92 L168 74 L178 108 Z"/>'
    f'<rect x="72" y="118" width="112" height="68" rx="9" fill="none" stroke="{c["P"]}" stroke-width="10"/>'
    f'<path d="M82 128 L128 160 L174 128" fill="none" stroke="{c["P"]}" stroke-width="10" {RJ}/>')
def s6(c):
    crown = 'd="M50 112 L62 62 L96 94 L128 52 L160 94 L194 62 L206 112 Z"'
    tips = '<circle cx="62" cy="56" r="14"/><circle cx="128" cy="46" r="15"/><circle cx="194" cy="56" r="14"/>'
    env = '<rect x="38" y="104" width="180" height="112" rx="34"/>'
    sil = lambda col, w: f'<g fill="{col}" stroke="{col}" stroke-width="{w}" {RJ}><path {crown}/>{tips}{env}</g>'
    return ('<g transform="translate(128 134) scale(.86) translate(-128 -134)">' + sil(c["I"], 44) + sil(c["P"], 26)
        + f'<path fill="{c["A"]}" stroke="{c["A"]}" stroke-width="12" {RJ} {crown}/><g fill="{c["A"]}">{tips}</g>'
        + f'<g fill="{c["B"]}">{env}</g><path d="M66 128 L128 172 L190 128" fill="none" stroke="{c["P"]}" stroke-width="14" {RJ}/></g>')
def s7(c): return (f'<path fill="{c["B"]}" d="{stamp(38, 28, 180, 200, 7, 8, 9)}"/>'
    f'<rect x="54" y="44" width="148" height="168" fill="{c["P"]}"/>'
    f'<path fill="{c["A"]}" stroke="{c["A"]}" stroke-width="8" {RJ} d="M78 116 L88 76 L108 98 L128 64 L148 98 L168 76 L178 116 Z"/>'
    f'<rect x="72" y="122" width="112" height="70" rx="5" fill="{c["I"]}"/>'
    f'<path d="M84 134 L128 164 L172 134" fill="none" stroke="{c["P"]}" stroke-width="8" {RJ}/>')
def s8(c):
    R = random.Random(11); j = lambda p: (p[0] + R.uniform(-2.5, 2.5), p[1] + R.uniform(-2.5, 2.5))
    cr = [j(p) for p in [(54, 100), (66, 52), (98, 84), (130, 38), (160, 82), (194, 48), (204, 98)]]
    crown = "M" + " L".join(f"{x:.1f} {y:.1f}" for x, y in cr) + " Z"
    env = wobbly([(42, 108), (218, 104), (222, 214), (36, 218), (40, 108), (60, 106)], 5, 1.8, 4)
    fold = wobbly([(48, 118), (128, 172), (212, 112)], 9, 1.6, 4)
    return (f'<path fill="{c["A"]}" stroke="{c["I"]}" stroke-width="9" {RJ} d="{crown}"/>'
        f'<path fill="{c["P"]}" fill-opacity="0" d="M0 0"/>'
        f'<path d="{env}" fill="none" stroke="{c["I"]}" stroke-width="11" {RJ}/>'
        f'<path d="{fold}" fill="none" stroke="{c["I"]}" stroke-width="10" {RJ}/>'
        + "".join(f'<path fill="{c["B"]}" d="{blob(x, y - 9, 10, 7, 1.2, x)}"/>' for x, y in (cr[1], cr[3], cr[5])))

# key: (name, font label, concept, symbol fn, palette I A B P, reversed mode, wordmark height, wordmark centre y)
P = {
 "p1": ("Sobre goloso", "Caprasimo", "Corona de puntas redondas sobre un sobre macizo: gordita, golosa, de roscón.", s1, ("#2E1A12", "#FF7A1A", "#FFC83D", "#FFF4E6"), "swap", 116, 146),
 "p2": ("Carta lacrada", "Piazzolla", "El lacre que cierra la carta lleva grabada la corona.", s2, ("#1F3A2E", "#D9A441", "#B8322A", "#F6F0E4"), "ink", 104, 136),
 "p3": ("Carta al vuelo", "Shrikhand", "La carta sale disparada hacia Oriente con la corona ladeada.", s3, ("#1C1838", "#F4A81D", "#D7263D", "#FFF6EC"), "ink", 112, 150),
 "p4": ("Bloques", "Familjen Grotesk", "Corona, solapa y sobre como tres bloques de color puros.", s4, ("#2340B5", "#FFC629", "#E8412C", "#F2EFE8"), "swap", 112, 140),
 "p5": ("Lacre", "Gloock", "Sello de cera irregular con la carta coronada en relieve.", s5, ("#2E1A2B", "#C9A04A", "#A8231C", "#F7F2EA"), "ink", 104, 128),
 "p6": ("Pegatina", "Corben", "Pegatina de nevera con borde blanco, aire setentero.", s6, ("#3A2A1C", "#F7A072", "#6E7B35", "#FCEEDC"), "keep", 112, 140),
 "p7": ("Sello postal", "Besley", "Sello de correos dentado: la carta coronada ya va franqueada.", s7, ("#1E2A44", "#E2A321", "#C63A2B", "#F4ECDE"), "keep", 92, 128),
 "p8": ("Dibujo", "Gluten", "Trazada a mano, como la carta que escribe un niño.", s8, ("#2D4E9C", "#F7C843", "#E94B3C", "#FFFDF6"), "ink", 116, 140),
}
def pal(t): return dict(zip("IABP", t))
def rev(c, mode):
    if mode == "swap": return {**c, "I": c["P"], "P": c["I"]}
    if mode == "ink": return {**c, "I": c["P"]}
    return c
def mono(col, bg): return dict(I=col, A=col, B=col, P=bg)
def wm(k, color, x, cy, h):
    W = WM[k]; s = h / W["h"]
    return f'<path fill="{color}" transform="translate({x - W["x0"]*s:.2f} {cy - (W["y0"] + W["h"]/2)*s:.2f}) scale({s:.5f})" d="{W["d"]}"/>', W["w"] * s
def horiz(k, sym, col, h, cy):
    t, ww = wm(k, col, 292, cy, h); return sym + t, 292 + ww + 8, 256
def stacked(k, sym, col, h):
    ww = WM[k]["w"] * (h * .82) / WM[k]["h"]; W = max(256, ww + 16)
    t, _ = wm(k, col, (W - ww) / 2, 256 + 34 + h * .41, h * .82)
    return f'<g transform="translate({(W-256)/2:.1f} 0)">{sym}</g>' + t, W, 256 + 40 + h * .82
def svgf(inner, w, h): return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w:.0f} {h:.0f}">{inner}</svg>'
def place(inner, w, h, x, y, mw, mh):
    s = min(mw / w, mh / h); W, H = w * s, h * s
    return f'<svg x="{x + (mw-W)/2:.1f}" y="{y + (mh-H)/2:.1f}" width="{W:.1f}" height="{H:.1f}" viewBox="0 0 {w:.0f} {h:.0f}">{inner}</svg>'
def label(x, y, t, col="#6b6760"): return f'<text x="{x}" y="{y}" font-family="Helvetica" font-size="15" fill="{col}">{t}</text>'

over = []
for n, (k, (name, fontl, idea, fn, pl, rmode, wh, wcy)) in enumerate(P.items(), 1):
    c = pal(pl); cr = rev(c, rmode); d = OUT / f"{n:02d}-{k}"; d.mkdir(parents=True, exist_ok=True)
    sym, symr = fn(c), fn(cr)
    H, Hw, Hh = horiz(k, sym, c["I"], wh, wcy); HR, _, _ = horiz(k, symr, c["P"], wh, wcy)
    ST, Sw, Sh = stacked(k, sym, c["I"], wh)
    MB, _, _ = horiz(k, fn(mono("#111111", "#FFFFFF")), "#111111", wh, wcy)
    MW, _, _ = horiz(k, fn(mono("#FFFFFF", c["I"])), "#FFFFFF", wh, wcy)
    icon = f'<rect width="256" height="256" rx="56" fill="{c["I"]}"/><g transform="translate(128 128) scale(.74) translate(-128 -128)">{symr}</g>'
    for f, (i, w, h) in {"symbol": (sym, 256, 256), "symbol-reversed": (symr, 256, 256), "horizontal": (H, Hw, Hh), "horizontal-reversed": (HR, Hw, Hh),
                        "stacked": (ST, Sw, Sh), "mono-black": (MB, Hw, Hh), "mono-white": (MW, Hw, Hh), "app-icon": (icon, 256, 256)}.items():
        (d / f"{f}.svg").write_text(svgf(i, w, h))
    g = [f'<rect width="1600" height="1000" fill="#ECEAE6"/>',
         f'<text x="40" y="62" font-family="Helvetica" font-weight="bold" font-size="34" fill="#1d1b19">{n:02d} · {name}</text>',
         f'<text x="40" y="92" font-family="Helvetica" font-size="18" fill="#5d5952">Tipografía: {fontl} (OFL) · {idea}</text>']
    for j, (nm, key) in enumerate((("Tinta", "I"), ("Acento", "A"), ("Acento 2", "B"), ("Papel", "P"))):
        x = 1000 + j * 140
        g.append(f'<rect x="{x}" y="34" width="40" height="40" rx="8" fill="{c[key]}" stroke="#cfcac2"/>{label(x+48, 52, nm, "#333")}{label(x+48, 70, c[key])}')
    g.append(f'<rect x="40" y="112" width="760" height="380" rx="16" fill="{c["P"]}"/>' + place(H, Hw, Hh, 90, 162, 660, 280) + label(60, 476, "Horizontal"))
    g.append(f'<rect x="820" y="112" width="740" height="380" rx="16" fill="{c["I"]}"/>' + place(HR, Hw, Hh, 870, 162, 640, 280) + label(840, 476, "Invertida", c["P"]))
    g.append(f'<rect x="40" y="512" width="370" height="450" rx="16" fill="#FFFFFF"/>' + place(ST, Sw, Sh, 70, 552, 310, 350) + label(60, 946, "Apilada"))
    g.append(f'<rect x="430" y="512" width="370" height="450" rx="16" fill="{c["P"]}"/>' + place(sym, 256, 256, 485, 572, 260, 300) + label(450, 946, "Símbolo"))
    g.append(f'<rect x="820" y="512" width="370" height="217" rx="16" fill="#FFFFFF"/>' + place(MB, Hw, Hh, 850, 552, 310, 130) + label(840, 714, "Una tinta · negro"))
    g.append(f'<rect x="820" y="745" width="370" height="217" rx="16" fill="{c["I"]}"/>' + place(MW, Hw, Hh, 850, 785, 310, 130) + label(840, 946, "Una tinta · blanco", c["P"]))
    g.append(f'<rect x="1210" y="512" width="350" height="450" rx="16" fill="#FFFFFF"/>' + place(icon, 256, 256, 1240, 542, 140, 140) + label(1240, 706, "Icono de app"))
    g.append(f'<circle cx="1480" cy="612" r="58" fill="{c["I"]}"/>' + place(symr, 256, 256, 1442, 574, 76, 76) + label(1428, 706, "Avatar"))
    for sz, x in ((48, 1240), (32, 1310), (16, 1364)):
        g.append(f'<rect x="{x-4}" y="{780-sz/2-4}" width="{sz+8}" height="{sz+8}" rx="6" fill="{c["P"]}"/>' + place(sym, 256, 256, x, 780 - sz / 2, sz, sz))
    g.append(label(1240, 840, "Favicon 48 · 32 · 16 px"))
    g.append(f'<rect x="1240" y="866" width="290" height="44" rx="10" fill="#F3F1EC"/>' + place(sym, 256, 256, 1252, 876, 24, 24) + f'<text x="1286" y="894" font-family="Helvetica" font-size="15" fill="#333">Familista · Vuestras cartas</text>')
    (d / "sheet.svg").write_text(f'<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="1000" viewBox="0 0 1600 1000">{"".join(g)}</svg>')
    col, row = (n - 1) % 2, (n - 1) // 2; X, Y = 40 + col * 770, 110 + row * 220
    over.append(f'<rect x="{X}" y="{Y}" width="750" height="200" rx="16" fill="{c["P"]}"/>' + place(H, Hw, Hh, X + 50, Y + 34, 650, 130)
                + f'<text x="{X+20}" y="{Y+188}" font-family="Helvetica" font-size="15" fill="#6b6760">{n:02d} · {name} · {fontl}</text>')
(OUT / "00-overview.svg").write_text(f'<svg xmlns="http://www.w3.org/2000/svg" width="1580" height="1000" viewBox="0 0 1580 1000"><rect width="1580" height="1000" fill="#ECEAE6"/><text x="40" y="70" font-family="Helvetica" font-weight="bold" font-size="34" fill="#1d1b19">Familista · 8 propuestas</text>{"".join(over)}</svg>')
