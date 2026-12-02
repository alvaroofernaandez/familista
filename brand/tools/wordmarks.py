import json, sys
import uharfbuzz as hb
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.transformPen import TransformPen
fdir, out = sys.argv[1], sys.argv[2]
SPECS = {
 "p1": ("Caprasimo-Regular", "Familista", {}, 0),
 "p2": ("Piazzolla", "Familista", {"wght": 640, "opsz": 72}, 0),
 "p3": ("Shrikhand-Regular", "Familista", {}, 0),
 "p4": ("FamiljenGrotesk", "familista", {"wght": 700}, -20),
 "p5": ("Gloock-Regular", "Familista", {}, 0),
 "p6": ("Corben-Bold", "familista", {}, 0),
 "p7": ("Besley", "FAMILISTA", {"wght": 800}, 70),
 "p8": ("Gluten", "familista", {"wght": 640, "slnt": 0}, 0),
}
res = {}
for k, (fn, text, axes, track) in SPECS.items():
    path = f"{fdir}/{fn}.ttf"
    tt = TTFont(path)
    if "fvar" in tt: tt = instantiateVariableFont(tt, axes)
    gs, order = tt.getGlyphSet(), tt.getGlyphOrder()
    font = hb.Font(hb.Face(hb.Blob.from_file_path(path)))
    if axes: font.set_variations(axes)
    buf = hb.Buffer(); buf.add_str(text); buf.guess_segment_properties(); hb.shape(font, buf, {"kern": True})
    pen, bp, x = SVGPathPen(gs), BoundsPen(gs), 0
    for info, pos in zip(buf.glyph_infos, buf.glyph_positions):
        g = order[info.codepoint]; t = (1, 0, 0, -1, x + pos.x_offset, -pos.y_offset)
        gs[g].draw(TransformPen(pen, t)); gs[g].draw(TransformPen(bp, t))
        x += pos.x_advance + track
    xmin, ymin, xmax, ymax = bp.bounds
    res[k] = dict(font=fn, text=text, d=pen.getCommands(), x0=xmin, y0=ymin, w=xmax - xmin, h=ymax - ymin)
    print(k, fn, text, round(xmax - xmin), round(ymax - ymin))
json.dump(res, open(out, "w"))
