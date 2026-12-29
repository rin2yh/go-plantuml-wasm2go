# plantuml-go

公式の PlantUML エンジンを Go で動かす研究用モノレポです。

- `render/`: [pumlv](https://github.com/rin2yh/pumlv) から使う描画ライブラリ
- `research/quickjs/`: QuickJS + wasm2go
- `research/teavm-c/`: Java を C 経由で変換
- `research/teavm-c-min/`: 同じ方式で、MIT 版から SVG 出力だけを変換
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換
