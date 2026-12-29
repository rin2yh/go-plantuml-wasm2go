// Package puml renders PlantUML source to SVG by running PlantUML itself,
// translated from Java to Go. It uses neither cgo nor a WebAssembly runtime.
package puml

//go:generate ./internal/build/build.sh

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/rin2yh/go-plantuml-wasm2go/internal/plantuml"
)

// ErrClosed is returned by Render after Close.
var ErrClosed = errors.New("puml: renderer is closed")

// Renderer renders diagrams. It is safe for concurrent use: every render runs
// an engine of its own.
type Renderer struct {
	files     plantuml.Files
	withFiles bool
	closed    atomic.Bool
}

// An Option changes what New returns.
type Option func(*Renderer)

// WithFiles lets diagrams read the files below the folder root, for example
// with !include. dir is the slash-separated folder in root that the relative
// paths of a diagram start from, "." for root itself. Neither ".." nor a
// symbolic link leads out of root, and "/" in a diagram is root.
//
// Without this option, diagrams read no files.
func WithFiles(root, dir string) Option {
	return func(r *Renderer) { r.files, r.withFiles = plantuml.Files{Root: root, Dir: dir}, true }
}

// New returns a Renderer.
func New(opts ...Option) (*Renderer, error) {
	r := &Renderer{}
	for _, opt := range opts {
		opt(r)
	}
	if r.withFiles {
		if err := check(r.files); err != nil {
			return nil, fmt.Errorf("puml: %w", err)
		}
		// The program may change its working directory before it renders.
		root, err := filepath.Abs(r.files.Root)
		if err != nil {
			return nil, fmt.Errorf("puml: %w", err)
		}
		r.files.Root = root
	}
	return r, nil
}

func check(files plantuml.Files) error {
	root, err := os.OpenRoot(files.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := fs.Stat(root.FS(), files.Dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", files.Dir)
	}
	return nil
}

// Render returns the SVG of the first diagram in source. Syntax errors in the
// diagram are drawn into the SVG by PlantUML and are not reported as an error.
// The diagram has no access to the network.
func (r *Renderer) Render(source string) ([]byte, error) {
	if r.closed.Load() {
		return nil, ErrClosed
	}
	svg, err := plantuml.Run(source, r.files)
	if err != nil {
		return nil, fmt.Errorf("puml: %w", err)
	}
	return svg, nil
}

// Close makes further calls of Render fail.
func (r *Renderer) Close() error {
	r.closed.Store(true)
	return nil
}
