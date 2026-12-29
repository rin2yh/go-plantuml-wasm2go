package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"github.com/rin2yh/go-plantuml-wasm2go/research/quickjs/q"
	"os"
	"time"
)

//go:embed all.js.gz
var js []byte

func main() {
	t := time.Now()
	z, _ := gzip.NewReader(bytes.NewReader(js))
	defer func() {
		r := recover()
		var x *q.WasiExitError
		if e, ok := r.(error); r != nil && !(ok && errors.As(e, &x)) {
			fmt.Println("PANIC", r)
		}
		fmt.Println("total", time.Since(t).Round(time.Millisecond))
	}()
	m := q.NewWithWASIReserve(q.NewWASI(q.WASIConfig{Args: []string{"q"}, Stdin: z, Stdout: os.Stdout, Stderr: os.Stderr}), 1<<30)
	m.Start()
}
