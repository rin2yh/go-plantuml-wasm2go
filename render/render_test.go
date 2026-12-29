package render

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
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
		"escaping":     {"@startuml\nA -> B : a < b & c\n@enduml", []string{"a &lt; b &amp; c"}},
		"state":        {"@startuml\n[*] --> Idle\nIdle --> [*]\n@enduml", []string{"Idle"}},
		"activity":     {"@startuml\nstart\n:Work;\nstop\n@enduml", []string{"Work"}},
		"component":    {"@startuml\n[Web] --> [API]\n@enduml", []string{"Web", "API"}},
		"mindmap":      {"@startmindmap\n* Root\n** Child\n@endmindmap", []string{"Root", "Child"}},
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
