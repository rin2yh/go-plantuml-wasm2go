// Command puml2svg reads PlantUML from standard input and writes SVG to
// standard output.
package main

import (
	"fmt"
	"io"
	"os"

	puml "github.com/rin2yh/go-plantuml-wasm2go"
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
	r, err := puml.New()
	if err != nil {
		return err
	}
	defer r.Close()
	svg, err := r.Render(string(src))
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(svg)
	return err
}
