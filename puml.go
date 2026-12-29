// Package puml renders PlantUML source to SVG by running the official
// plantuml.js in a QuickJS engine that has been translated to Go.
// It uses neither cgo nor a WebAssembly runtime.
package puml

//go:generate ./internal/build/build.sh

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sync"

	"github.com/rin2yh/plantuml-go/internal/engine"
)

// maxMemory is the address space reserved for one engine. Pages are only
// committed when the engine touches them.
const maxMemory = 1 << 30

// ErrClosed is returned by Render after Close.
var ErrClosed = errors.New("puml: renderer is closed")

// Renderer holds one PlantUML engine. It is safe for concurrent use, but
// renders one diagram at a time.
type Renderer struct {
	mu     sync.Mutex
	host   host
	mod    *engine.Module // nil until the next render after a crash
	closed bool
}

// Option configures a Renderer.
type Option func(*Renderer)

// WithStdlib adds PlantUML standard libraries, which diagrams use as in
// !include <office/Servers/web_server>. The root of fsys holds one directory
// per library with its .puml files, like the directory stdlib in
// https://github.com/plantuml/plantuml-stdlib. A library in fsys takes
// precedence over a bundled one; C4 is bundled. Render returns an error if a
// library that the diagram uses cannot be read.
func WithStdlib(fsys fs.FS) Option {
	return func(r *Renderer) { r.host.stdlib = fsys }
}

// New starts an engine. The first render of an engine is slower than the
// following ones, because PlantUML initializes itself lazily.
func New(opts ...Option) (*Renderer, error) {
	r := &Renderer{}
	for _, opt := range opts {
		opt(r)
	}
	mod, err := start(&r.host)
	if err != nil {
		return nil, err
	}
	r.mod = mod
	return r, nil
}

// Render returns the SVG of the first diagram in source. Syntax errors in the
// diagram are drawn into the SVG by PlantUML and are not reported as an error.
func (r *Renderer) Render(source string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrClosed
	}
	if r.mod == nil {
		mod, err := start(&r.host)
		if err != nil {
			return nil, err
		}
		r.mod = mod
	}

	var svg []byte
	r.host.err = nil
	err := guard(func() error {
		src, err := write(r.mod, []byte(source))
		if err != nil {
			return err
		}
		status := r.mod.PuRender(src, int32(len(source)))
		r.mod.PuFree(src)
		svg = output(r.mod)
		switch status {
		case 0:
			return nil
		case 1:
			return fmt.Errorf("puml: %s", svg)
		default:
			return &crashError{string(svg)}
		}
	})
	if crash := (*crashError)(nil); errors.As(err, &crash) {
		// The engine stopped halfway, so its memory cannot be trusted.
		r.release()
	}
	if err == nil && r.host.err != nil {
		// The engine only draws that it cannot include the file.
		err = fmt.Errorf("puml: standard library: %w", r.host.err)
	}
	if err != nil {
		return nil, err
	}
	return svg, nil
}

// Close releases the engine's memory.
func (r *Renderer) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	r.release()
	return nil
}

func (r *Renderer) release() {
	if r.mod != nil {
		r.mod.ReleaseMemory()
		r.mod = nil
	}
	r.host.close()
}

var bytecode = sync.OnceValues(func() ([]byte, error) {
	return gunzip(engine.Bytecode)
})

func gunzip(b []byte) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("puml: read embedded file: %w", err)
	}
	out, err := io.ReadAll(z)
	if err != nil {
		return nil, fmt.Errorf("puml: read embedded file: %w", err)
	}
	return out, nil
}

func start(h *host) (*engine.Module, error) {
	code, err := bytecode()
	if err != nil {
		return nil, err
	}
	var mod *engine.Module
	err = guard(func() error {
		mod = engine.NewWithWASIReserve(engine.NewWASI(engine.WASIConfig{}), h, maxMemory)
		mod.Initialize()
		ptr, err := write(mod, code)
		if err != nil {
			return err
		}
		status := mod.PuInit(ptr, int32(len(code)))
		mod.PuFree(ptr)
		if status != 0 {
			return fmt.Errorf("puml: start engine: %s", output(mod))
		}
		return nil
	})
	if err != nil {
		if mod != nil {
			mod.ReleaseMemory()
		}
		return nil, err
	}
	return mod, nil
}

// write copies b into the engine's memory. The caller frees the result.
func write(mod *engine.Module, b []byte) (int32, error) {
	ptr := mod.PuAlloc(int32(len(b) + 1))
	if ptr == 0 {
		return 0, errors.New("puml: engine is out of memory")
	}
	n := copy(mod.Memory()[uint32(ptr):], b)
	mod.Memory()[int(uint32(ptr))+n] = 0
	return ptr, nil
}

// output copies the engine's last result out of its memory.
func output(mod *engine.Module) []byte {
	ptr, n := uint32(mod.PuOut()), uint32(mod.PuOutLen())
	return bytes.Clone(mod.Memory()[ptr : ptr+n])
}

type crashError struct{ cause any }

func (e *crashError) Error() string { return fmt.Sprintf("puml: engine crashed: %v", e.cause) }

// guard turns a trap of the engine, which panics, into a *crashError.
func guard(f func() error) (err error) {
	defer func() {
		if cause := recover(); cause != nil {
			err = &crashError{cause}
		}
	}()
	return f()
}
