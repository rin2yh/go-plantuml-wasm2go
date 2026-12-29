# teavm-c

PlantUML 本体（Java）を C、wasm、Go の順に変換する実験です。JavaScript を経由しません。

```
Java --TeaVM--> C --zig cc--> wasm --wasm2go--> Go
```

Java から C への変換は、PlantUML 本体の実験的な仕組み（`src/teavm-c`）を使います。

```sh
pip install ziglang
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
./build.sh
./plantuml -tsvg diagram.puml
```

JDK 17 以上、`gcc`、`git`、`python3` も必要です。2 コアの環境で 7〜8 分かかりました。

## 結果（2026-12-29、linux/amd64、PlantUML fea90fc）

本体の回帰テストを、本体の実行スクリプト（`tools/vega-engines/run_vega_c.py --no-png`）と期待値で実行。

| 合格 | 不合格 | 対象外 |
|---:|---:|---:|
| 1624 | 1 | 389 |

不合格の 1 件は、本体側で `allow-failure` が付いている。

| 図 | `render`（QuickJS、2 回目以降） | この方式（毎回起動） |
|---|---:|---:|
| seq.puml | 95ms | 約 55ms |
| class.puml | 98ms | 約 67ms |
| large-er.puml（699 行） | 3.3 秒 | 約 0.2 秒 |

| | `render` の `puml2svg` | この方式 |
|---|---:|---:|
| バイナリ | 15.4MB | 83.9MB |
| Go の生成コード | 約 24MB | 約 140MB |

`-Os` にし、テーマ、アイコン、スプライト以外の同梱ファイル（標準ライブラリなど）を外すと 64.0MB だった。

## 分かったこと

- 標準ライブラリ（C4、AWS など）、テーマ、絵文字は、本体の C 版に最初から入っている。
- レイアウトは Graphviz ではなく、本体内蔵の Smetana。
- TeaVM 0.17.1 は配列の `clone` で要素の大きさを誤り、32 ビット環境で `double[]` が欠ける（TeaVM の開発版では修正済み）。`build/patch.py` で直している。直す前は 941 件が不合格だった。
- 例外処理の `setjmp` は、wasm の例外機能に置き換えると wasm2go を通る。

## 課題

- サイズ。生成された C の約 4 分の 1 は、`!pragma layout elk` 用の ELK とその依存。SVG 出力だけの入口を作れば、ほかに PDF や数式も外せる。
- ライセンス。本体の C 版の設定は GPL 版にしかない。MIT の pumlv に入れるには、MIT 版のソースから生成する必要がある。
