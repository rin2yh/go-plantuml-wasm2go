package stdlib

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestScript(t *testing.T) {
	fsys := fstest.MapFS{
		"MyLib/README.md":             {Data: []byte("---\r\nname: MyLib\nsource: https://example.com/a\n---\nversion: ignored\n")},
		"MyLib/Sub/File.puml":         {Data: []byte("@startuml\r\n' comment\n/' block\nstill '/\n/' one line '/\n  A -> B : \"</x>\"\n\nC\\D\n@enduml\n")},
		"MyLib/Data.json":             {Data: []byte("{ \"a\": 1 }\n")},
		"MyLib/_private_/hidden.puml": {Data: []byte("hidden")},
		"MyLib/_examples_/e.puml":     {Data: []byte("example")},
		"MyLib/image.png":             {Data: []byte("png")},
	}
	got, err := Script(fsys, "mylib")
	if err != nil {
		t.Fatal(err)
	}
	want := `(globalThis.PLANTUML_STDLIB_INFO ??= {})["mylib"] = {"name":"MyLib","source":"https://example.com/a"};
(globalThis.PLANTUML_STDLIB_JSON ??= {})["mylib"] = {"data":{"a":1}};
(globalThis.PLANTUML_STDLIB ??= {})["mylib"] = {"_examples_/e":["example"],"sub/file":["  A -\u003e B : \"\u003c/x\u003e\"","","C\\D"]};
`
	if string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestScriptByteOrderMark(t *testing.T) {
	const bom = "\ufeff"
	marked, err := Script(fstest.MapFS{
		"lib/README.md": {Data: []byte(bom + "---\nlink: other\n---\n")},
		"lib/x.puml":    {Data: []byte(bom + "@startuml\nA -> B\n@enduml\n")},
		"lib/d.json":    {Data: []byte(bom + "{}")},
	}, "lib")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Script(fstest.MapFS{
		"lib/README.md": {Data: []byte("---\nlink: other\n---\n")},
		"lib/x.puml":    {Data: []byte("A -> B\n")},
		"lib/d.json":    {Data: []byte("{}")},
	}, "lib")
	if err != nil {
		t.Fatal(err)
	}
	if string(marked) != string(plain) {
		t.Errorf("got\n%s\nwant\n%s", marked, plain)
	}
}

func TestScriptErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"lib/x.puml":      {Data: []byte("x")},
		"broken/bad.json": {Data: []byte("alert(1)")},
	}
	for _, name := range []string{"nosuchlib", "", ".", "..", "../lib", "lib/x", `lib\x`} {
		if _, err := Script(fsys, name); !errors.Is(err, ErrUnknown) {
			t.Errorf("Script(%q): err = %v, want ErrUnknown", name, err)
		}
	}
	if _, err := Script(os.DirFS(filepath.Join(t.TempDir(), "missing")), "lib"); err == nil || errors.Is(err, ErrUnknown) {
		t.Errorf("missing root: err = %v, want another error than ErrUnknown", err)
	}
	if _, err := Script(fsys, "broken"); err == nil || !strings.Contains(err.Error(), "bad.json") {
		t.Errorf("err = %v, want one that names bad.json", err)
	}
}
