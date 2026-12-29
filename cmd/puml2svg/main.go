// Command puml2svg reads PlantUML from standard input and writes SVG to
// standard output. The flag -stdlib names a directory with more standard
// libraries; see puml.WithStdlib.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	puml "github.com/rin2yh/plantuml-go"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	stdlib := flag.String("stdlib", "", "`directory` of PlantUML standard libraries, one directory per library")
	flag.Parse()
	var opts []puml.Option
	if *stdlib != "" {
		opts = append(opts, puml.WithStdlib(os.DirFS(*stdlib)))
	}

	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	r, err := puml.New(opts...)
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
