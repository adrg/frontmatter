package frontmatter_test

import (
	"strings"
	"testing"

	"github.com/adrg/frontmatter"
)

func TestByteOrderMark(t *testing.T) {
	const bom = "\xef\xbb\xbf"

	tests := map[string]string{
		"yaml":        "---\nname: frontmatter\n---\nrest",
		"toml":        "+++\nname = \"frontmatter\"\n+++\nrest",
		"json":        ";;;\n{\"name\": \"frontmatter\"}\n;;;\nrest",
		"json object": "{\n  \"name\": \"frontmatter\"\n}\n\nrest",
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			var m struct {
				Name string `yaml:"name" toml:"name" json:"name"`
			}

			rest, err := frontmatter.MustParse(strings.NewReader(bom+doc), &m)
			if err != nil {
				t.Fatal(err)
			}
			if m.Name != "frontmatter" {
				t.Errorf("unexpected name: %q", m.Name)
			}
			if string(rest) != "rest" {
				t.Errorf("unexpected rest: %q", rest)
			}
		})
	}

	// Input without front matter is returned unchanged, BOM included.
	in := bom + "no front matter\n"
	rest, err := frontmatter.Parse(strings.NewReader(in), &struct{}{})
	if err != nil || string(rest) != in {
		t.Errorf("unexpected result: %q, %v", rest, err)
	}
}
