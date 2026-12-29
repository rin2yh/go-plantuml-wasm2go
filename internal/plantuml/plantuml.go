// Package plantuml runs PlantUML, translated from Java to Go.
package plantuml

import (
	"bytes"
	"errors"
	"fmt"
	"math/bits"
	"path"
	"runtime"
	"strings"

	"github.com/rin2yh/go-plantuml-wasm2go/internal/engine"
	"github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
)

// reserve is the memory set aside for one run. On 64-bit Linux and macOS it is
// address space, whose pages are only committed when the engine touches them.
// Elsewhere it is allocated in full, so it is only what the engine needs: its
// Java heap has a fixed size, and it ends up with 224 MiB.
func reserve() int {
	if bits.UintSize == 64 && (runtime.GOOS == "linux" || runtime.GOOS == "darwin") {
		return 1 << 30
	}
	return 224 << 20
}

// Files is what a diagram can read. The zero value is nothing.
type Files struct {
	Root string // folder of the host that the diagram sees as "/"
	Dir  string // slash-separated folder of the diagram in Root
}

// Run runs the main function of internal/build/RenderSvg.java and returns the
// SVG of the first diagram in source. It is safe for concurrent use.
func Run(source string, files Files, args ...string) (svg []byte, err error) {
	// Editors on Windows save a byte order mark, which PlantUML takes for text.
	source = strings.TrimPrefix(source, "\ufeff")
	var stdout, stderr bytes.Buffer
	cfg := base.WASIConfig{
		Args:   append([]string{"plantuml"}, args...),
		Stdin:  strings.NewReader(source),
		Stdout: &stdout,
		Stderr: &stderr,
	}
	if files.Root != "" {
		fsys, err := base.HostFS(files.Root)
		if err != nil {
			return nil, err
		}
		defer fsys.Close()
		cfg.FS = fsys
		cfg.Env = []string{"PWD=" + path.Join("/", files.Dir)}
	}
	defer func() {
		cause := recover()
		if cause == nil {
			return
		}
		// The engine ends with a panic that carries its exit code.
		if e, ok := cause.(error); ok {
			if exit := (*base.WasiExitError)(nil); errors.As(e, &exit) && exit.Code == 0 {
				svg, err = stdout.Bytes(), nil
				return
			}
		}
		svg, err = nil, fmt.Errorf("engine crashed: %v: %s", cause, strings.TrimSpace(stderr.String()))
	}()
	mod := engine.NewWithWASIReserve(base.NewWASI(cfg), reserve())
	defer engine.ReleaseMemory(mod)
	engine.Start(mod)
	return stdout.Bytes(), nil
}
