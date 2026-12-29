# plantuml-go

公式の PlantUML エンジンを Go で動かす研究用モノレポです。

- `render/`: PlantUML を SVG にする Go ライブラリ。公式の `plantuml.js` を動かす QuickJS と、Graphviz を wasm2go で Go に変換
- `research/quickjs/`: QuickJS + wasm2go
- `research/teavm-c/`: Java を C 経由で変換
- `research/teavm-c-min/`: 同じ方式で、MIT 版から SVG 出力だけを変換
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換
