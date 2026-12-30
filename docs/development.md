# 開発

## 仕組み

PlantUML 本体に含まれる、C に変換するための実験的な仕組みを使っています。

```mermaid
flowchart LR
  java["PlantUML（Java）"] -->|TeaVM| c["C"] -->|zig cc| wasm["wasm"] -->|wasm2go| go["Go"]
```

`internal/build/build.sh` が、公式の MIT 版のソースをそのまま変換します。文法の解釈、配置、文字の計測、ファイルの読み込みは、すべて本体の処理です。自作しているのは、標準入力の図を SVG にして標準出力に書く入口（`RenderSvg.java`）と、それを呼ぶ Go のコードです。描画のたびに新しいエンジンを動かすため、前の図の影響を受けず、並行して描けます。

もとにした PlantUML が開発版（1.2026.11beta1、fea90fc）なのは、C への変換が整ったのが 1.2026.10 より後のためです。数式の `\text{}` の中のギリシャ文字のフォントは、GPL のため、公式の MIT 版と同じく含めていません。

## 生成

エンジンの生成コード（約 98MB）はコミットしてあるため、使うだけなら生成は不要です。`internal/build` を変えたときや、PlantUML の版を上げるときに作り直します。

```sh
pip install ziglang==0.17.1
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

JDK 17 以上、`gcc`、`git`、`python3` も使います。4 コアの環境で約 4 分かかります。同梱物の版を変えたら、[NOTICE](../NOTICE) も更新します。

## 本体のテストとの照合

PlantUML 本体の回帰テスト（`src/test/resources/vega`）を描き、本体が持つ期待値と比べた結果です。

| 結果 | 件数 | |
|---|---:|---|
| 一致 | 1,565 | |
| 差あり | 19 | 図の中の図 15、`\text{}` の中のギリシャ文字 3、数独 1 |
| 期待値なし | 1 | |
| 照合外 | 429 | エラーになることを期待する図、SVG 以外の出力、期待値の指定がない図 |

CI の「PlantUML regression tests」で毎回照合します。差ありと期待値なしの図は `internal/build/vega_known.txt` に載せてあり、それ以外の差が出るか、載っている図の結果が変わると失敗します。PlantUML の版を上げるなどして結果が変わったら、内容を確かめて、このファイルと上の表を更新します。

手元での照合（`internal/build/work/plantuml` は `go generate .` が取得します）:

```sh
go build -o internal/build/work/vega ./internal/build/vega
python3 internal/build/vega.py internal/build/work/plantuml internal/build/work/vega
```

## 性能（linux/amd64）

4 コアの環境で、1 枚を描く時間と、`puml2svg` の最大メモリです。

| 図 | 時間 | メモリ |
|---|---:|---:|
| シーケンス図（`seq.puml`） | 約 0.05 秒 | 87MB |
| クラス図（`class.puml`） | 約 0.07 秒 | 93MB |
| 699 行の ER 図（`large-er.puml`） | 約 0.27 秒 | 128MB |

`puml2svg` のバイナリは約 61MB（`-trimpath -ldflags="-s -w"`）。最初のビルドには 1〜2 分かかります。

非常に大きな図は、Java のヒープ 64MB を使い切ってエラーになります。シーケンス図では、3,000 メッセージは描けて、5,000 メッセージはエラーになりました。

## 実験

`research/` には、方式を選ぶために試したものを残しています。ライブラリからは使いません。

- `research/teavm-c/`: 今の方式の元になった試作。GPL 版の全機能を変換
- `research/teavm-c-min/`: MIT 版から数式や PNG を外し、SVG 出力だけを変換
- `research/quickjs/`: 公式の `plantuml.js` を、Go に変換した QuickJS で動かす。以前の方式
- `research/wasmgc/`: 公式 `plantuml.wasm` の直接変換

文書の中の「ルートの `puml2svg`」は、QuickJS を使っていた以前の版を指します。
