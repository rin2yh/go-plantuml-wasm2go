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

func newRenderer(t testing.TB, opts ...Option) *Renderer {
	t.Helper()
	r, err := New(opts...)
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
		"c4":           {"@startuml\n!include <C4/C4_Container>\nPerson(u, \"Alice\")\nContainer(w, \"Web\", \"Go\")\nRel(u, w, \"Uses\")\n@enduml", []string{"Alice", "[Go]", "Uses", "#08427B"}},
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

func TestWithStdlib(t *testing.T) {
	r := newRenderer(t, WithStdlib(fstest.MapFS{
		"MyLib/x.puml":   {Data: []byte("participant \"From MyLib\"")},
		"link/README.md": {Data: []byte("---\nlink: mylib\n---\n")},
		"c4/x.puml":      {Data: []byte("participant \"From my C4\"")},
	}))
	for source, want := range map[string]string{
		"@startuml\n!include <MyLib/x>\n@enduml":             "From MyLib",
		"@startuml\n!include <link/x>\n@enduml":              "From MyLib",
		"@startuml\n!include <C4/x>\n@enduml":                "From my C4",
		"@startuml\n!include <nosuchlib/x>\nA -> B\n@enduml": "nosuchlib",
	} {
		svg, err := r.Render(source)
		if err != nil {
			t.Fatal(err)
		}
		checkSVG(t, svg)
		if !strings.Contains(string(svg), want) {
			t.Errorf("%q: SVG does not contain %q", source, want)
		}
	}
}

// A library that cannot be read is an error, not a picture or the bundled C4,
// and does not affect diagrams that do not use it.
func TestWithStdlibUnreadable(t *testing.T) {
	missing := fstest.MapFS{"C4/C4_Context.puml": {Mode: fs.ModeSymlink, Data: []byte("nosuchfile")}}
	broken := fstest.MapFS{"C4/data.json": {Data: []byte("{")}}
	for name, fsys := range map[string]fs.FS{
		"missing root": os.DirFS(filepath.Join(t.TempDir(), "missing")),
		"missing file": missing,
		"invalid JSON": broken,
	} {
		t.Run(name, func(t *testing.T) {
			r := newRenderer(t, WithStdlib(fsys))
			for range 2 {
				if _, err := r.Render("@startuml\n!include <C4/C4_Context>\nA -> B\n@enduml"); err == nil {
					t.Error("no error")
				}
			}
			if _, err := r.Render("@startuml\nA -> B\n@enduml"); err != nil {
				t.Error(err)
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
