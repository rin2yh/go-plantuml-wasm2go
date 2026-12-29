# go-plantuml-wasm2go

PlantUML 本体（Java）を Go に変換し、図を SVG にするライブラリです。
cgo と wasm ランタイムは使いません。PlantUML 公式のプロジェクトではありません。

```go
import puml "github.com/rin2yh/go-plantuml-wasm2go"

r, err := puml.New()
if err != nil {
	return err
}
defer r.Close()
svg, err := r.Render("@startuml\nAlice -> Bob\n@enduml")
```

手元のファイルを `!include` などで読む図には、読める範囲と、相対パスの基準になるフォルダーを渡します。渡さなければ、ファイルは読めません。

```go
// 図からは docs の中だけが見える。相対パスは docs/diagrams が基準
r, err := puml.New(puml.WithFiles("docs", "diagrams"))
```

## 仕組み

PlantUML 本体に含まれる、C に変換するための実験的な仕組みを使っています。

```
PlantUML（Java） --TeaVM--> C --zig cc--> wasm --wasm2go--> Go
```

`internal/build/build.sh` が、公式の MIT 版のソースをそのまま変換します。文法の解釈、配置、文字の計測、ファイルの読み込みは、すべて本体の処理です。自作しているのは、標準入力の図を SVG にして標準出力に書く入口（`RenderSvg.java`）と、それを呼ぶ Go のコードです。描画のたびに新しいエンジンを動かすため、前の図の影響を受けず、並行して描けます。

## 本体のテストとの照合

PlantUML 本体の回帰テスト（`src/test/resources/vega`）を描き、本体が持つ期待値と比べた結果です。

| 結果 | 件数 | |
|---|---:|---|
| 一致 | 1,565 | |
| 差あり | 19 | 図の中の図 15、`\text{}` の中のギリシャ文字 3、数独 1 |
| 期待値なし | 1 | |
| 照合外 | 429 | エラーになることを期待する図、SVG 以外の出力、期待値の指定がない図 |

照合の方法:

```sh
go build -o internal/build/work/vega ./internal/build/vega
python3 internal/build/vega.py internal/build/work/plantuml internal/build/work/vega
```

## 制限

- 数式の `\text{}` の中のギリシャ文字は、見る環境のフォントで表示する。専用のフォントが GPL のため、公式の MIT 版と同じく含めていない。`\alpha` などは専用の字形で描く。
- 図の中の図（`{{ }}`）と数独は描けない。本体の MIT 版に含まれていない。
- URL の `!include` は使えない。
- クラス図などの配置は、Graphviz ではなく本体内蔵の Smetana で決まる。
- もとにした PlantUML は開発版（1.2026.11beta1、fea90fc）。C への変換が整ったのが 1.2026.10 より後のため。
- 非常に大きな図は、エンジンのメモリ（Java のヒープ 64MB）を使い切り、エラーになる。シーケンス図では、3,000 メッセージは描けて、5,000 メッセージはエラーになった。
- 実行中の描画は中断できない。

## 性能（linux/amd64）

4 コアの環境で、1 枚を描く時間と、`puml2svg` の最大メモリです。

| 図 | 時間 | メモリ |
|---|---:|---:|
| シーケンス図（`seq.puml`） | 約 0.05 秒 | 87MB |
| クラス図（`class.puml`） | 約 0.07 秒 | 93MB |
| 699 行の ER 図（`large-er.puml`） | 約 0.27 秒 | 128MB |

`puml2svg` のバイナリは約 61MB（`-trimpath -ldflags="-s -w"`）。生成コードは約 98MB で、最初のビルドに 1〜2 分かかります。

## 生成

エンジンの生成コードはコミットしてあるため、使うだけなら生成は不要です。`internal/build` を変えたときや、PlantUML の版を上げるときに作り直します。

```sh
pip install ziglang==0.17.1
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

JDK 17 以上、`gcc`、`git`、`python3` も使います。4 コアの環境で約 4 分かかります。同梱物の版を変えたら、`NOTICE` も更新します。

## 実験

`research/` には、方式を選ぶために試したものを残しています。ライブラリからは使いません。

- `research/teavm-c/`: 今の方式の元になった試作。GPL 版の全機能を変換
- `research/teavm-c-min/`: MIT 版から数式や PNG を外し、SVG 出力だけを変換
- `research/quickjs/`: 公式の `plantuml.js` を、Go に変換した QuickJS で動かす。以前の方式
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換

文書の中の「ルートの `puml2svg`」は、QuickJS を使っていた以前の版を指します。

## ライセンス

MIT License です。生成コードには PlantUML（MIT）、Graphviz を Java に移した Smetana（EPL 1.0）、TeaVM（Apache 2.0）などが含まれ、それぞれのライセンスに従います。一覧と全文は [NOTICE](NOTICE) にあります。

テーマと標準ライブラリは、公式の MIT 版と同じく、すべてをデータとして埋め込んでいます。この中には、GPL のもの（テーマ `sunlust`、ライブラリ AdaML）、改変を認めない CC BY-ND 2.0 のアイコン（awslib、ibm）、ライセンスの記載がないものがあります。企業のロゴやアイコンには、各社の商標も含まれます。

このライブラリを組み込んだプログラムを配布するときは、このファイルも添えてください。
