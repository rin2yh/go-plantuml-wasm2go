# teavm-c-min

[teavm-c](../teavm-c) の縮小版です。PlantUML の MIT 版から SVG 出力だけを取り出し、C、wasm、Go の順に変換します。
pumlv に入れられる大きさになるかを調べるために作りました。

```sh
./build.sh
./plantuml-svg < diagram.puml > diagram.svg
```

必要なものは `teavm-c` と同じです。2 コアの環境で約 4 分かかりました。

## 結果（2026-12-29、linux/amd64、PlantUML fea90fc）

| | ルートの `puml2svg` | teavm-c | teavm-c-min |
|---|---:|---:|---:|
| バイナリ | 15.4MB | 83.9MB | 41.7MB |
| Go の生成コード | 約 24MB | 約 140MB | 約 74MB |
| seq.puml | 95ms | 約 55ms | 約 47ms |
| class.puml | 98ms | 約 67ms | 約 53ms |
| large-er.puml（699 行） | 3.3 秒 | 約 0.2 秒 | 約 0.22 秒 |

ルートの `puml2svg` の時間は 2 回目以降、ほかの 2 つは毎回起動した時間です。絵文字も外すと 38.7MB でした。

本体の回帰テストの期待値との照合（`python3 build/vega.py work/plantuml ./plantuml-svg`）:

| 合格 | 不合格 | 期待値なし | 対象外 |
|---:|---:|---:|---:|
| 1235 | 349 | 1 | 429 |

不合格の内訳:

| 件数 | 内容 |
|---:|---|
| 211 | 数式。`build/cut.py` で外した。元の文字列をそのまま表示する |
| 109 | 標準ライブラリ。同梱していない |
| 15 | 図の中の図（`{{ }}`）。中身が描かれない |
| 13 | 相対パスのファイル読み込みと、zip の `!import`。入口が図の場所を本体に渡していない |
| 1 | 数独。MIT 版に含まれない |

## 分かったこと

- MIT 版のソースは、本体に同梱の `sjpp.jar` で `__MIT__` を指定すると作れる。ELK などは、この時点で外れる。
- TeaVM の C 出力では、`System.err` が標準出力に混ざる。`!log` などが SVG の前に出るので、`RenderSvg.java` で出力先を替えている。

## 未確認

- pumlv に組み込んだときのサイズ。
- linux/amd64 以外での動作。
