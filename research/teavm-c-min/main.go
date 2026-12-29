// Command plantuml-svg reads PlantUML from standard input and writes SVG.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/rin2yh/go-plantuml-wasm2go/research/teavm-c-min/engine"
	"github.com/rin2yh/go-plantuml-wasm2go/research/teavm-c-min/engine/base"
)

// maxMemory is reserved address space. Pages are only committed when used.
const maxMemory = 2 << 30

func main() { os.Exit(run()) }

func run() (code int) {
	fsys, err := base.HostFS("/")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cfg := base.HostWASIConfig()
	cfg.FS = fsys
	cfg.Env = append(cfg.Env, "PWD="+wd)

	// The guest ends with a panic that carries its exit code.
	defer func() {
		cause := recover()
		if cause == nil {
			return
		}
		if exit := (*base.WasiExitError)(nil); asError(cause, &exit) {
			code = int(exit.Code)
			return
		}
		fmt.Fprintln(os.Stderr, "plantuml-svg crashed:", cause)
		code = 134
	}()
	engine.Start(engine.NewWithWASIReserve(base.NewWASI(cfg), maxMemory))
	return 0
}

func asError(cause any, target **base.WasiExitError) bool {
	err, ok := cause.(error)
	return ok && errors.As(err, target)
}
