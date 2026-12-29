# quickjs

公式の `plantuml.js`（TeaVM ビルド）を QuickJS で動かし、QuickJS を wasm2go で Go に変換する実験です。
生成物は cgo も wasm ランタイムも使いません。

```sh
pip install ziglang
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6eb76e
./build.sh && ./app
```

検証時の版: @plantuml/core 1.2026.10 / quickjs-ng f7a7f07 / wasm2go 72c98d6 / zig 0.17.1

## 結果（2026-12-29、linux/amd64）

バイナリは 8.9MB。1 回目は初期化を含む。pumlv の `examples` で計測。

| 図 | 1 回目 | 2 回目 |
|---|---:|---:|
| seq.puml | 883ms | 104ms |
| class.puml | 281ms | 129ms |
| large-er.puml（699 行） | 4601ms | 4889ms |

- `plantuml.js` の構文解析に約 10 秒かかるため、ビルド時にバイトコード化する。
- wasm2go の既定出力は `jump-table ... not followed by indexed load` で失敗する。`-pure` で回避。

## 課題

- 文字幅は `shim.js` の概算。フォント計測に置き換える。
- Graphviz（viz-global.js）は読み込んでいない。ブラウザ版との配置の差は未確認。
