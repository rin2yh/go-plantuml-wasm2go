# Development

## How it works

This uses the experimental support for translation to C that is part of PlantUML.

```mermaid
flowchart LR
  java["PlantUML (Java)"] -->|TeaVM| c["C"] -->|zig cc| wasm["wasm"] -->|wasm2go| go["Go"]
```

`internal/build/build.sh` translates the official MIT-licensed sources as they are. Parsing, layout, text measurement and file reading are all done by PlantUML. The code written here is the entry point that turns a diagram on standard input into SVG on standard output (`RenderSvg.java`), and the Go code that calls it. Every render runs a new engine, so earlier diagrams have no effect on it, and renders can run in parallel.

The PlantUML version is a development one (1.2026.11beta1, fea90fc) because the translation to C became usable after 1.2026.10. The font for Greek letters inside `\text{}` in formulas is under the GPL, so it is left out, as in the official MIT variant.

## Generating the engine

The generated code of the engine (about 91MB) is committed, so using the library needs no generation. Generate it again after a change to `internal/build`, or to move to another version of PlantUML.

```sh
pip install ziglang==0.17.1
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
go generate .
go test .
```

This also needs JDK 17 or later, `gcc`, `git` and `python3`. It takes about 4 minutes on 4 cores. When the version of a bundled component changes, update [NOTICE](../NOTICE) too.

## Comparison with PlantUML's tests

The results of drawing PlantUML's regression tests (`src/test/resources/vega`) and comparing them with the expected files in PlantUML:

| Result | Count | |
|---|---:|---|
| Match | 1,565 | |
| Different | 19 | 15 diagrams inside diagrams, 3 with Greek letters inside `\text{}`, 1 sudoku |
| No expected file | 1 | |
| Not compared | 429 | Diagrams expected to fail, output other than SVG, no expected output specified |

The CI job "PlantUML regression tests" makes this comparison every time. The diagrams that differ or have no expected file are listed in `internal/build/vega_known.txt`. The job fails on any other difference, and when the result of a listed diagram changes. When results change, for example with a new version of PlantUML, check them and update that file and the table above.

To compare locally (`go generate .` fetches `internal/build/work/plantuml`):

```sh
go build -o internal/build/work/vega ./internal/build/vega
python3 internal/build/vega.py internal/build/work/plantuml internal/build/work/vega
```

## Performance (linux/amd64)

The time to draw one diagram on 4 cores, and the peak memory of `puml2svg`:

| Diagram | Time | Memory |
|---|---:|---:|
| Sequence diagram (`seq.puml`) | about 0.13 s | 101MB |
| Class diagram (`class.puml`) | about 0.14 s | 107MB |
| ER diagram of 699 lines (`large-er.puml`) | about 0.29 s | 142MB |

The data of the engine (22MB) is embedded with gzip (13MB). The first render in a process decompresses it, which takes about 0.08 s of the times above. Later renders reuse the result, which stays in memory.

The `puml2svg` binary is about 51MB (`-trimpath -ldflags="-s -w"`). The first build takes 1 to 2 minutes.

Very large diagrams use up the 64MB Java heap and fail with an error. For sequence diagrams, 3,000 messages worked and 5,000 failed.

## Experiments

`research/` keeps what was tried in order to choose the approach. The library does not use it.

- `research/teavm-c/`: the prototype of the current approach. Translates all features of the GPL variant
- `research/teavm-c-min/`: translates only the SVG output of the MIT variant, without formulas, PNG and so on
- `research/quickjs/`: runs the official `plantuml.js` on QuickJS translated to Go. The previous approach
- `research/wasmgc/`: direct translation of the official `plantuml.wasm`

"The `puml2svg` in the root" in those documents means the earlier version, which used QuickJS.
