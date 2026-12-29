#!/bin/sh
# PlantUML（Java）を C、wasm、Go の順に変換し、コマンド ./plantuml を作る。
# 必要: JDK 17 以上, go, gcc, git, python3, wasm2go, zig（既定は python3 -m ziglang。ZIG=zig で変更可）
set -eu
cd "$(dirname "$0")"

PLANTUML_COMMIT=fea90fc6fb66ab6626a8af5faa28c686c5670646
ZIG=${ZIG:-python3 -m ziglang}
HERE=$PWD
B=$PWD/build
W=$PWD/work
C=$W/gradle/build/generated/teavm/c

mkdir -p "$W"
if [ ! -d "$W/plantuml" ]; then
  git init -q "$W/plantuml"
  git -C "$W/plantuml" fetch -q --depth 1 https://github.com/plantuml/plantuml "$PLANTUML_COMMIT"
  git -C "$W/plantuml" checkout -q FETCH_HEAD
fi

echo "== Java -> C"
rm -rf "$W/gradle"
mkdir -p "$W/gradle"
cp "$B/build.gradle.kts" "$W/gradle/"
sed -n '/^\/\/ TeaVM only writes the C sources/,/^tasks.compileJava {/p' "$W/plantuml/build.gradle.kts" |
  sed '$d' >> "$W/gradle/build.gradle.kts"
echo 'rootProject.name = "plantuml"' > "$W/gradle/settings.gradle.kts"
cp "$W/plantuml/gradle.properties" "$W/gradle/"
ln -sfn "$W/plantuml/src" "$W/gradle/src"
"$W/plantuml/gradlew" --no-daemon -q -p "$W/gradle" generateC copyNativeSources

echo "== C -> wasm"
cd "$C"
python3 "$B/patch.py"
gcc -O1 native/embed_tool.c -o embed_tool
(cd native/resources && find themes svg sprites openiconic openpdf jlatexmath emoji stdlib -type f |
  LC_ALL=C sort | sed "s#.*#&=$PWD/&#") > resources.list
./embed_tool units/resources.c resources.list
for f in native/brotli/dec/*.c native/brotli/common/*.c native/plutovg/source/*.c; do
  echo "#include \"$f\"" > "units/n_$(echo "$f" | tr / _)"
done
for f in canvas fonts png resources stdin; do echo "#include \"native/plantuml_$f.c\"" > "units/n_$f.c"; done
echo '#include "native/miniz/miniz.c"' > units/n_miniz.c
cp "$B/http_stub.c" units/n_http.c
mkdir -p objects
# -iquote: 生成物の string.h などが標準ヘッダーと同名なので、-I では隠してしまう
find units -name '*.c' | xargs -P "$(getconf _NPROCESSORS_ONLN)" -I{} sh -c '
  '"$ZIG"' cc -target wasm32-wasi -c -O2 -w -fwrapv -ffp-contract=off -fno-strict-aliasing \
    -mllvm -wasm-enable-sjlj -mexception-handling \
    -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID \
    -DPLUTOVG_BUILD -DPLUTOVG_BUILD_STATIC -DPLUTOVG_DISABLE_FONT_FACE_CACHE_LOAD \
    -DMINIZ_NO_STDIO -DMINIZ_NO_TIME -DMINIZ_NO_ARCHIVE_APIS -DMINIZ_NO_ZLIB_COMPATIBLE_NAMES \
    -iquote . -iquote native -iquote native/plutovg/source \
    -Inative/plutovg/include -Inative/brotli/include -Inative/miniz \
    "$1" -o "objects/$(basename "$1" .c).o" || exit 255' sh {}
$ZIG cc -target wasm32-wasi -mexception-handling -c "$B/setjmp_tag.s" -o objects/setjmp_tag.o
$ZIG cc -target wasm32-wasi -O2 -mexception-handling objects/*.o -lsetjmp \
  -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid \
  -Wl,-z,stack-size=67108864 -s -o "$W/plantuml.wasm"

echo "== wasm -> Go"
cd "$HERE"
rm -rf engine
wasm2go -pure -i "$W/plantuml.wasm" -out-dir engine -pkg engine \
  -import github.com/rin2yh/go-plantuml-wasm2go/research/teavm-c/engine > "$W/wasm2go.log" 2>&1
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o plantuml .
ls -l plantuml
