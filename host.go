package puml

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"strings"

	"github.com/rin2yh/plantuml-go/internal/engine"
	"github.com/rin2yh/plantuml-go/internal/graphviz"
	"github.com/rin2yh/plantuml-go/internal/stdlib"
)

// host gives the engine access to Graphviz, which starts on first use:
// diagrams such as sequence diagrams do not need it.
type host struct {
	graphviz *graphviz.Graphviz
	stdlib   fs.FS // set by WithStdlib, may be nil
	err      error // why stdlib could not be read during this render
}

// Graphviz is called by the engine with a graph in the DOT language. It
// returns memory of the engine that holds a status byte, 0 for success, and
// the NUL-terminated SVG or error message. The engine frees it.
func (h *host) Graphviz(mod *engine.Module, dot, size int32) int32 {
	src := mod.Memory()[uint32(dot):][:uint32(size)]
	svg, err := h.layout(src)
	res := append([]byte{0}, svg...)
	if err != nil {
		res = append([]byte{1}, err.Error()...)
	}
	ptr, err := write(mod, res)
	if err != nil {
		return 0
	}
	return ptr
}

// Resource is called by the engine to load a script of plantuml.js. It returns
// memory of the engine that holds the NUL-terminated script, or 0 if there is
// no such script. The engine frees it.
func (h *host) Resource(mod *engine.Module, name, size int32) int32 {
	src, err := h.script(string(mod.Memory()[uint32(name):][:uint32(size)]))
	if err != nil {
		return 0
	}
	ptr, err := write(mod, src)
	if err != nil {
		return 0
	}
	return ptr
}

// script returns a script of plantuml.js by its file name. A name that ends in
// .min.js asks for a standard library.
func (h *host) script(file string) ([]byte, error) {
	lib, ok := strings.CutSuffix(file, ".min.js")
	if !ok {
		z, err := engine.Resources.ReadFile("resources/" + file + ".gz")
		if err != nil {
			return nil, err
		}
		return gunzip(z)
	}
	if h.stdlib != nil {
		src, err := stdlib.Script(h.stdlib, lib)
		if !errors.Is(err, stdlib.ErrUnknown) {
			h.err = err
			return src, err
		}
	}
	return stdlib.Script(stdlib.Bundled, lib)
}

// Png is called by the engine with the RGBA pixels of a sprite. It returns
// memory of the engine that holds a NUL-terminated data URL, or 0 on failure.
// The engine frees it.
func (h *host) Png(mod *engine.Module, rgba, width, height int32) int32 {
	img := image.NewNRGBA(image.Rect(0, 0, int(width), int(height)))
	copy(img.Pix, mod.Memory()[uint32(rgba):])
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return 0
	}
	ptr, err := write(mod, []byte("data:image/png;base64,"+base64.StdEncoding.EncodeToString(buf.Bytes())))
	if err != nil {
		return 0
	}
	return ptr
}

func (h *host) layout(dot []byte) (svg []byte, err error) {
	err = guard(func() (err error) {
		if h.graphviz == nil {
			h.graphviz = graphviz.New()
		}
		svg, err = h.graphviz.SVG(dot)
		return err
	})
	if crash := (*crashError)(nil); errors.As(err, &crash) {
		h.close()
	}
	return svg, err
}

func (h *host) close() {
	if h.graphviz != nil {
		h.graphviz.Close()
		h.graphviz = nil
	}
}
