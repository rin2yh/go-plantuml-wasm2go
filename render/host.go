package render

import (
	"errors"

	"github.com/rin2yh/plantuml-go/render/internal/engine"
	"github.com/rin2yh/plantuml-go/render/internal/graphviz"
)

// host gives the engine access to Graphviz, which starts on first use:
// diagrams such as sequence diagrams do not need it.
type host struct{ graphviz *graphviz.Graphviz }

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
