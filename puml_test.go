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
	"testing/fstest"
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
		"escaping":     {"@startuml\nA -> B : a < b & c\n@enduml", []string{"a &lt; b &amp; c"}},
		"state":        {"@startuml\n[*] --> Idle\nIdle --> [*]\n@enduml", []string{"Idle"}},
		"activity":     {"@startuml\nstart\n:Work;\nstop\n@enduml", []string{"Work"}},
		"component":    {"@startuml\n[Web] --> [API]\n@enduml", []string{"Web", "API"}},
		"mindmap":      {"@startmindmap\n* Root\n** Child\n@endmindmap", []string{"Root", "Child"}},
		"theme":        {"@startuml\n!theme amiga\nA -> B\n@enduml", []string{"#0B58A8"}},
		"unknown lib":  {"@startuml\n!include <nosuchlib/x>\nA -> B\n@enduml", nil},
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

// The sizes are those of the official engine with Graphviz in Chrome, with
// Liberation Sans as the font.
func TestRenderUsesGraphviz(t *testing.T) {
	r := newRenderer(t)
	for name, size := range map[string]string{
		"class.puml":    `width="315" height="392"`,
		"large-er.puml": `width="4553" height="2758"`,
	} {
		svg, err := r.Render(example(t, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg[:200]), size) {
			t.Errorf("%s: want %s in %s", name, size, svg[:200])
		}
	}
}

func files(m map[string]string) fs.FS {
	fsys := fstest.MapFS{}
	for name, text := range m {
		fsys[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return fsys
}

func TestRenderFS(t *testing.T) {
	r := newRenderer(t)
	fsys := files(map[string]string{
		"secret.puml":                     "participant Secret",
		"docs/greeting.puml":              "participant Greeting",
		"docs/bom.puml":                   "\ufeff@startuml\nparticipant こんにちは\n@enduml",
		"docs/binary.puml":                "participant Binary\x00",
		"docs/counter.puml":               "!$n = $n + 1",
		"docs/common/nested.puml":         "!include ../parts/leaf.puml\nparticipant Nested",
		"docs/parts/leaf.puml":            "participant Leaf",
		"docs/subs.puml":                  "!startsub PART\nparticipant Inside\n!endsub\nparticipant Outside",
		"docs/two.puml":                   "@startuml(id=ONE)\nparticipant One\n@enduml\n@startuml(id=TWO)\nparticipant Two\n@enduml",
		"docs/themes/puml-theme-own.puml": "skinparam backgroundColor #FEDCBA\n!include greeting.puml",
	})
	const count = "\nparticipant \"count $n\" as C"
	const failed = "cannot include"
	tests := map[string]struct {
		dir, lines  string
		want, avoid []string
	}{
		"include":           {"docs", "!include greeting.puml", []string{"Greeting"}, []string{failed}},
		"from the root":     {".", "!include docs/greeting.puml", []string{"Greeting"}, []string{failed}},
		"parent directory":  {"docs/common", "!include ../greeting.puml", []string{"Greeting"}, []string{failed}},
		"nested":            {"docs", "!include common/nested.puml", []string{"Nested", "Leaf"}, []string{failed}},
		"byte order mark":   {"docs", "!include bom.puml", []string{"こんにちは"}, []string{failed}},
		"selector":          {"docs", "!include two.puml!TWO", []string{"Two"}, []string{failed, "One"}},
		"include twice":     {"docs", "!$n = 0\n!include counter.puml\n!include counter.puml" + count, []string{"count 1"}, nil},
		"include_many":      {"docs", "!$n = 0\n!include_many counter.puml\n!include_many counter.puml" + count, []string{"count 2"}, nil},
		"include_once":      {"docs", "!include_once greeting.puml\n!include_once greeting.puml", []string{"already been included"}, nil},
		"includesub":        {"docs", "!includesub subs.puml!PART", []string{"Inside"}, []string{failed, "Outside"}},
		"theme":             {"docs", "!theme own from themes", []string{"#FEDCBA", "Greeting"}, []string{failed}},
		"missing":           {"docs", "!include nosuch.puml", []string{"cannot include nosuch.puml"}, nil},
		"missing theme":     {"docs", "!theme nosuch from themes", []string{"Cannot load theme nosuch"}, nil},
		"directory":         {"docs", "!include common", []string{failed}, nil},
		"binary":            {"docs", "!include binary.puml", []string{failed}, nil},
		"outside":           {"docs", "!include ../../secret.puml", []string{failed}, []string{"participant Secret"}},
		"absolute":          {"docs", "!include /secret.puml", []string{failed}, []string{"participant Secret"}},
		"standard library":  {"docs", "!include <nosuchlib/x>", []string{failed}, nil},
		"nothing to read":   {"docs", "", []string{"Alice"}, nil},
		"missing directory": {"nosuch", "!include greeting.puml", []string{failed}, nil},
	}
	const plain = "@startuml\nAlice -> Bob\n@enduml"
	want, err := r.Render(plain)
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			svg, err := r.RenderFS("@startuml\n"+tt.lines+"\nAlice -> Bob\n@enduml", fsys, tt.dir)
			if err != nil {
				t.Fatal(err)
			}
			checkSVG(t, svg)
			for _, w := range tt.want {
				if !strings.Contains(string(svg), w) {
					t.Errorf("SVG does not contain %q", w)
				}
			}
			for _, a := range tt.avoid {
				if strings.Contains(string(svg), a) {
					t.Errorf("SVG contains %q", a)
				}
			}
			// Neither the files nor a failure may affect the next diagram.
			if got, err := r.Render(plain); err != nil {
				t.Fatal(err)
			} else if string(got) != string(want) {
				t.Error("the plain diagram changed")
			}
		})
	}
}

// The files of one call must be out of reach of the next, and be read anew.
func TestRenderFSForgetsFiles(t *testing.T) {
	r := newRenderer(t)
	const source = "@startuml\n!include a.puml\nAlice -> Bob\n@enduml"
	for _, name := range []string{"First", "Second"} {
		svg, err := r.RenderFS(source, files(map[string]string{"a.puml": "participant " + name}), ".")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg), name) {
			t.Errorf("SVG does not contain %q", name)
		}
	}
	svg, err := r.Render(source)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "cannot include a.puml") {
		t.Error("Render included a file")
	}
}

func TestRenderFSRoot(t *testing.T) {
	r := newRenderer(t)
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"secret.puml": "participant Secret", "docs/a.puml": "participant Allowed"} {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(filepath.Join(tmp, "docs"))
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	svg, err := r.RenderFS("@startuml\n!include a.puml\nAlice -> Bob\n@enduml", root.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "Allowed") {
		t.Error("the file was not included")
	}
	if err := os.Symlink(filepath.Join("..", "secret.puml"), filepath.Join(tmp, "docs", "link.puml")); err != nil {
		t.Skip(err) // Windows may forbid symbolic links
	}
	svg, err = r.RenderFS("@startuml\n!include link.puml\nAlice -> Bob\n@enduml", root.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "cannot include link.puml") {
		t.Error("a symbolic link led out of the root")
	}
}

func TestRenderFSInvalidDir(t *testing.T) {
	r := newRenderer(t)
	for _, dir := range []string{"", "..", "/docs", "docs/"} {
		if _, err := r.RenderFS("@startuml\n@enduml", files(nil), dir); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("dir %q: err = %v, want fs.ErrInvalid", dir, err)
		}
	}
}

// A diagram that fails, or that waits for a script, must not affect the next one.
func TestRenderAfterOtherDiagrams(t *testing.T) {
	r := newRenderer(t)
	const plain = "@startuml\nA -> B\n@enduml"
	want, err := r.Render(plain)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Render("@startpacket\n0-0: a\n8-4: b\n@endpacket"); err == nil {
		t.Log("the packet diagram did not fail")
	}
	for _, source := range []string{
		"@startuml\n!theme amiga\nA -> B\n@enduml",
		"@startuml\n!theme nosuchtheme\nA -> B\n@enduml",
		"@startuml\n!theme sunlust\nA -> B\n@enduml", // left out by build.sh
		"@startuml\n!include <nosuchlib/x>\n@enduml",
	} {
		if _, err := r.Render(source); err != nil {
			t.Errorf("%q: %v", source, err)
		}
		got, err := r.Render(plain)
		if err != nil {
			t.Fatalf("after %q: %v", source, err)
		}
		if string(got) != string(want) {
			t.Errorf("after %q: the plain diagram changed", source)
		}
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

func TestRenderAfterCrash(t *testing.T) {
	r := newRenderer(t)
	r.release() // what Render does when the engine crashes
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
			b.ReportMetric(float64(len(r.mod.Memory()))/(1<<20), "engine-MiB")
		})
	}
}

func BenchmarkNew(b *testing.B) {
	for b.Loop() {
		r, err := New()
		if err != nil {
			b.Fatal(err)
		}
		r.Close()
	}
}
