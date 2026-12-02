import sys, pathlib, json
exec(open(pathlib.Path(__file__).parent / "build2.py").read().split("# key:")[0])
def wm(k, color, x, cy, h):
    W = WM[k]; s = h / W["h"]
    return f'<path fill="{color}" transform="translate({x - W["x0"]*s:.2f} {cy - (W["y0"] + W["h"]/2)*s:.2f}) scale({s:.5f})" d="{W["d"]}"/>', W["w"] * s
def svgf(inner, w, h): return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w:.0f} {h:.0f}">{inner}</svg>'
K = pathlib.Path(sys.argv[2]); [ (K / s).mkdir(parents=True, exist_ok=True) for s in ("svg", "png", "web", "board") ]
c = dict(I="#2D4E9C", A="#F7C843", B="#E94B3C", P="#FFFDF6")
cr = {**c, "I": c["P"]}
def small(c, fill_env=True): return (
    f'<path fill="{c["A"]}" stroke="{c["I"]}" stroke-width="18" {RJ} d="M46 108 L60 46 L97 84 L128 30 L159 84 L196 46 L210 108 Z"/>'
    f'<rect x="30" y="104" width="196" height="124" rx="16" fill="{c["P"] if fill_env else "none"}" stroke="{c["I"]}" stroke-width="20"/>'
    f'<path d="M48 122 L128 180 L208 122" fill="none" stroke="{c["I"]}" stroke-width="18" {RJ}/>'
    f'<g fill="{c["B"]}"><circle cx="60" cy="36" r="15"/><circle cx="128" cy="20" r="16"/><circle cx="196" cy="36" r="15"/></g>')
mk = lambda col, bg: dict(I=col, A=col, B=col, P=bg)
WH, WCY = 116, 140
def H(sym, col): t, ww = wm("p8", col, 292, WCY, WH); return sym + t, 292 + ww + 8, 256
def S(sym, col):
    h = WH * .82; ww = WM["p8"]["w"] * h / WM["p8"]["h"]; W = max(256, ww + 16)
    t, _ = wm("p8", col, (W - ww) / 2, 256 + 34 + h / 2, h); return f'<g transform="translate({(W-256)/2:.1f} 0)">{sym}</g>' + t, W, 256 + 40 + h
s8_cache = {}
variants = {"": (c, c["I"]), "-reversed": (cr, c["P"]), "-black": (mk("#111111", "#FFFFFF"), "#111111"), "-white": (mk("#FFFFFF", "#2D4E9C"), "#FFFFFF")}
files = {}
for suf, (cc, wc) in variants.items():
    sym = s8(cc); s8_cache[suf] = sym
    files[f"symbol{suf}"] = (sym, 256, 256)
    files[f"symbol-small{suf}"] = (small(cc), 256, 256)
    files[f"horizontal{suf}"] = H(sym, wc)
    i, w, h = S(sym, wc); files[f"stacked{suf}"] = (i, w, h)
    t, ww = wm("p8", wc, 4, 64, 116); files[f"wordmark{suf}"] = (t, ww + 8, 128)
icon = lambda pad=.72, r=56: f'<rect width="256" height="256" rx="{r}" fill="{c["I"]}"/><g transform="translate(128 132) scale({pad}) translate(-128 -128)">{small(cr, False).replace(cr["P"], c["P"])}</g>'
files["app-icon"] = (icon(), 256, 256)
files["app-icon-maskable"] = (icon(.56, 0), 256, 256)
for n, (i, w, h) in files.items(): (K / "svg" / f"{n}.svg").write_text(svgf(i, w, h))
(K / "web" / "favicon.svg").write_text(svgf(small(c), 256, 256))
json.dump({k: [round(v[1]), round(v[2])] for k, v in files.items()}, open(K / "svg" / "_sizes.json", "w"))

def lum(h):
    r = [int(h[i:i+2], 16) / 255 for i in (1, 3, 5)]; r = [x / 12.92 if x <= .04045 else ((x + .055) / 1.055) ** 2.4 for x in r]
    return .2126 * r[0] + .7152 * r[1] + .0722 * r[2]
def cr_(a, b): a, b = sorted((lum(a), lum(b)), reverse=True); return (a + .05) / (b + .05)
def cmyk(h):
    r, g, b = [int(h[i:i+2], 16) / 255 for i in (1, 3, 5)]; k = 1 - max(r, g, b)
    return "0 0 0 100" if k == 1 else " ".join(str(round((1 - x - k) / (1 - k) * 100)) for x in (r, g, b)) + f" {round(k*100)}"
pairs = {"Ink on Paper": ("#2D4E9C", "#FFFDF6"), "Paper on Ink": ("#FFFDF6", "#2D4E9C"), "Ink on Crown yellow": ("#2D4E9C", "#F7C843"),
         "Seal red on Paper": ("#E94B3C", "#FFFDF6"), "Paper on Seal red": ("#FFFDF6", "#E94B3C"), "Crown yellow on Paper": ("#F7C843", "#FFFDF6")}
meta = {"contrast": {k: round(cr_(*v), 2) for k, v in pairs.items()}, "cmyk": {k: cmyk(v) for k, v in c.items()},
        "rgb": {k: tuple(int(v[i:i+2], 16) for i in (1, 3, 5)) for k, v in c.items()}}
json.dump(meta, open(K / "board" / "_meta.json", "w"), indent=1); print(json.dumps(meta))
