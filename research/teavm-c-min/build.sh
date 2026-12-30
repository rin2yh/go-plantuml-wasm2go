#!/bin/sh
# Takes only the SVG output from the MIT-licensed variant of PlantUML, translates it to C, wasm and Go, and makes ./plantuml-svg.
# Needs the same tools as ../teavm-c.
set -eu
cd "$(dirname "$0")"

PLANTUML_COMMIT=fea90fc6fb66ab6626a8af5faa28c686c5670646
ZIG=${ZIG:-python3 -m ziglang}
HERE=$PWD
B=$PWD/build
SHARED=$PWD/../teavm-c/build
W=$PWD/work
C=$W/gradle/build/generated/teavm/c

mkdir -p "$W"
if [ ! -d "$W/plantuml" ]; then
  git init -q "$W/plantuml"
  git -C "$W/plantuml" fetch -q --depth 1 https://github.com/plantuml/plantuml "$PLANTUML_COMMIT"
  git -C "$W/plantuml" checkout -q FETCH_HEAD
fi

echo "== MIT sources"
rm -rf "$W/gradle"
mkdir -p "$W/gradle"
cp "$B/build.gradle.kts" "$W/gradle/"
echo 'rootProject.name = "plantuml-svg"' > "$W/gradle/settings.gradle.kts"
cp "$W/plantuml/gradle.properties" "$W/gradle/"
"$W/plantuml/gradlew" --no-daemon -q -p "$W/gradle" mitSources
python3 "$B/cut.py" "$W/gradle/build/mit"
cp "$B/RenderSvg.java" "$W/gradle/build/mit/net/sourceforge/plantuml/"

echo "== Java -> C"
"$W/plantuml/gradlew" --no-daemon -q -p "$W/gradle" generateC

echo "== C -> wasm"
cd "$C"
cp -r "$W/plantuml/src/teavm-c/native" .
sed -i 's/^    int32_t teavm_initNewInstance(/    static inline int32_t teavm_initNewInstance(/' core.h
python3 "$SHARED/patch.py"
mkdir -p native/resources
R=$W/plantuml/src/main/resources
cp -r "$R/themes" "$R/svg" "$R/sprites" "$R/openiconic" native/resources/
cp -r "$R/net/sourceforge/plantuml/emoji/data" native/resources/emoji
gcc -O1 native/embed_tool.c -o embed_tool
(cd native/resources && find themes/*.puml svg/*.min.css svg/*.min.js sprites openiconic/*.svg openiconic/all.txt \
  emoji/emoji.txt emoji/*.svg -type f ! -name '*.md' | LC_ALL=C sort | sed "s#.*#&=$PWD/&#") > resources.list
./embed_tool units/resources.c resources.list
for f in native/brotli/dec/*.c native/brotli/common/*.c native/plutovg/source/*.c; do
  echo "#include \"$f\"" > "units/n_$(echo "$f" | tr / _)"
done
for f in canvas fonts png resources stdin; do echo "#include \"native/plantuml_$f.c\"" > "units/n_$f.c"; done
echo '#include "native/miniz/miniz.c"' > units/n_miniz.c
cp "$SHARED/http_stub.c" units/n_http.c
mkdir -p objects
find units -name '*.c' | xargs -P "$(getconf _NPROCESSORS_ONLN)" -I{} sh -c '
  '"$ZIG"' cc -target wasm32-wasi -c -Os -w -fwrapv -ffp-contract=off -fno-strict-aliasing \
    -mllvm -wasm-enable-sjlj -mexception-handling \
    -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID \
    -DPLUTOVG_BUILD -DPLUTOVG_BUILD_STATIC -DPLUTOVG_DISABLE_FONT_FACE_CACHE_LOAD \
    -DMINIZ_NO_STDIO -DMINIZ_NO_TIME -DMINIZ_NO_ARCHIVE_APIS -DMINIZ_NO_ZLIB_COMPATIBLE_NAMES \
    -iquote . -iquote native -iquote native/plutovg/source \
    -Inative/plutovg/include -Inative/brotli/include -Inative/miniz \
    "$1" -o "objects/$(basename "$1" .c).o" || exit 255' sh {}
$ZIG cc -target wasm32-wasi -mexception-handling -c "$SHARED/setjmp_tag.s" -o objects/setjmp_tag.o
$ZIG cc -target wasm32-wasi -Os -mexception-handling objects/*.o -lsetjmp \
  -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid \
  -Wl,-z,stack-size=67108864 -s -o "$W/plantuml.wasm"

echo "== wasm -> Go"
cd "$HERE"
rm -rf engine
wasm2go -pure -i "$W/plantuml.wasm" -out-dir engine -pkg engine \
  -import github.com/rin2yh/go-plantuml-wasm2go/research/teavm-c-min/engine > "$W/wasm2go.log" 2>&1
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o plantuml-svg .
ls -l plantuml-svg
