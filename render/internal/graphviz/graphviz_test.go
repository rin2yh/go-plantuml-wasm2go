package graphviz

import (
	"strings"
	"testing"
)

func TestSVG(t *testing.T) {
	g := New()
	defer g.Close()
	for range 3 {
		svg, err := g.SVG([]byte("digraph { a -> b }"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(svg), "<title>a&#45;&gt;b</title>") {
			t.Fatalf("no edge in the SVG:\n%s", svg)
		}
	}
}

func TestSVGReportsSyntaxErrors(t *testing.T) {
	g := New()
	defer g.Close()
	if _, err := g.SVG([]byte("digraph {")); err == nil || !strings.Contains(err.Error(), "syntax error") {
		t.Fatalf("err = %v, want a syntax error", err)
	}
	if _, err := g.SVG([]byte("digraph { a }")); err != nil {
		t.Fatalf("render after an error: %v", err)
	}
}
