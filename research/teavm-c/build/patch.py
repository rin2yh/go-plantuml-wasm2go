"""Adapts the generated C to WASI and joins it into chunks of 100 files. Run it in the output folder."""
import os
import re


def edit(path, *pairs):
    with open(path) as f:
        text = f.read()
    for old, new in pairs:
        if old not in text:
            raise SystemExit(f"{path}: not found: {old[:60]}")
        text = text.replace(old, new)
    with open(path, "w") as f:
        f.write(text)


# A bug in TeaVM 0.17.1 (fixed in its development version): clone of an array uses the size
# of a pointer as the size of an element. On 64 bits that is 8 bytes, like a double, so it goes unnoticed.
edit("classes/java/lang/Object.c", (
    "(meth_otr_RuntimeClass_isPrimitive(teavm_local_2) ?",
    "(meth_otr_RuntimeClass_isPrimitive(TEAVM_FIELD(teavm_local_2, TeaVM_Class, itemType)) ?"))
# WASI has no signals, timers or page protection
with open("fiber.c") as f:
    fiber = f.read()
fiber = fiber.replace("defined(__EMSCRIPTEN__)", "(defined(__EMSCRIPTEN__) || defined(__wasi__))")
fiber = fiber.replace("#ifdef __EMSCRIPTEN__", "#if defined(__EMSCRIPTEN__) || defined(__wasi__)")
with open("fiber.c", "w") as f:
    f.write(fiber)
edit("memory.c", ("#if defined(__EMSCRIPTEN__)\n", """#if defined(__wasi__)
    static void* teavm_virtualAlloc(int64_t size) { return aligned_alloc(1 << 16, (size + 65535) & ~65535LL); }
    static void teavm_virtualCommit(void* address, int64_t size) {}
    static void teavm_virtualUncommit(void* address, int64_t size) {}
    static int64_t teavm_pageSize() { return 1 << 16; }
#elif defined(__EMSCRIPTEN__)
"""))

EXTRA = {
    "fiber.c": "#include <stdlib.h>\n",
    "file.c": """#include <pwd.h>
#include <unistd.h>
static int getuid(void) { return 0; }
static struct passwd wasi_user = {.pw_dir = "/"};
#define getpwuid(uid) (&wasi_user)
""",
}
os.makedirs("units", exist_ok=True)
with open("all.txt") as f:
    files = [line.strip() for line in f if line.strip()]
classes = [f for f in files if "/" in f]
units = {f"g{i // 100:03}": classes[i:i + 100] for i in range(0, len(classes), 100)}
units |= {"t_" + f[:-2]: [f] for f in files if "/" not in f}
for name, members in units.items():
    with open(f"units/{name}.c", "w") as out:
        out.write("#define _GNU_SOURCE\n" + EXTRA.get(members[0], ""))
        out.writelines(f'#include "{m}"\n' for m in members)

# Embed the fonts (in the same form as PlantUML's embed_font.cmake)
for style in ("Regular", "Bold", "Italic", "BoldItalic"):
    symbol = "plantuml_font_liberation_sans_" + re.sub("(?<!^)([A-Z])", r"_\1", style).lower()
    with open(f"native/fonts/LiberationSans-{style}.ttf", "rb") as f:
        data = f.read()
    with open(f"units/font_{style}.c", "w") as out:
        out.write(f"const unsigned char {symbol}[{len(data)}] = {{{','.join(map(str, data))}}};\n"
                  f"const unsigned int {symbol}_size = {len(data)};\n")
