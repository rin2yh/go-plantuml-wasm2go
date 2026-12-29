#!/bin/sh
# 公式 plantuml.js を QuickJS のバイトコードにし、QuickJS 本体を wasm2go で Go に変換する。
# 必要: go, gcc, git, npm, wasm2go, zig（既定は python3 -m ziglang。ZIG=zig で変更可）
set -eu
cd "$(dirname "$0")"

PLANTUML_VERSION=1.2026.10
QUICKJS_COMMIT=f7a7f0748a4a9fa05e6efc3a2c9e5c6eaefaba7a
ZIG=${ZIG:-python3 -m ziglang}

mkdir -p build q
if [ ! -d build/quickjs ]; then
  git init -q build/quickjs
  git -C build/quickjs fetch -q --depth 1 https://github.com/quickjs-ng/quickjs "$QUICKJS_COMMIT"
  git -C build/quickjs checkout -q FETCH_HEAD
fi
if [ ! -d "build/core-$PLANTUML_VERSION" ]; then
  (cd build && npm pack --silent "@plantuml/core@$PLANTUML_VERSION" >/dev/null &&
    tar xzf "plantuml-core-$PLANTUML_VERSION.tgz" && mv package "core-$PLANTUML_VERSION")
fi
ENGINE="build/core-$PLANTUML_VERSION/plantuml.js"

# 末尾の export 文から renderToString の短縮名を取り出す
FN=$(tail -c 300 "$ENGINE" | sed -n 's/.*[{,]\([A-Za-z0-9_$]*\) as renderToString.*/\1/p')
[ -n "$FN" ] || { echo "renderToString export not found" >&2; exit 1; }
{
  cat shim.js
  echo '(()=>{'
  sed 's/^export{[^}]*};*[[:space:]]*$//' "$ENGINE"
  echo "globalThis.R=$FN;})();"
  cat driver.js
} > build/all.js

SRC="build/quickjs/quickjs.c build/quickjs/libregexp.c build/quickjs/libunicode.c build/quickjs/dtoa.c"
gcc -O2 -D_GNU_SOURCE -Ibuild/quickjs host.c $SRC -lm -lpthread -o build/compile
./build/compile c < build/all.js > build/all.bc
gzip -9 -n -c build/all.bc > all.js.gz

$ZIG cc -target wasm32-wasi -O2 -D_GNU_SOURCE -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_PROCESS_CLOCKS \
  -lwasi-emulated-signal -lwasi-emulated-process-clocks -Wl,-z,stack-size=16777216 -s \
  -Ibuild/quickjs host.c $SRC -o build/q.wasm
# 既定のアセンブリ出力は QuickJS のジャンプテーブルで失敗するため -pure を使う
wasm2go -pure -i build/q.wasm -o q/m.go -pkg q -import github.com/rin2yh/go-plantuml-wasm2go/research/quickjs/q
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o app .
