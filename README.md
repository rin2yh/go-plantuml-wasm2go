# go-plantuml-wasm2go

English | [日本語](README.ja.md)

A Go library that renders PlantUML diagrams to SVG.
It is PlantUML itself, translated to Go, and runs without Java, Graphviz or cgo. This is not an official PlantUML project.

## Usage

### Library

Requires Go 1.26 or later.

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

- A `Renderer` can be reused, and called from several goroutines at once.
- `Render` draws the first diagram in the source.
- A syntax error in the diagram comes back as an SVG that shows the error, not as an `error`.

### Reading files

For diagrams that read local files, for example with `!include`, pass the folder they may read and the folder that relative paths start from. Without this option, diagrams cannot read files.

```go
// Diagrams see only what is in docs. Relative paths start from docs/diagrams
r, err := puml.New(puml.WithFiles("docs", "diagrams"))
```

The PlantUML standard library (C4, AWS and so on) and the themes are built in, and work without `WithFiles`.

### Command

Reads a diagram from standard input and writes SVG to standard output.

```sh
go install github.com/rin2yh/go-plantuml-wasm2go/cmd/puml2svg@latest
puml2svg < diagram.puml > diagram.svg
```

## Compatibility and limitations

Based on PlantUML 1.2026.11beta1. Of the diagrams in PlantUML's own regression tests whose SVG can be compared, about 99% match the expected output.

- Diagrams inside diagrams (`{{ }}`) and sudoku are not drawn.
- Greek letters inside `\text{}` in formulas are shown in a font of the viewer's system.
- `!include` of a URL does not work.
- Class diagrams and similar ones are laid out by Smetana, which is built into PlantUML, not by Graphviz.
- Very large diagrams fail with an error. Sequence diagrams of up to 3,000 messages have been confirmed to work.
- A render in progress cannot be cancelled.

The first build takes 1 to 2 minutes, and adds about 60MB to the binary.

## License

MIT License. The generated code contains PlantUML (MIT), Smetana, a Java port of Graphviz (EPL 1.0), TeaVM (Apache 2.0) and others, each under its own license. See [NOTICE](NOTICE) for the list and the full texts.

Like the official MIT variant, this library embeds all themes and the whole standard library as data. Some of these are under the GPL (the theme `sunlust` and the library AdaML), some are icons under CC BY-ND 2.0, which does not allow changes (awslib and ibm), and some state no license. Company logos and icons may also be trademarks of their owners.

When you distribute a program that includes this library, include `NOTICE` with it.

## Development

See [docs/development.md](docs/development.md).
