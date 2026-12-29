#!/bin/sh
# PlantUML（Java）の MIT 版を C、wasm、Go の順に変換し、internal/engine を作る。
# 必要: JDK 17 以上, go, gcc, git, python3, wasm2go, zig（既定は python3 -m ziglang。ZIG=zig で変更可）
set -eu
cd "$(dirname "$0")"

# C への変換は 1.2026.10 より後に加わったため、リリースではなくコミットを指定する（1.2026.11beta1）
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

echo "== MIT 版のソース"
rm -rf "$W/gradle"
mkdir -p "$W/gradle"
cp "$B/build.gradle.kts" "$W/gradle/"
echo 'rootProject.name = "plantuml-svg"' > "$W/gradle/settings.gradle.kts"
cp "$P/gradle.properties" "$W/gradle/"
"$P/gradlew" --no-daemon -q -p "$W/gradle" mitSources
# 本体の patchCompilationInfo と同じ。時刻は、作り直しても変わらないようにコミットのものにする
# -i.bak: 拡張子を付けると、GNU と BSD（macOS）の sed で同じ意味になる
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

# 埋め込むファイル。GPL のテーマは除き、標準ライブラリは MIT の C4 だけにする
R=$P/src/main/resources
mkdir -p native/resources/stdlib
cp -r "$R/themes" "$R/svg" "$R/sprites" "$R/openiconic" native/resources/
cp -r "$R/net/sourceforge/plantuml/emoji/data" native/resources/emoji
cp -r "$R/org/scilab/forge/jlatexmath" native/resources/jlatexmath
rm -r native/resources/jlatexmath/greek # GPL のフォント。公式の MIT 版も外している
mkdir -p native/resources/openpdf/org/openpdf/text/pdf/fonts native/resources/openpdf/org/openpdf/text/error_messages
cp "$R/org/openpdf/text/pdf/fonts/"*.afm "$R/org/openpdf/text/pdf/fonts/glyphlist.txt" \
  native/resources/openpdf/org/openpdf/text/pdf/fonts/
cp "$R/org/openpdf/text/error_messages/en.lng" native/resources/openpdf/org/openpdf/text/error_messages/
cp -r "$R/stdlib/c4" "$R/stdlib/home.spm" native/resources/stdlib/
rm native/resources/themes/puml-theme-sunlust.puml
if grep -il '^license: *[AL]*GPL' native/resources/themes/*.puml; then
  echo "a GPL theme is left" >&2
  exit 1
fi
gcc -O1 native/embed_tool.c -o embed_tool
(cd native/resources && {
  find themes/*.puml svg/*.min.css svg/*.min.js sprites openiconic/*.svg openiconic/all.txt \
    emoji/emoji.txt emoji/*.svg stdlib openpdf -type f ! -name '*.md' ! -name '*.sha1'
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
# -iquote: 生成物の string.h などが標準ヘッダーと同名なので、-I では隠してしまう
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
  -import github.com/rin2yh/plantuml-go/internal/engine > "$W/wasm2go.log" 2>&1
