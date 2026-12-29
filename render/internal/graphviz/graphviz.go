// Package graphviz lays out graphs with the Graphviz build that ships with
// @plantuml/core, translated to Go.
package graphviz

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"github.com/rin2yh/plantuml-go/render/internal/graphviz/viz"
)

// Graphviz is one instance of the engine. It is not safe for concurrent use.
// After a method panicked, the instance must not be used again.
type Graphviz struct {
	mod  *viz.Module
	host *host
}

// New starts an engine.
func New() *Graphviz {
	h := &host{}
	g := &Graphviz{mod: viz.New(h), host: h}
	g.mod.CallCtors()
	return g
}

// Close releases the engine's memory.
func (g *Graphviz) Close() { g.mod.ReleaseMemory() }

// SVG lays out a graph in the DOT language with the dot engine.
func (g *Graphviz) SVG(dot []byte) (svg []byte, err error) {
	g.host.messages = nil
	m := g.mod
	src := g.cstring(dot)
	defer m.Free(src)
	graph := m.VizReadOneGraph(src)
	if graph == 0 {
		return nil, g.failure()
	}
	defer m.VizFreeGraph(graph)
	m.VizSetYInvert(0)
	m.VizSetReduce(0)
	ctx := m.VizCreateContext()
	defer m.VizFreeContext(ctx)
	m.VizResetErrors()

	engine := g.cstring([]byte("dot"))
	defer m.Free(engine)
	if m.VizLayout(ctx, graph, engine) != 0 {
		return nil, g.failure()
	}
	defer m.VizFreeLayout(ctx, graph)

	format := g.cstring([]byte("svg"))
	defer m.Free(format)
	out := m.VizRender(ctx, graph, format)
	if out == 0 {
		return nil, g.failure()
	}
	defer m.Free(out)
	return bytes.Clone(cbytes(m, out)), nil
}

func (g *Graphviz) failure() error {
	if msg := strings.TrimSpace(strings.Join(g.host.messages, "")); msg != "" {
		return errors.New(msg)
	}
	return errors.New("graphviz: render failed")
}

func (g *Graphviz) cstring(b []byte) int32 {
	p := g.mod.Malloc(int32(len(b) + 1))
	if p == 0 {
		panic("graphviz: out of memory")
	}
	mem := g.mod.Memory()[uint32(p):]
	mem[copy(mem, b)] = 0
	return p
}

// cbytes returns the NUL-terminated string at p, without copying it.
func cbytes(m *viz.Module, p int32) []byte {
	b := m.Memory()[uint32(p):]
	return b[:bytes.IndexByte(b, 0)]
}

func put32(m *viz.Module, p int32, v uint32) {
	binary.LittleEndian.PutUint32(m.Memory()[uint32(p):], v)
}

// Error numbers of the Emscripten C library, negated as its system calls
// return them.
const (
	enoent = -44
	enosys = -52
	enotty = -59
	ebadf  = 8 // the WASI calls return positive numbers
)

// host implements the functions the Emscripten build imports. The names are
// the minified ones of viz-global.js in @plantuml/core 1.2026.10; its import
// table is the place to look when a new version changes them. The engine gets
// no files, no environment and no clock.
type host struct{ messages []string }

const pageSize = 64 << 10

// A is __assert_fail.
func (h *host) A(m *viz.Module, cond, file, line, fn int32) {
	panic(fmt.Sprintf("assertion failed: %s", cbytes(m, cond)))
}

// B is __cxa_throw.
func (h *host) B(*viz.Module, int32, int32, int32) { panic("uncaught C++ exception") }

// C is emscripten_date_now.
func (h *host) C(*viz.Module) float64 { return 0 }

// D is fd_write. Standard error is kept for error messages.
func (h *host) D(m *viz.Module, fd, iovs, n, written int32) int32 {
	if fd != 1 && fd != 2 {
		return ebadf
	}
	mem, total := m.Memory(), uint32(0)
	for i := range uint32(n) {
		iov := mem[uint32(iovs)+8*i:]
		p, size := binary.LittleEndian.Uint32(iov), binary.LittleEndian.Uint32(iov[4:])
		if fd == 2 {
			h.messages = append(h.messages, string(mem[p:p+size]))
		}
		total += size
	}
	put32(m, written, total)
	return 0
}

// E is fd_read.
func (h *host) E(*viz.Module, int32, int32, int32, int32) int32 { return ebadf }

// F is fd_close.
func (h *host) F(*viz.Module, int32) int32 { return ebadf }

// G is fcntl.
func (h *host) G(*viz.Module, int32, int32, int32) int32 { return enosys }

// H is exit.
func (h *host) H(_ *viz.Module, code int32) { panic(fmt.Sprintf("exit(%d)", code)) }

// I is abort.
func (h *host) I(*viz.Module) { panic("abort") }

// J is ioctl.
func (h *host) J(*viz.Module, int32, int32, int32) int32 { return enotty }

// K is emscripten_resize_heap.
func (h *host) K(m *viz.Module, size int32) int32 {
	have, want := len(m.Memory()), int(uint32(size))
	// Grow by at least a fifth so that repeated requests stay rare.
	for _, target := range []int{max(want, have+have/5), want} {
		pages := (target - have + pageSize - 1) / pageSize
		if m.GrowMemory(int32(pages)) >= 0 {
			return 1
		}
	}
	return 0
}

// L is openat.
func (h *host) L(*viz.Module, int32, int32, int32, int32) int32 { return enoent }

// M is mmap.
func (h *host) M(*viz.Module, int32, int32, int32, int32, int64, int32, int32) int32 { return enosys }

// N is munmap.
func (h *host) N(*viz.Module, int32, int32, int32, int32, int32, int64) int32 { return enosys }

// O receives a Graphviz message.
func (h *host) O(m *viz.Module, p int32) int32 {
	h.messages = append(h.messages, string(cbytes(m, p)))
	return 0
}

// P is localtime_r.
func (h *host) P(m *viz.Module, _ int64, tm int32) { clear(m.Memory()[uint32(tm):][:44]) }

// Q is tzset.
func (h *host) Q(m *viz.Module, timezone, daylight, std, dst int32) {
	put32(m, timezone, 0)
	put32(m, daylight, 0)
	copy(m.Memory()[uint32(std):], "UTC\x00")
	copy(m.Memory()[uint32(dst):], "UTC\x00")
}

// R is fd_seek.
func (h *host) R(*viz.Module, int32, int64, int32, int32) int32 { return ebadf }

// S is environ_get.
func (h *host) S(*viz.Module, int32, int32) int32 { return 0 }

// T is environ_sizes_get.
func (h *host) T(m *viz.Module, count, size int32) int32 {
	put32(m, count, 0)
	put32(m, size, 0)
	return 0
}

// U is newfstatat.
func (h *host) U(*viz.Module, int32, int32, int32, int32) int32 { return enoent }

// V is stat64.
func (h *host) V(*viz.Module, int32, int32) int32 { return enoent }

// W is fstat64.
func (h *host) W(*viz.Module, int32, int32) int32 { return enoent }

// X is faccessat.
func (h *host) X(*viz.Module, int32, int32, int32, int32) int32 { return enoent }
