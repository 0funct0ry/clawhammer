package convert

import (
	"fmt"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
)

// Notice is printed on stderr: comments and anchors are lost.
const Notice = "note: comments and YAML anchors are not preserved; the converted file is equivalent on the model, not byte for byte."

// Render renders a model in the given format ("yaml" or "toml").
func Render(p *model.Pipeline, to string) (string, error) {
	t, err := toTree(p)
	if err != nil {
		return "", err
	}
	switch to {
	case "yaml", "yml":
		return YAML(t), nil
	case "toml":
		return TOML(t), nil
	}
	return "", fmt.Errorf("unknown format %q (use yaml or toml)", to)
}

// File validates a Pipeline file and converts it. Invalid input is refused:
// the diagnostics are returned with a nil output.
func File(name, content, to string) (string, []*validate.Result, error) {
	rs := validate.Files([]validate.File{{Path: name, Content: content}})
	if validate.HasErrors(rs) {
		return "", rs, nil
	}
	out, err := Render(rs[0].Pipeline, to)
	return out, rs, err
}

// Equal compares two models by canonical JSON.
func Equal(a, b *parse.Result) bool {
	x, _ := Render(a.Pipeline, "yaml")
	y, _ := Render(b.Pipeline, "yaml")
	return x == y
}
