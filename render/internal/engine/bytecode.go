package engine

import _ "embed"

// Bytecode is the gzip-compressed QuickJS bytecode of plantuml.js.
//
//go:embed plantuml.bc.gz
var Bytecode []byte
