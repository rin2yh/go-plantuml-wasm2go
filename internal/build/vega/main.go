// Command vega renders a diagram of PlantUML's regression tests. vega.py runs
// it in the folder of the diagram.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/rin2yh/go-plantuml-wasm2go/internal/plantuml"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	svg, err := plantuml.Run(string(src), plantuml.Files{Root: "."}, os.Args[1:]...)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(svg)
	return err
}
