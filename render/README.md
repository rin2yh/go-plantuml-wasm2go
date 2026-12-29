# render

公式の `plantuml.js` を Go だけで動かし、PlantUML を SVG にするライブラリです。
cgo と wasm ランタイムは使いません。

```go
r, err := render.New()
if err != nil {
	return err
}
defer r.Close()
svg, err := r.Render("@startuml\nAlice -> Bob\n@enduml")
```

## 生成

エンジン（約 12MB）は Git に入れていません。最初に生成が必要です。

```sh
pip install ziglang
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

`gcc`、`git`、`npm` も使います。`metrics.js` を作り直す場合だけ `fonttools` と Liberation フォントが必要です。

## 仕組み

1. `plantuml.js` を QuickJS のバイトコードにして埋め込む（実行時の構文解析に約 10 秒かかるため）
2. QuickJS を wasm にし、wasm2go で Go に変換する
3. `shim.js` が、エンジンの使う範囲の DOM と文字計測を代替する

文字幅は Arial / Helvetica 相当の表から求め、SVG の `textLength` にも書きます。表示側の書体が違っても枠に収まります。

## 公式出力との比較

シーケンス、クラス、大きな ER、状態、アクティビティ、日本語入りの 6 図で、Chrome 上の公式エンジン（Graphviz なし、書体は Liberation）と要素の構成が一致しました。

- 横幅は、文字幅を丸めない 2 倍解像度の Chrome と一致
- 高さは、等倍の Chrome と一致

## 制限

- Graphviz（viz-global.js）を使わないため、クラス図・ER 図・状態図の配置は、Graphviz を使うブラウザ版と異なる。
- 1 つの `Renderer` は 1 図ずつ処理する。実行中の描画は中断できない。

## 性能（linux/amd64、2 回目以降）

| 図 | 時間 |
|---|---:|
| seq.puml | 95ms |
| class.puml | 130ms |
| large-er.puml（699 行） | 4.6 秒 |

起動は約 80ms、エンジンのメモリは 65〜80MiB。
