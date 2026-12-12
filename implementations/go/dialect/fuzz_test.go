//go:build fuzz

package dialect

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gsl "github.com/dnnrly/gsl-lang/implementations/go"
)

func FuzzLoadDialect(f *testing.F) {
	f.Add(`
id: example
version: "1"
nodes:
  rules:
    - name: Service
      match: 'kind == "service"'
      attributes:
        type: object
        required: [name]
sets:
  policy:
    allow_undefined: false
    require_all: false
    allow_empty: false
  definitions:
    critical:
      attributes:
        type: object
`)
	f.Add("id: empty\nversion: \"1\"\n")
	f.Add("")
	f.Add("not: [a, mapping\n")
	f.Add("id: refs\nversion: '1'\nnodes:\n  rules:\n  - match: 'kind exists'\n    attributes:\n      $ref: 'https://example.com/x.json'\n")

	root := filepath.Join("..", "..", "..", "tests", "conformance", "dialects")
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "dialect.yaml" {
			return nil
		}
		if data, err := os.ReadFile(path); err == nil {
			f.Add(string(data))
		}
		return nil
	})
	if data, err := os.ReadFile(filepath.Join("testdata", "software-architecture.dialect.yaml")); err == nil {
		f.Add(string(data))
	}

	f.Fuzz(func(t *testing.T, doc string) {
		d, err := Load(strings.NewReader(doc))
		if err != nil {
			return
		}
		graph, perr := gsl.Parse(strings.NewReader("node a [kind=\"service\", name=\"A\"]\na->b @alpha\nset alpha\n"))
		if perr != nil && perr.HasError() {
			t.Fatalf("fixed fuzz graph failed to parse: %v", perr)
		}
		_, _ = d.Validate(graph)
		_, _ = d.Match(graph)
	})
}
