#!/bin/sh
# Translates the MIT-licensed variant of PlantUML (Java) to C, wasm and Go, and writes internal/engine.
# Needs: JDK 17 or later, go, gcc, git, python3, wasm2go, zig (python3 -m ziglang by default; set ZIG=zig to change it)
set -eu
cd "$(dirname "$0")"

# The translation to C was added after 1.2026.10, so this is a commit instead of a release (1.2026.11beta1)
PLANTUML_COMMIT=fea90fc6fb66ab6626a8af5faa28c686c5670646
ZIG=${ZIG:-python3 -m ziglang}
B=$PWD
W=$PWD/work
P=$W/plantuml
OUT=$PWD/../engine

mkdir -p "$W"
git init -q "$P"
if [ "$(git -C "$P" rev-parse -q --verify HEAD)" != "$PLANTUML_COMMIT" ]; then
  git -C "$P" fetch -q --depth 1 https://github.com/plantuml/plantuml "$PLANTUML_COMMIT"
  git -C "$P" checkout -q -f FETCH_HEAD
fi

echo "== MIT sources"
rm -rf "$W/gradle"
mkdir -p "$W/gradle"
cp "$B/build.gradle.kts" "$W/gradle/"
echo 'rootProject.name = "plantuml-svg"' > "$W/gradle/settings.gradle.kts"
cp "$P/gradle.properties" "$W/gradle/"
"$P/gradlew" --no-daemon -q -p "$W/gradle" mitSources
# Like patchCompilationInfo of PlantUML. The time is that of the commit, so that every build gives the same result
# -i.bak: with a suffix, sed of GNU and of BSD (macOS) read the option the same way
sed -i.bak -e "s/\$version\\$/$(sed -n 's/^version *= *//p' "$P/gradle.properties")/" \
  -e "s/\$git.commit.id\\$/$(git -C "$P" rev-parse --short=7 HEAD)/" \
  -e "s/COMPILE_TIMESTAMP = 000L/COMPILE_TIMESTAMP = $(git -C "$P" log -1 --format=%ct)000L/" \
  "$W/gradle/build/mit/net/sourceforge/plantuml/version/CompilationInfo.java"
cp "$B/RenderSvg.java" "$W/gradle/build/mit/net/sourceforge/plantuml/"

echo "== Java -> C"
"$P/gradlew" --no-daemon -q -p "$W/gradle" generateC

echo "== C -> wasm"
cd "$W/gradle/build/generated/teavm/c"
cp -r "$P/src/teavm-c/native" .
sed -i.bak 's/^    int32_t teavm_initNewInstance(/    static inline int32_t teavm_initNewInstance(/' core.h
python3 "$B/patch.py"

# The files to embed. The same as in PlantUML's own C build (copyNativeResources in build.gradle.kts)
R=$P/src/main/resources
mkdir -p native/resources
cp -r "$R/themes" "$R/svg" "$R/sprites" "$R/openiconic" native/resources/
cp -r "$R/net/sourceforge/plantuml/emoji/data" native/resources/emoji
cp -r "$R/org/scilab/forge/jlatexmath" native/resources/jlatexmath
rm -r native/resources/jlatexmath/greek # GPL fonts. The official MIT variant leaves them out too
mkdir -p native/resources/openpdf/org/openpdf/text/pdf/fonts native/resources/openpdf/org/openpdf/text/error_messages
cp "$R/org/openpdf/text/pdf/fonts/"*.afm "$R/org/openpdf/text/pdf/fonts/glyphlist.txt" \
  native/resources/openpdf/org/openpdf/text/pdf/fonts/
cp "$R/org/openpdf/text/error_messages/en.lng" native/resources/openpdf/org/openpdf/text/error_messages/
cp -r "$R/stdlib" native/resources/
gcc -O1 native/embed_tool.c -o embed_tool
(cd native/resources && {
  find themes/*.puml svg/*.min.css svg/*.min.js sprites openiconic/*.svg openiconic/all.txt \
    emoji/emoji.txt emoji/*.svg stdlib/home.spm stdlib/*/*.spm openpdf -type f
  find jlatexmath -name '*.xml' -o -name glyphs.bin
} | LC_ALL=C sort | sed "s#.*#&=$PWD/&#") > resources.list
./embed_tool units/resources.c resources.list

for f in native/brotli/dec/*.c native/brotli/common/*.c native/plutovg/source/*.c; do
  echo "#include \"$f\"" > "units/n_$(echo "$f" | tr / _)"
done
for f in canvas fonts png resources stdin; do echo "#include \"native/plantuml_$f.c\"" > "units/n_$f.c"; done
echo '#include "native/miniz/miniz.c"' > units/n_miniz.c
cp "$B/http_stub.c" units/n_http.c
cp "$B/chdir.c" units/n_chdir.c
mkdir -p objects
# -iquote: the generated string.h and others share their names with standard headers, and -I would hide those
find units -name '*.c' | xargs -P "$(getconf _NPROCESSORS_ONLN)" -I{} sh -c '
  '"$ZIG"' cc -target wasm32-wasi -c -Os -w -fwrapv -ffp-contract=off -fno-strict-aliasing \
    -mllvm -wasm-enable-sjlj -mexception-handling \
    -D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_GETPID \
    -DPLUTOVG_BUILD -DPLUTOVG_BUILD_STATIC -DPLUTOVG_DISABLE_FONT_FACE_CACHE_LOAD \
    -DMINIZ_NO_STDIO -DMINIZ_NO_TIME -DMINIZ_NO_ARCHIVE_APIS -DMINIZ_NO_ZLIB_COMPATIBLE_NAMES \
    -iquote . -iquote native -iquote native/plutovg/source \
    -Inative/plutovg/include -Inative/brotli/include -Inative/miniz \
    "$1" -o "objects/$(basename "$1" .c).o" || exit 255' sh {}
$ZIG cc -target wasm32-wasi -mexception-handling -c "$B/setjmp_tag.s" -o objects/setjmp_tag.o
$ZIG cc -target wasm32-wasi -Os -mexception-handling objects/*.o -lsetjmp \
  -lwasi-emulated-signal -lwasi-emulated-mman -lwasi-emulated-process-clocks -lwasi-emulated-getpid \
  -Wl,-z,stack-size=67108864 -s -o "$W/plantuml.wasm"

echo "== wasm -> Go"
rm -rf "$OUT"
wasm2go -pure -i "$W/plantuml.wasm" -out-dir "$OUT" -pkg engine \
  -import github.com/rin2yh/go-plantuml-wasm2go/internal/engine > "$W/wasm2go.log" 2>&1 || {
  cat "$W/wasm2go.log" >&2
  exit 1
}
(cd "$OUT" && python3 "$B/compress.py")
