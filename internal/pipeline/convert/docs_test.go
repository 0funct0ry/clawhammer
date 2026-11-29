package convert

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
)

var fence = regexp.MustCompile("(?s)```(yaml|toml) title=\"([^\"]+)\"\n(.*?)```")

// Every Pipeline example in the docs (a fenced block with a `title=".clawhammer/…"`) must validate without
// errors, and the YAML and TOML examples of a page must pair up and decode to the same model (SPEC §22).
func TestDocsExamplesValidAndPaired(t *testing.T) {
	pages, _ := filepath.Glob("../../../docs/src/content/docs/pipelines/*.mdx")
	if len(pages) == 0 {
		t.Fatal("no docs pages found")
	}
	total := 0
	for _, page := range pages {
		b, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		var yamls, tomls []string
		var yamlNames, tomlNames []string
		for _, m := range fence.FindAllStringSubmatch(string(b), -1) {
			lang, title, body := m[1], m[2], m[3]
			if !strings.HasPrefix(title, ".clawhammer/") {
				continue
			}
			total++
			r := validate.Files([]validate.File{{Path: title, Content: body}})[0]
			if len(r.Errors) != 0 {
				t.Errorf("%s: example %s: %+v", filepath.Base(page), title, r.Errors)
			}
			if lang == "yaml" {
				yamls, yamlNames = append(yamls, body), append(yamlNames, title)
			} else {
				tomls, tomlNames = append(tomls, body), append(tomlNames, title)
			}
		}
		if len(yamls) != len(tomls) {
			t.Errorf("%s: %d YAML examples but %d TOML examples; every example is shown in both", filepath.Base(page), len(yamls), len(tomls))
			continue
		}
		for i := range yamls {
			y, tm := parse.Parse(yamlNames[i], []byte(yamls[i])), parse.Parse(tomlNames[i], []byte(tomls[i]))
			if !Equal(y, tm) {
				t.Errorf("%s: YAML and TOML example %d differ", filepath.Base(page), i+1)
			}
		}
	}
	if total < 8 {
		t.Fatalf("only %d examples found", total)
	}
}
