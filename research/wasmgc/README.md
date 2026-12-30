# wasmgc

An experiment that translates the official `plantuml.wasm` (Wasm GC) directly to Go with wasm2go.

wasm2go 72c98d6 cannot read the GC types, and stops with `parse: section 1: type[1]: bad tag 0x5e (want 0x60)`.
