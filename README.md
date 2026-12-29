# plantuml-go

公式の `plantuml.js` を Go だけで動かし、PlantUML を SVG にするライブラリです。
cgo と wasm ランタイムは使いません。PlantUML 公式のプロジェクトではありません。

```go
import puml "github.com/rin2yh/plantuml-go"

r, err := puml.New()
if err != nil {
	return err
}
defer r.Close()
svg, err := r.Render("@startuml\nAlice -> Bob\n@enduml")
```

## 生成

エンジンの生成コード（約 23MB）はコミットしてあるため、使うだけなら生成は不要です。`internal/build` を変えたときや、PlantUML の版を上げるときに作り直します。

```sh
pip install ziglang==0.17.1
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

`gcc`、`git`、`curl`、`node`、`npm` も使います。`NOTICE` の版とライセンス文も更新されます。ライセンスの条文の変化や新しいテーマの作者など、人の確認が要る変更はエラーになります。`metrics.js` を作り直す場合だけ `fonttools` と Liberation フォントが必要です。

GitHub Actions の `Generate` は、毎週月曜に PlantUML の新しい版を確かめ、あれば生成して PR を作ります。手動で実行すると、版が同じでも最新版で生成し、差分があれば PR を作ります。リポジトリの設定で、Actions による PR の作成を許可しておきます。

## 仕組み

1. `plantuml.js` を QuickJS のバイトコードにして埋め込む（実行時の構文解析に約 10 秒かかるため）
2. QuickJS を wasm にし、wasm2go で Go に変換する
3. `shim.js` が、エンジンの使う範囲の DOM と文字計測を代替する
4. `optimize.mjs` が、`java.lang.String` の検索系メソッドを JS の組み込みに置き換える（大きな図で約 4 割短縮）
5. `viz-global.js` に入っている Graphviz の wasm も Go に変換し、DOT から SVG への変換だけを引き受ける

文字幅は Arial / Helvetica 相当の表から求め、SVG の `textLength` にも書きます。表示側の書体が違っても枠に収まります。

## 公式出力との比較

PlantUML 本体の回帰テスト（v1.2026.10 の `src/test/resources/vega`、928 件）を、Chrome 上の公式エンジンとこのライブラリの両方で描画し、SVG を比べた。文字の計測関数は両者で揃えた。

| 結果 | 件数 |
|---|---:|
| 完全に一致 | 923 |
| スプライトの画素の色だけが最大 1/255 異なる | 1 |
| 公式エンジンも同じエラーになる | 4 |

比べたのは同じ版の公式エンジンの出力で、本体のテストが持つ期待値（JVM 用の専用形式）ではない。

文字の計測は、Liberation フォントの Chrome と 7 図で比べた。横幅は 2 倍解像度の Chrome と一致し、高さは 0〜2.5% 大きい。

## 制限

- 標準ライブラリ（`!include <C4/C4_Context>` など）とファイルの `!include` は使えない。テーマ、絵文字、OpenIconic は使える。
- テーマ `sunlust` は GPL 3+ のため同梱していない。
- 1 つの `Renderer` は 1 図ずつ処理する。実行中の描画は中断できない。

## 性能（linux/amd64、2 回目以降）

| 図 | 時間 |
|---|---:|
| seq.puml | 95ms |
| class.puml | 98ms |
| large-er.puml（699 行） | 3.3 秒 |

起動は約 80ms、QuickJS 側のメモリは 65〜80MiB。`puml2svg` のバイナリは 15.4MB。

大きな図の残りの時間は、多数の小さな JS 関数に分散している。QuickJS の `-O3` と Go の PGO は、効果が計測の揺れの範囲だった。

## 実験

`research/` には、方式を選ぶために試したものを残しています。ライブラリからは使いません。

- `research/quickjs/`: QuickJS + wasm2go。このライブラリの元になった試作
- `research/teavm-c/`: Java を C 経由で変換
- `research/teavm-c-min/`: 同じ方式で、MIT 版から SVG 出力だけを変換
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換

## ライセンス

MIT License です。生成コードには PlantUML（MIT）、Graphviz（EPL 1.0）、QuickJS（MIT）などが含まれ、それぞれのライセンスに従います。一覧と全文は [NOTICE](NOTICE) にあります。このライブラリを組み込んだプログラムを配布するときは、このファイルも添えてください。
