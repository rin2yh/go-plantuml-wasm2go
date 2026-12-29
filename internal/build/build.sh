#!/bin/sh
# internal/engine（QuickJS と plantuml.js）と internal/graphviz/viz（Graphviz）を生成し、NOTICE を更新する。
# 必要: go, gcc, git, curl, node, npm, zig（既定は python3 -m ziglang。ZIG=zig で変更可）
set -eu
cd "$(dirname "$0")"

PLANTUML_VERSION=1.2026.10
QUICKJS_COMMIT=f7a7f0748a4a9fa05e6efc3a2c9e5c6eaefaba7a
WASM2GO="go run github.com/goccy/wasm2go/cmd/wasm2go@72c98d6"
ZIG=${ZIG:-python3 -m ziglang}
OUT=../engine
W=work

# gzip の実装によって圧縮結果が変わるため、中身が同じなら既存のファイルを残す
pack() {
  if [ -f "$2" ] && gzip -dc "$2" | cmp -s - "$1"; then return; fi
  gzip -9 -n < "$1" > "$2"
}

mkdir -p "$W"
if [ ! -d "$W/quickjs" ]; then
  git init -q "$W/quickjs"
  git -C "$W/quickjs" fetch -q --depth 1 https://github.com/quickjs-ng/quickjs "$QUICKJS_COMMIT"
  git -C "$W/quickjs" checkout -q FETCH_HEAD
fi
if [ ! -d "$W/core-$PLANTUML_VERSION" ]; then
  (cd "$W" && npm pack --silent "@plantuml/core@$PLANTUML_VERSION" >/dev/null &&
    tar xzf "plantuml-core-$PLANTUML_VERSION.tgz" && mv package "core-$PLANTUML_VERSION")
fi

# テーマ sunlust は GPL 3+ なので同梱しない。1 テーマが 1 行に入っている
THEMES="$W/core-$PLANTUML_VERSION/themes.js"
[ "$(grep -c '^g\.PLANTUML_THEMES\["sunlust"\]=' "$THEMES")" = 1 ] || { echo "theme sunlust not found" >&2; exit 1; }
grep -v '^g\.PLANTUML_THEMES\["sunlust"\]=' "$THEMES" > "$W/themes.js"
if grep -n 'license: *[AL]*GPL' "$W/themes.js" | cut -c1-80 | grep .; then
  echo "a GPL theme is left in themes.js" >&2
  exit 1
fi
node notice.mjs "$W/core-$PLANTUML_VERSION" "$W/quickjs" "$W/themes.js" ../../NOTICE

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
pack "$W/plantuml.bc" "$OUT/plantuml.bc.gz"

cp "$W/core-$PLANTUML_VERSION/emoji.js" "$W/core-$PLANTUML_VERSION/openiconic.js" "$W"

mkdir -p "$OUT/resources"
for f in themes emoji openiconic; do
  pack "$W/$f.js" "$OUT/resources/$f.js.gz"
done

$ZIG cc -target wasm32-wasi -mexec-model=reactor -O2 -D_GNU_SOURCE \
  -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_PROCESS_CLOCKS \
  -lwasi-emulated-signal -lwasi-emulated-process-clocks \
  -Wl,-z,stack-size=16777216 -s \
  -I"$W/quickjs" host.c $SRC -o "$W/engine.wasm"
# 既定のアセンブリ出力は QuickJS のジャンプテーブルで失敗するため -pure を使う
$WASM2GO -pure -i "$W/engine.wasm" -o "$OUT/engine.go" -pkg engine \
  -import github.com/rin2yh/plantuml-go/internal/engine

go run ./vizwasm < "$W/core-$PLANTUML_VERSION/viz-global.js" > "$W/viz.wasm"
mkdir -p ../graphviz/viz
$WASM2GO -pure -i "$W/viz.wasm" -o ../graphviz/viz/viz.go -pkg viz \
  -import github.com/rin2yh/plantuml-go/internal/graphviz/viz
