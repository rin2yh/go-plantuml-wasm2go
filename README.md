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

## 標準ライブラリ

C4 は同梱しているため、`!include <C4/C4_Container>` のように書くだけで使えます。

AWS や Office などは、[plantuml-stdlib](https://github.com/plantuml/plantuml-stdlib) の `stdlib` フォルダーを渡すと使えます。必要なライブラリのフォルダーだけを置いても動きます。

```go
r, err := puml.New(puml.WithStdlib(os.DirFS("plantuml-stdlib/stdlib")))
```

コマンドでは `puml2svg -stdlib plantuml-stdlib/stdlib` と指定します。

C4 以外を同梱しない理由は、容量と、ライセンスの条件です。AWS と IBM のアイコンは改変を認めない CC BY-ND 2.0、AdaML は GPL で、元のリポジトリにライセンスの記載がないものもあります。使うライブラリの条件は、それぞれの配布元で確かめてください。

## 生成

エンジンの生成コード（約 23MB）はコミットしてあるため、使うだけなら生成は不要です。`internal/build` を変えたときや、PlantUML の版を上げるときに作り直します。

```sh
pip install ziglang==0.17.1
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

`gcc`、`git`、`node`、`npm` も使います。同梱物の版を変えたら、`NOTICE` も更新します。`metrics.js` を作り直す場合だけ `fonttools` と Liberation フォントが必要です。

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

このうち標準ライブラリを使う 114 件は、上の比較では両者ともライブラリなしで描いている。同じライブラリを両者に渡して比べ直した結果は次のとおり。

| 結果 | 件数 |
|---|---:|
| 完全に一致 | 51 |
| アイコンの画素の色だけが最大 1/255 異なる | 52 |
| 公式エンジンと同じエラーの図になる | 11 |

比べたのは同じ版の公式エンジンの出力で、本体のテストが持つ期待値（JVM 用の専用形式）ではない。

文字の計測は、Liberation フォントの Chrome と 7 図で比べた。横幅は 2 倍解像度の Chrome と一致し、高さは 0〜2.5% 大きい。

## 制限

- ファイルの `!include` は使えない。テーマ、絵文字、OpenIconic は使える。
- テーマ `sunlust` は GPL 3+ のため同梱していない。
- 1 つの `Renderer` は 1 図ずつ処理する。実行中の描画は中断できない。

## 性能（linux/amd64、2 回目以降）

| 図 | 時間 |
|---|---:|
| seq.puml | 95ms |
| class.puml | 98ms |
| large-er.puml（699 行） | 3.3 秒 |
| C4 の小さな図（3 要素） | 3.8 秒（初回 7.3 秒） |

標準ライブラリの図は、マクロの読み込みに時間がかかる。ライブラリ全体を読む図（`<office/all>` など）は数十秒から 1 分以上になる。必要な部品だけを `!include` すると短くなる。

起動は約 80ms、QuickJS 側のメモリは 65〜80MiB。`puml2svg` のバイナリは 16.6MB。

大きな図の残りの時間は、多数の小さな JS 関数に分散している。QuickJS の `-O3` と Go の PGO は、効果が計測の揺れの範囲だった。

## 実験

`research/` には、方式を選ぶために試したものを残しています。ライブラリからは使いません。

- `research/quickjs/`: QuickJS + wasm2go。このライブラリの元になった試作
- `research/teavm-c/`: Java を C 経由で変換
- `research/teavm-c-min/`: 同じ方式で、MIT 版から SVG 出力だけを変換
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換

## ライセンス

MIT License です。生成コードには PlantUML（MIT）、Graphviz（EPL 1.0）、QuickJS（MIT）などが含まれ、それぞれのライセンスに従います。一覧と全文は [NOTICE](NOTICE) にあります。このライブラリを組み込んだプログラムを配布するときは、このファイルも添えてください。
