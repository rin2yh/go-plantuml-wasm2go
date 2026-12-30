package engine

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
var wasm2goData_data_bin = sync.OnceValue(func() []byte {
	r, err := gzip.NewReader(strings.NewReader(dataGzip))
	if err != nil {
		panic(err)
	}
	data := make([]byte, 22325248)
	if _, err := io.ReadFull(r, data); err != nil {
		panic(err)
	}
	return data
})
