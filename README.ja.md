# go-plantuml-wasm2go

[English](README.md) | 日本語

PlantUML の図を SVG にする Go のライブラリです。
PlantUML 本体を Go に変換したもので、Java も Graphviz も cgo も使わずに動きます。PlantUML 公式のプロジェクトではありません。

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

## 互換性と制限

PlantUML 1.2026.11beta1 をもとにしています。本体の回帰テストのうち、SVG を比べられる図の約 99% が、本体の期待値と一致します。

- 図の中の図（`{{ }}`）と数独は描けない。
- 数式の `\text{}` の中のギリシャ文字は、見る環境のフォントで表示する。
- URL の `!include` は使えない。
- クラス図などの配置は、Graphviz ではなく PlantUML 内蔵の Smetana で決まる。
- 非常に大きな図はエラーになる。シーケンス図では 3,000 メッセージまで描けることを確かめている。
- 実行中の描画は中断できない。

最初のビルドには 1〜2 分かかり、バイナリは約 60MB 大きくなります。

## ライセンス

MIT License です。生成コードには PlantUML（MIT）、Graphviz を Java に移した Smetana（EPL 1.0）、TeaVM（Apache 2.0）などが含まれ、それぞれのライセンスに従います。一覧と全文は [NOTICE](NOTICE) にあります。

テーマと標準ライブラリは、公式の MIT 版と同じく、すべてをデータとして埋め込んでいます。この中には、GPL のもの（テーマ `sunlust`、ライブラリ AdaML）、改変を認めない CC BY-ND 2.0 のアイコン（awslib、ibm）、ライセンスの記載がないものがあります。企業のロゴやアイコンには、各社の商標も含まれます。

このライブラリを組み込んだプログラムを配布するときは、`NOTICE` も添えてください。

## 開発

[docs/development.md](docs/development.md)（英語）を見てください。
