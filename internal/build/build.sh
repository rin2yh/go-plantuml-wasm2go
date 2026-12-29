#!/bin/sh
# internal/engine（QuickJS と plantuml.js）、internal/graphviz/viz（Graphviz）、internal/stdlib/C4 を生成する。
# 必要: go, gcc, git, node, npm, wasm2go, zig（既定は python3 -m ziglang。ZIG=zig で変更可）
set -eu
cd "$(dirname "$0")"

PLANTUML_VERSION=1.2026.10
STDLIB_COMMIT=d41fb0988b533c2cae0fe4b44d698ebfd42e49cd
QUICKJS_COMMIT=f7a7f0748a4a9fa05e6efc3a2c9e5c6eaefaba7a
ZIG=${ZIG:-python3 -m ziglang}
OUT=../engine
W=work

mkdir -p "$W"
if [ ! -d "$W/quickjs" ]; then
  git init -q "$W/quickjs"
  git -C "$W/quickjs" fetch -q --depth 1 https://github.com/quickjs-ng/quickjs "$QUICKJS_COMMIT"
  git -C "$W/quickjs" checkout -q FETCH_HEAD
fi
if [ ! -d "$W/stdlib-$STDLIB_COMMIT" ]; then
  # C4 だけを取り出す。ほかのライブラリには数百 MB の画像がある
  rm -rf "$W/stdlib.git"
  git init -q "$W/stdlib.git"
  git -C "$W/stdlib.git" remote add origin https://github.com/plantuml/plantuml-stdlib
  git -C "$W/stdlib.git" fetch -q --depth 1 --filter=blob:none origin "$STDLIB_COMMIT"
  git -C "$W/stdlib.git" sparse-checkout set stdlib/C4
  git -C "$W/stdlib.git" checkout -q FETCH_HEAD
  mv "$W/stdlib.git" "$W/stdlib-$STDLIB_COMMIT"
fi
rm -rf ../stdlib/C4
cp -r "$W/stdlib-$STDLIB_COMMIT/stdlib/C4" ../stdlib/C4
if [ ! -d "$W/core-$PLANTUML_VERSION" ]; then
  (cd "$W" && npm pack --silent "@plantuml/core@$PLANTUML_VERSION" >/dev/null &&
    tar xzf "plantuml-core-$PLANTUML_VERSION.tgz" && mv package "core-$PLANTUML_VERSION")
fi
ENGINE="$W/core-$PLANTUML_VERSION/plantuml.js"

# 末尾の export 文から renderToString の短縮名を取り出す
FN=$(tail -c 300 "$ENGINE" | sed -n 's/.*[{,]\([A-Za-z0-9_$]*\) as renderToString.*/\1/p')
[ -n "$FN" ] || { echo "renderToString export not found" >&2; exit 1; }
# パイプにすると失敗が隠れるため、ファイルを経由する
node optimize.mjs < "$ENGINE" > "$W/plantuml.js"
{
  cat metrics.js shim.js
  echo '(()=>{'
  sed 's/^export{[^}]*};*[[:space:]]*$//' "$W/plantuml.js"
  echo "globalThis.__renderToString=$FN;})();"
} > "$W/bundle.js"

SRC="$W/quickjs/quickjs.c $W/quickjs/libregexp.c $W/quickjs/libunicode.c $W/quickjs/dtoa.c"
gcc -O2 -D_GNU_SOURCE -DCOMPILER -I"$W/quickjs" host.c $SRC -lm -lpthread -o "$W/compile"
"$W/compile" < "$W/bundle.js" > "$W/plantuml.bc"
gzip -9 -n < "$W/plantuml.bc" > "$OUT/plantuml.bc.gz"

# テーマ sunlust は GPL 3+ なので同梱しない。1 テーマが 1 行に入っている
THEMES="$W/core-$PLANTUML_VERSION/themes.js"
[ "$(grep -c '^g\.PLANTUML_THEMES\["sunlust"\]=' "$THEMES")" = 1 ] || { echo "theme sunlust not found" >&2; exit 1; }
grep -v '^g\.PLANTUML_THEMES\["sunlust"\]=' "$THEMES" > "$W/themes.js"
if grep -n 'license: *[AL]*GPL' "$W/themes.js" | cut -c1-80 | grep .; then
  echo "a GPL theme is left in themes.js" >&2
  exit 1
fi
cp "$W/core-$PLANTUML_VERSION/emoji.js" "$W/core-$PLANTUML_VERSION/openiconic.js" "$W"

mkdir -p "$OUT/resources"
for f in themes emoji openiconic; do
  gzip -9 -n < "$W/$f.js" > "$OUT/resources/$f.js.gz"
done

$ZIG cc -target wasm32-wasi -mexec-model=reactor -O2 -D_GNU_SOURCE \
  -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_PROCESS_CLOCKS \
  -lwasi-emulated-signal -lwasi-emulated-process-clocks \
  -Wl,-z,stack-size=16777216 -s \
  -I"$W/quickjs" host.c $SRC -o "$W/engine.wasm"
# 既定のアセンブリ出力は QuickJS のジャンプテーブルで失敗するため -pure を使う
wasm2go -pure -i "$W/engine.wasm" -o "$OUT/engine.go" -pkg engine \
  -import github.com/rin2yh/plantuml-go/internal/engine

go run ./vizwasm < "$W/core-$PLANTUML_VERSION/viz-global.js" > "$W/viz.wasm"
mkdir -p ../graphviz/viz
wasm2go -pure -i "$W/viz.wasm" -o ../graphviz/viz/viz.go -pkg viz \
  -import github.com/rin2yh/plantuml-go/internal/graphviz/viz
