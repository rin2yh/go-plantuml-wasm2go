# teavm-c

An experiment that translates PlantUML itself (Java) to C, wasm and Go, in that order. It does not go through JavaScript.

```mermaid
flowchart LR
  java["Java"] -->|TeaVM| c["C"] -->|zig cc| wasm["wasm"] -->|wasm2go| go["Go"]
```

The translation from Java to C uses the experimental support in PlantUML (`src/teavm-c`).

```sh
pip install ziglang
go install github.com/goccy/wasm2go/cmd/wasm2go@72c98d6
./build.sh
./plantuml -tsvg diagram.puml
```

It also needs JDK 17 or later, `gcc`, `git` and `python3`. The build took 7 to 8 minutes on 2 cores.

## Results (2026-12-29, linux/amd64, PlantUML fea90fc)

PlantUML's regression tests, run with PlantUML's own script (`tools/vega-engines/run_vega_c.py --no-png`) and expected files:

| Pass | Fail | Not compared |
|---:|---:|---:|
| 1624 | 1 | 389 |

The one failure is marked `allow-failure` in PlantUML.

| Diagram | Library in the root (QuickJS, from the second run on) | This approach (started each time) |
|---|---:|---:|
| seq.puml | 95ms | about 55ms |
| class.puml | 98ms | about 67ms |
| large-er.puml (699 lines) | 3.3 s | about 0.2 s |

| | `puml2svg` in the root | This approach |
|---|---:|---:|
| Binary | 15.4MB | 83.9MB |
| Generated Go code | about 24MB | about 140MB |

With `-Os`, and without the bundled files other than themes, icons and sprites (such as the standard library), it was 64.0MB.

## Findings

- PlantUML's C build already includes the standard library (C4, AWS and so on), the themes and the emoji.
- Layout is done by Smetana, which is built into PlantUML, not by Graphviz.
- TeaVM 0.17.1 gets the size of the elements wrong in `clone` of an array, which truncates `double[]` on 32 bits (fixed in the development version of TeaVM). `build/patch.py` corrects this. Before that, 941 tests failed.
- The `setjmp` used for exceptions gets through wasm2go when it is replaced with the exception handling of wasm.

## Open issues

- Size. About a quarter of the generated C is ELK, for `!pragma layout elk`, and its dependencies. An entry point for SVG output only would also allow removing PDF, formulas and so on.
- License. PlantUML has the settings for the C build only in the GPL variant. To include it in pumlv, which is MIT, it has to be generated from the sources of the MIT variant.
