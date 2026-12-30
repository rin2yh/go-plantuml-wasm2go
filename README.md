# go-plantuml-wasm2go

PlantUML の図を SVG にする Go のライブラリです。
PlantUML 本体（Java）を Go に変換したもので、Java、Graphviz、cgo、wasm ランタイムのどれも使わずに、Go だけで動きます。PlantUML 公式のプロジェクトではありません。

## 使い方

### ライブラリ

Go 1.26 以上で使えます。

```sh
go get github.com/rin2yh/go-plantuml-wasm2go
```

```go
import puml "github.com/rin2yh/go-plantuml-wasm2go"

r, err := puml.New()
if err != nil {
	return err
}
defer r.Close()
svg, err := r.Render("@startuml\nAlice -> Bob\n@enduml")
```

- `Renderer` は使い回せて、複数の goroutine から同時に呼べます。
- 1 回の `Render` で描くのは、ソースの中の最初の図です。
- 図の文法の誤りは、`error` ではなく、誤りの内容を描いた SVG として返ります。

### ファイルの読み込み

手元のファイルを `!include` などで読む図には、読める範囲と、相対パスの基準になるフォルダーを渡します。渡さなければ、ファイルは読めません。

```go
// 図からは docs の中だけが見える。相対パスは docs/diagrams が基準
r, err := puml.New(puml.WithFiles("docs", "diagrams"))
```

PlantUML の標準ライブラリ（C4、AWS など）とテーマは組み込み済みで、`WithFiles` なしで使えます。

### コマンド

標準入力の図を SVG にして、標準出力に書きます。

```sh
go install github.com/rin2yh/go-plantuml-wasm2go/cmd/puml2svg@latest
puml2svg < diagram.puml > diagram.svg
```

## PlantUML との互換性

もとにした PlantUML は、開発版の 1.2026.11beta1（fea90fc）です。
PlantUML 本体の回帰テストのうち、SVG を比べられる 1,584 件中 1,565 件で、本体の期待値と一致します。残りの 19 件は、下の「制限」にある図の中の図、ギリシャ文字、数独です。この照合は CI で確かめています。

## 制限

- 図の中の図（`{{ }}`）と数独は描けない。本体の MIT 版に含まれていない。
- 数式の `\text{}` の中のギリシャ文字は、見る環境のフォントで表示する。`\alpha` などは専用の字形で描く。
- URL の `!include` は使えない。
- クラス図などの配置は、Graphviz ではなく本体内蔵の Smetana で決まる。
- 非常に大きな図は、エンジンのメモリ（64MB）を使い切り、エラーになる。シーケンス図では、3,000 メッセージは描けて、5,000 メッセージはエラーになった。
- 実行中の描画は中断できない。

## 性能（linux/amd64）

4 コアの環境で、1 枚を描く時間と、`puml2svg` の最大メモリです。

| 図 | 時間 | メモリ |
|---|---:|---:|
| シーケンス図（`seq.puml`） | 約 0.05 秒 | 87MB |
| クラス図（`class.puml`） | 約 0.07 秒 | 93MB |
| 699 行の ER 図（`large-er.puml`） | 約 0.27 秒 | 128MB |

`puml2svg` のバイナリは約 61MB（`-trimpath -ldflags="-s -w"`）。最初のビルドには 1〜2 分かかります。

## ライセンス

MIT License です。生成コードには PlantUML（MIT）、Graphviz を Java に移した Smetana（EPL 1.0）、TeaVM（Apache 2.0）などが含まれ、それぞれのライセンスに従います。一覧と全文は [NOTICE](NOTICE) にあります。

テーマと標準ライブラリは、公式の MIT 版と同じく、すべてをデータとして埋め込んでいます。この中には、GPL のもの（テーマ `sunlust`、ライブラリ AdaML）、改変を認めない CC BY-ND 2.0 のアイコン（awslib、ibm）、ライセンスの記載がないものがあります。企業のロゴやアイコンには、各社の商標も含まれます。

このライブラリを組み込んだプログラムを配布するときは、`NOTICE` も添えてください。

## 開発

変換の仕組み、エンジンの作り直し方、本体のテストとの照合は [docs/development.md](docs/development.md) にあります。
