"""Arial / Helvetica と字幅が同じ Liberation フォントから、文字の寸法表を JS として出力する。
使い方: python3 metrics.py <Liberation フォントのディレクトリ> > metrics.js
"""
import json, sys
from fontTools.ttLib import TTFont

RANGES = [(0x20, 0x250), (0x370, 0x530), (0x2010, 0x2060), (0x20A0, 0x20C0), (0x2100, 0x2300), (0x2500, 0x2670)]
FILES = {"sans": "LiberationSans-Regular", "sansBold": "LiberationSans-Bold",
         "mono": "LiberationMono-Regular", "monoBold": "LiberationMono-Bold"}
print("// metrics.py が生成。1em = 2048 とした [字送り, 上端, 下端]。")
print("globalThis.__metrics={")
for key, name in FILES.items():
    font = TTFont(f"{sys.argv[1]}/{name}.ttf")
    cmap, hmtx, glyf, hhea = font.getBestCmap(), font["hmtx"], font["glyf"], font["hhea"]
    table = {}
    for lo, hi in RANGES:
        for c in range(lo, hi):
            if c in cmap:
                g = glyf[cmap[c]]
                table[c] = [hmtx[cmap[c]][0], getattr(g, "yMax", 0), getattr(g, "yMin", 0)]
    print(f"{key}:{{ascent:{hhea.ascent},descent:{-hhea.descent},glyphs:{json.dumps(table, separators=(',', ':'))}}},")
print("};")
