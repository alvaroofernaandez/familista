# Web fonts

`web/static/fonts/Gluten.woff2` is a subset of `Gluten-Variable.ttf`: Latin with its extensions, pinned at the weight the
titles use (600). 24 KB instead of 140. To rebuild it (harfbuzz and woff2 from Homebrew):

```sh
U="U+0020-007E,U+00A0-017F,U+0218-021B,U+1E9E,U+2013-2014,U+2018-201A,U+201C-201E,U+2022,U+2026,U+2039-203A,U+20AC"
hb-subset --unicodes="$U" --no-hinting --instance="wght=600,slnt=0" \
  --layout-features="kern,mark,mkmk,ccmp,locl,liga,calt" -o Gluten.ttf brand/fonts/Gluten-Variable.ttf
woff2_compress Gluten.ttf
```

`SchibstedGrotesk.woff2` keeps its weight axis and takes the same set plus arrows, `×` and `−`, with `tnum` and `lnum`.
