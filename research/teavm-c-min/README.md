# teavm-c-min

A smaller version of [teavm-c](../teavm-c). It takes only the SVG output from the MIT-licensed variant of PlantUML and translates it to C, wasm and Go, in that order.
It was made to find out whether the result is small enough to include in pumlv.

```sh
./build.sh
./plantuml-svg < diagram.puml > diagram.svg
```

It needs the same tools as `teavm-c`. The build took about 4 minutes on 2 cores.

## Results (2026-12-29, linux/amd64, PlantUML fea90fc)

| | `puml2svg` in the root | teavm-c | teavm-c-min |
|---|---:|---:|---:|
| Binary | 15.4MB | 83.9MB | 41.7MB |
| Generated Go code | about 24MB | about 140MB | about 74MB |
| seq.puml | 95ms | about 55ms | about 47ms |
| class.puml | 98ms | about 67ms | about 53ms |
| large-er.puml (699 lines) | 3.3 s | about 0.2 s | about 0.22 s |

The times of `puml2svg` in the root are from the second run on. Those of the other two include starting the program each time. Without the emoji too, the binary was 38.7MB.

Comparison with the expected files of PlantUML's regression tests (`python3 build/vega.py work/plantuml ./plantuml-svg`):

| Pass | Fail | No expected file | Not compared |
|---:|---:|---:|---:|
| 1235 | 349 | 1 | 429 |

The failures:

| Count | Reason |
|---:|---|
| 211 | Formulas. Removed by `build/cut.py`. The original text is shown as it is |
| 109 | The standard library. Not bundled |
| 15 | Diagrams inside diagrams (`{{ }}`). Their contents are not drawn |
| 13 | Reading files by relative path, and `!import` of a zip. The entry point does not tell PlantUML where the diagram is |
| 1 | Sudoku. Not part of the MIT variant |

## Findings

- The sources of the MIT variant can be made with the `sjpp.jar` that comes with PlantUML, by specifying `__MIT__`. This already removes ELK and others.
- In the C output of TeaVM, `System.err` is mixed into standard output. The output of `!log` and the like would come before the SVG, so `RenderSvg.java` redirects it.

## Not checked

- The size when included in pumlv.
- Whether it works on platforms other than linux/amd64.
