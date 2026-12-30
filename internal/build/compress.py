"""Compresses the data embedded in the generated Go, to make binaries smaller. Run it in the output folder."""
import gzip
import os

with open("data.bin", "rb") as f:
    data = f.read()
with open("data.bin.gz", "wb") as f:
    # mtime: without a time, every build gives the same result
    f.write(gzip.compress(data, 9, mtime=0))
os.remove("data.bin")

with open("engine.go", encoding="utf-8") as f:
    text = f.read()
for old, new in (
    ('\t_ "embed"\n', ""),
    ("//go:embed data.bin\nvar wasm2goData_data_bin []byte\n", ""),
    ("wasm2goData_data_bin[", "wasm2goData_data_bin()["),
):
    if old not in text:
        raise SystemExit(f"engine.go: not found: {old[:60]}")
    text = text.replace(old, new)
with open("engine.go", "w", encoding="utf-8", newline="\n") as f:
    f.write(text)

with open("data.go", "w", encoding="utf-8", newline="\n") as f:
    f.write(f"""package engine

import (
	"compress/gzip"
	_ "embed"
	"io"
	"strings"
	"sync"
)

//go:embed data.bin.gz
var dataGzip string

// wasm2goData_data_bin returns the data segments. Every render copies them, and
// decompressing takes longer than drawing a small diagram, so the first call
// decompresses them and the result is kept.
var wasm2goData_data_bin = sync.OnceValue(func() []byte {{
	r, err := gzip.NewReader(strings.NewReader(dataGzip))
	if err != nil {{
		panic(err)
	}}
	data := make([]byte, {len(data)})
	if _, err := io.ReadFull(r, data); err != nil {{
		panic(err)
	}}
	return data
}})
""")
