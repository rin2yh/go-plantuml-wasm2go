# wasmgc

公式の `plantuml.wasm`（Wasm GC）を wasm2go で直接 Go に変換する実験です。

wasm2go 72c98d6 では GC の型を読めず、`parse: section 1: type[1]: bad tag 0x5e (want 0x60)` で止まります。
