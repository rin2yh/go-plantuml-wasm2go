package engine

import "embed"

// Bytecode is the gzip-compressed QuickJS bytecode of plantuml.js.
//
//go:embed plantuml.bc.gz
var Bytecode []byte

// Resources holds the gzip-compressed scripts that plantuml.js loads on
// demand, as resources/<name>.gz.
//
//go:embed resources
var Resources embed.FS
