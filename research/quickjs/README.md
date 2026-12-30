# quickjs

An experiment that runs the official `plantuml.js` (built with TeaVM) on QuickJS, and translates QuickJS to Go with wasm2go.
The result uses neither cgo nor a wasm runtime.

```sh
pip install ziglang
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
./build.sh && ./app
```

Versions tested: @plantuml/core 1.2026.10 / quickjs-ng f7a7f07 / wasm2go 72c98d6 / zig 0.17.1

## Results (2026-12-29, linux/amd64)

The binary is 8.9MB. The first run includes initialization. Measured with the `examples` of pumlv.

| Diagram | First run | Second run |
|---|---:|---:|
| seq.puml | 883ms | 104ms |
| class.puml | 281ms | 129ms |
| large-er.puml (699 lines) | 4601ms | 4889ms |

- Parsing `plantuml.js` takes about 10 seconds, so it is compiled to bytecode at build time.
- The default output of wasm2go fails with `jump-table ... not followed by indexed load`. `-pure` avoids this.

## Open issues

- Text widths are estimates in `shim.js`. Replace them with font measurement.
- Graphviz (viz-global.js) is not loaded. Differences in layout from the browser version have not been checked.
