package puml

import (
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newRenderer(t testing.TB) *Renderer {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	return r
}

func example(t testing.TB, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func checkSVG(t *testing.T, svg []byte) {
	t.Helper()
	if !strings.HasPrefix(string(svg), "<svg ") {
		t.Fatalf("not an SVG: %.80s", svg)
	}
	d := xml.NewDecoder(strings.NewReader(string(svg)))
	for {
		if _, err := d.Token(); errors.Is(err, io.EOF) {
			return
		} else if err != nil {
			t.Fatalf("invalid XML: %v", err)
		}
	}
}

func TestRender(t *testing.T) {
	r := newRenderer(t)
	tests := map[string]struct {
		source string
		want   []string
	}{
		"sequence":     {example(t, "seq.puml"), nil},
		"class":        {example(t, "class.puml"), nil},
		"large er":     {example(t, "large-er.puml"), nil},
		"japanese":     {"@startuml\nAlice -> Bob : こんにちは\n@enduml", []string{"こんにちは"}},
		"BOM":          {"\ufeff@startuml\nAlice -> Bob : hello\n@enduml", []string{">Alice<", ">hello<"}},
		"escaping":     {"@startuml\nA -> B : a < b & c\n@enduml", []string{"a &lt; b &amp; c"}},
		"state":        {"@startuml\n[*] --> Idle\nIdle --> [*]\n@enduml", []string{"Idle"}},
		"activity":     {"@startuml\nstart\n:Work;\nstop\n@enduml", []string{"Work"}},
		"component":    {"@startuml\n[Web] --> [API]\n@enduml", []string{"Web", "API"}},
		"mindmap":      {"@startmindmap\n* Root\n** Child\n@endmindmap", []string{"Root", "Child"}},
		"theme":        {"@startuml\n!theme amiga\nA -> B\n@enduml", []string{"#0B58A8"}},
		"unknown lib":  {"@startuml\n!include <nosuchlib/x>\nA -> B\n@enduml", nil},
		"C4":           {"@startuml\n!include <C4/C4_Context>\nPerson(ann, \"Ann\")\n@enduml", []string{">Ann<"}},
		"math":         {"@startuml\nA -> B : <math>sum_(i=1)^n i</math>\n@enduml", []string{"<path"}},
		"latex":        {"@startlatex\n\\frac{a}{b}\n@endlatex", []string{"<path"}},
		"archimate":    {"@startuml\n!include <archimate/Archimate>\nBusiness_Actor(ann, \"Ann\")\n@enduml", []string{">Ann<"}},
		"office":       {"@startuml\n!include <office/all>\nrectangle \"<$ip_gateway>\" as App\n@enduml", []string{"<image"}},
		"sunlust":      {"@startuml\n!theme sunlust\nA -> B\n@enduml", []string{"#FDF6E3"}},
		"emoji":        {"@startuml\nA -> B : <:1f600:>\n@enduml", []string{"#FFCC4D"}},
		"link":         {"@startuml\nclass A [[http://example.com]]\n@enduml", []string{`xmlns:xlink="http://www.w3.org/1999/xlink"`}},
		"sprite":       {"@startuml\nsprite $dot [4x4/16] {\n0FF0\nFFFF\nFFFF\n0FF0\n}\nA -> B : <$dot>\n@enduml", []string{"data:image/png;base64,iVBOR"}},
		"syntax error": {"@startuml\n!!broken!!\n@enduml", []string{"Syntax Error"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			svg, err := r.Render(tt.source)
			if err != nil {
				t.Fatal(err)
			}
			checkSVG(t, svg)
			for _, w := range tt.want {
				if !strings.Contains(string(svg), w) {
					t.Errorf("SVG does not contain %q", w)
				}
			}
		})
	}
}

// The sizes are those of PlantUML's own layout engine, Smetana.
func TestRenderSize(t *testing.T) {
	r := newRenderer(t)
	for name, size := range map[string]string{
		"class.puml":    `width="295px" height="367px"`,
		"large-er.puml": `width="4146px" height="2847px"`,
	} {
		svg, err := r.Render(example(t, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg[:min(len(svg), 400)]), size) {
			t.Errorf("%s: want %s in %.400s", name, size, svg)
		}
	}
}

func TestWithFiles(t *testing.T) {
	root := t.TempDir()
	for name, text := range map[string]string{
		"outside.puml":                  "participant Outside",
		"root/greeting.puml":            "participant AtRoot",
		"root/docs/greeting.puml":       "participant Greeting",
		"root/docs/common/nested.puml":  "!include ../parts/leaf.puml\nparticipant Nested",
		"root/docs/parts/leaf.puml":     "participant Leaf",
		"root/docs/subs.puml":           "!startsub PART\nparticipant Inside\n!endsub\nparticipant Rest",
		"root/docs/puml-theme-own.puml": "skinparam backgroundColor #FEDCBA",
		"root/docs/日本語.puml":            "participant こんにちは",
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := os.Symlink(filepath.Join("..", "..", "outside.puml"), filepath.Join(root, "root", "docs", "link.puml"))
	r, err := New(WithFiles(filepath.Join(root, "root"), "docs"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for line, want := range map[string]string{
		"!include greeting.puml":                               ">Greeting<",
		"!include ../greeting.puml":                            ">AtRoot<",
		"!include /docs/greeting.puml":                         ">Greeting<",
		"!include common/nested.puml":                          ">Leaf<",
		"!include 日本語.puml":                                    ">こんにちは<",
		"!includesub subs.puml!PART":                           ">Inside<",
		"!theme own from .":                                    "#FEDCBA",
		"!include missing.puml":                                "cannot include missing.puml",
		"!include ../../outside.puml":                          "cannot include ../../outside.puml",
		"!include " + filepath.ToSlash(root) + "/outside.puml": "cannot include",
		"!include link.puml":                                   "cannot include link.puml",
	} {
		t.Run(line, func(t *testing.T) {
			if line == "!include link.puml" && link != nil {
				t.Skip(link) // Windows may forbid symbolic links
			}
			svg, err := r.Render("@startuml\n" + line + "\nAlice -> Bob\n@enduml")
			if err != nil {
				t.Fatal(err)
			}
			checkSVG(t, svg)
			if !strings.Contains(string(svg), want) {
				t.Errorf("SVG does not contain %q", want)
			}
			if strings.Contains(string(svg), ">Outside<") {
				t.Error("a file outside the root was read")
			}
		})
	}
}

func TestRenderReadsNoFiles(t *testing.T) {
	r := newRenderer(t)
	for _, name := range []string{"testdata/seq.puml", "/etc/passwd"} {
		svg, err := r.Render("@startuml\n!include " + name + "\n@enduml")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg), "cannot include "+name) {
			t.Errorf("%s was included", name)
		}
	}
}

func TestWithFilesFolderChanges(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.Mkdir(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, name := range map[string]string{filepath.Join(docs, "a.puml"): "InDocs", filepath.Join(root, "a.puml"): "AtRoot"} {
		if err := os.WriteFile(file, []byte("participant "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	r, err := New(WithFiles(".", "docs"))
	if err != nil {
		t.Fatal(err)
	}
	const source = "@startuml\n!include a.puml\nAlice -> Bob\n@enduml"

	t.Chdir(t.TempDir())
	svg, err := r.Render(source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), ">InDocs<") {
		t.Error("a relative root moved with the working directory")
	}

	if err := os.Rename(docs, docs+"2"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Render(source); err == nil {
		t.Error("Render did not fail without the folder of the diagram")
	}
}

func TestWithFilesInvalid(t *testing.T) {
	root := t.TempDir()
	for _, opt := range []Option{WithFiles(filepath.Join(root, "nosuch"), "."), WithFiles(root, "nosuch"), WithFiles(root, ".."), WithFiles("testdata", "seq.puml"), WithFiles("", "."), WithFiles("", "")} {
		if _, err := New(opt); err == nil {
			t.Error("New did not fail")
		}
	}
}

func TestWithFilesErrors(t *testing.T) {
	root := t.TempDir()
	_, err := New(WithFiles(filepath.Join(root, "nosuch"), "."))
	if err == nil || !strings.HasPrefix(err.Error(), "puml: ") || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want one of puml that wraps fs.ErrNotExist", err)
	}
	_, err = New(WithFiles("testdata", "seq.puml"))
	if want := "puml: seq.puml is not a folder"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %s", err, want)
	}
}

// New fails when a relative root cannot be made absolute.
func TestWithFilesWithoutWorkingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := os.Remove(dir); err != nil {
		t.Skip(err) // Windows keeps the working directory
	}
	if _, err := os.Getwd(); err == nil {
		t.Skip("the working directory is known although it was removed")
	}
	_, err := New(WithFiles(".", "."))
	if err == nil || !strings.HasPrefix(err.Error(), "puml: ") {
		t.Errorf("err = %v, want an error of puml", err)
	}
}

func TestNewLeavesNoFileOpen(t *testing.T) {
	const fds = "/proc/self/fd"
	open := func() int {
		entries, err := os.ReadDir(fds)
		if err != nil {
			t.Skip(err) // only Linux lists them here
		}
		return len(entries)
	}
	root := t.TempDir()
	before := open()
	for range 8 {
		r, err := New(WithFiles(root, "."))
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
	}
	if after := open(); after != before {
		t.Errorf("%d files are open after New, %d before", after, before)
	}
}

func TestRenderIsRepeatable(t *testing.T) {
	r := newRenderer(t)
	src := example(t, "seq.puml")
	first, err := r.Render(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Render(example(t, "class.puml")); err != nil {
		t.Fatal(err)
	}
	again, err := r.Render(src)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(again) {
		t.Error("the same source rendered differently")
	}
}

func TestRenderConcurrently(t *testing.T) {
	r := newRenderer(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := r.Render("@startuml\nA -> B\n@enduml"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

// A crash of the engine is an error, and does not affect the next diagram.
func TestRenderAfterCrash(t *testing.T) {
	r := newRenderer(t)
	// This function calls itself until the engine has no memory left.
	_, err := r.Render("@startuml\n!function $f($x)\n!return $f($x + 1)\n!endfunction\nA -> B : $f(1)\n@enduml")
	if err == nil || !strings.HasPrefix(err.Error(), "puml: engine crashed") {
		t.Fatalf("err = %v, want a crash", err)
	}
	svg, err := r.Render("@startuml\nA -> B\n@enduml")
	if err != nil {
		t.Fatal(err)
	}
	checkSVG(t, svg)
}

func TestRenderAfterClose(t *testing.T) {
	r := newRenderer(t)
	r.Close()
	if _, err := r.Render("@startuml\n@enduml"); !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
	if want := "puml: renderer is closed"; ErrClosed.Error() != want {
		t.Errorf("ErrClosed = %q, want %q", ErrClosed, want)
	}
}

func BenchmarkRender(b *testing.B) {
	for _, name := range []string{"seq.puml", "class.puml", "large-er.puml"} {
		b.Run(name, func(b *testing.B) {
			r, src := newRenderer(b), example(b, name)
			if _, err := r.Render(src); err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if _, err := r.Render(src); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
