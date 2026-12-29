// Command vizwasm extracts the Graphviz WebAssembly module embedded in
// viz-global.js and gives its minified exports their original names, which it
// reads from the JavaScript glue code. It reads viz-global.js from standard
// input and writes the module to standard output.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
)

const exportSection = 7

var (
	module = regexp.MustCompile(`data:application/octet-stream;base64,([A-Za-z0-9+/=]{1000,})`)
	// B._viz_layout=(A,I,g)=>(B._viz_layout=yA.X)(A,I,g)
	export = regexp.MustCompile(`\(\w+\._(\w+)=\w+\.([\w$]+)\)`)
	// g=yA.z,J.unshift(g): the constructors, run once before anything else
	ctors = regexp.MustCompile(`=\w+\.([\w$]+),\w+\.unshift\(`)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "vizwasm:", err)
		os.Exit(1)
	}
}

func run() error {
	js, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	m := module.FindSubmatch(js)
	if m == nil {
		return errors.New("no embedded module found")
	}
	wasm, err := base64.StdEncoding.DecodeString(string(m[1]))
	if err != nil {
		return err
	}
	names := map[string]string{}
	for _, e := range export.FindAllSubmatch(js, -1) {
		names[string(e[2])] = string(e[1])
	}
	c := ctors.FindSubmatch(js)
	if c == nil {
		return errors.New("no constructor call found")
	}
	names[string(c[1])] = "call_ctors"
	for _, want := range []string{"malloc", "free", "viz_layout", "viz_render"} {
		found := false
		for _, name := range names {
			found = found || name == want
		}
		if !found {
			return fmt.Errorf("export %s not found", want)
		}
	}
	out, err := rename(wasm, names)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}

// rename rewrites the export section of a module. Exports without a name get
// one that is unique regardless of case.
func rename(wasm []byte, names map[string]string) ([]byte, error) {
	if len(wasm) < 8 || !bytes.HasPrefix(wasm, []byte("\x00asm")) {
		return nil, errors.New("not a WebAssembly module")
	}
	out := bytes.Clone(wasm[:8])
	r := bytes.NewReader(wasm[8:])
	for r.Len() > 0 {
		id, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		body, err := readBytes(r)
		if err != nil {
			return nil, err
		}
		if id == exportSection {
			if body, err = renameExports(body, names); err != nil {
				return nil, err
			}
		}
		out = append(out, id)
		out = appendBytes(out, body)
	}
	return out, nil
}

func renameExports(body []byte, names map[string]string) ([]byte, error) {
	r := bytes.NewReader(body)
	n, err := binary.ReadUvarint(r)
	if err != nil {
		return nil, err
	}
	out := binary.AppendUvarint(nil, n)
	for i := range n {
		name, err := readBytes(r)
		if err != nil {
			return nil, err
		}
		kind, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		index, err := binary.ReadUvarint(r)
		if err != nil {
			return nil, err
		}
		renamed, ok := names[string(name)]
		if !ok {
			renamed = fmt.Sprintf("unnamed_%d", i)
		}
		out = appendBytes(out, []byte(renamed))
		out = append(out, kind)
		out = binary.AppendUvarint(out, index)
	}
	return out, nil
}

func readBytes(r *bytes.Reader) ([]byte, error) {
	n, err := binary.ReadUvarint(r)
	if err != nil {
		return nil, err
	}
	if n > uint64(r.Len()) {
		return nil, io.ErrUnexpectedEOF
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return b, err
}

func appendBytes(dst, b []byte) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(b))), b...)
}
