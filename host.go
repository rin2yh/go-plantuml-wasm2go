package puml

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"path"

	"github.com/rin2yh/plantuml-go/internal/engine"
	"github.com/rin2yh/plantuml-go/internal/graphviz"
)

// host is what the engine can reach outside its own memory.
type host struct {
	// graphviz starts on first use: diagrams such as sequence diagrams do not
	// need it.
	graphviz *graphviz.Graphviz

	// fsys holds the files that the current diagram may include, and dir is
	// the directory of the diagram in it. fsys is nil if there are none.
	fsys fs.FS
	dir  string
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
	file := string(mod.Memory()[uint32(name):][:uint32(size)])
	z, err := engine.Resources.ReadFile("resources/" + file + ".gz")
	if err != nil {
		return 0
	}
	src, err := gunzip(z)
	if err != nil {
		return 0
	}
	ptr, err := write(mod, src)
	if err != nil {
		return 0
	}
	return ptr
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

// File is called by the engine to read a file that a diagram includes. name is
// written in the file from, or in the diagram itself if from is empty. File
// returns memory of the engine that holds a status byte, 0 for success, and
// the NUL-terminated name of the file in fsys and its NUL-terminated text, or
// an error message. It returns 0 if there are no files to include. The engine
// frees it.
func (h *host) File(mod *engine.Module, name, nameSize, from, fromSize int32) int32 {
	if h.fsys == nil {
		return 0
	}
	id, text, err := h.include(
		string(mod.Memory()[uint32(name):][:uint32(nameSize)]),
		string(mod.Memory()[uint32(from):][:uint32(fromSize)]))
	res := append([]byte{0}, id...)
	res = append(append(res, 0), text...)
	if err != nil {
		res = append([]byte{1}, err.Error()...)
	}
	ptr, err := write(mod, res)
	if err != nil {
		return 0
	}
	return ptr
}

// include reads the file name, which is relative to the file from.
func (h *host) include(name, from string) (id string, text []byte, err error) {
	dir := h.dir
	if from != "" {
		dir = path.Dir(from)
	}
	id = path.Join(dir, name)
	// ValidPath rejects a path that leaves fsys through "..".
	if path.IsAbs(name) || !fs.ValidPath(id) {
		return "", nil, &fs.PathError{Op: "include", Path: name, Err: fs.ErrInvalid}
	}
	text, err = fs.ReadFile(h.fsys, id)
	if err != nil {
		return "", nil, err
	}
	if bytes.IndexByte(text, 0) >= 0 {
		return "", nil, &fs.PathError{Op: "include", Path: name, Err: errors.New("not a text file")}
	}
	return id, bytes.TrimPrefix(text, []byte("\ufeff")), nil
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
