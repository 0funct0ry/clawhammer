package convert

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
)

func fixture(t *testing.T, name string) string {
	b, err := os.ReadFile("../parse/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustParse(t *testing.T, name, src string) *parse.Result {
	t.Helper()
	r := parse.Parse(name, []byte(src))
	if len(r.Diags) != 0 {
		t.Fatalf("%s: %+v\n%s", name, r.Diags, src)
	}
	return r
}

func TestSpecExamplesRoundTrip(t *testing.T) {
	for _, stem := range []string{"ci", "release"} {
		orig := mustParse(t, stem+".yaml", fixture(t, stem+".yaml"))
		for _, to := range []string{"yaml", "toml"} {
			out, err := Render(orig.Pipeline, to)
			if err != nil {
				t.Fatal(err)
			}
			back := mustParse(t, "x."+to, out)
			if !Equal(orig, back) {
				t.Fatalf("%s -> %s differs:\n%s", stem, to, out)
			}
		}
		// toml source too
		tm := mustParse(t, stem+".toml", fixture(t, stem+".toml"))
		out, _ := Render(tm.Pipeline, "yaml")
		if !Equal(orig, mustParse(t, "x.yaml", out)) {
			t.Fatal(stem, "toml->yaml")
		}
	}
}

func TestIdempotent(t *testing.T) {
	for _, f := range []string{"ci.yaml", "release.toml"} {
		r := mustParse(t, f, fixture(t, f))
		a, _ := Render(r.Pipeline, "toml")
		b, _ := Render(mustParse(t, "a.toml", a).Pipeline, "yaml")
		c, _ := Render(mustParse(t, "b.yaml", b).Pipeline, "toml")
		if a != c {
			t.Fatalf("not idempotent:\n%s\n---\n%s", a, c)
		}
		y1, _ := Render(r.Pipeline, "yaml")
		y2, _ := Render(mustParse(t, "y.yaml", y1).Pipeline, "yaml")
		if y1 != y2 {
			t.Fatal("yaml not idempotent")
		}
	}
}

func TestFileRefusesInvalid(t *testing.T) {
	out, rs, err := File("p.yaml", "version: 1\nbogus: 1\n", "toml")
	if err != nil || out != "" || len(rs[0].Errors) == 0 {
		t.Fatal(out, rs, err)
	}
	out, _, _ = File("p.yaml", "version: 1\njobs:\n  a:\n    steps:\n      - run: x\n", "toml")
	if !strings.Contains(out, "[[jobs.a.steps]]") || strings.Contains(out, "\n[jobs]\n") {
		t.Fatal(out)
	}
}

var words = []string{"a", "b-c", "x y", "it's", `q"uote`, `back\slash`, "multi\nline\n", "tab\there", "é", "123", "true", "null", "yes", "- dash", "#hash", "a: b", "${ git.sha }", "", " lead", "trail ", "{x}", "[y]", "*", "&", "!", "%", "@a", "`b"}

func rs(r *rand.Rand) string { return words[r.Intn(len(words))] }

func randModel(r *rand.Rand) *model.Pipeline {
	p := &model.Pipeline{Version: 1}
	if r.Intn(2) == 0 {
		p.Name = model.Expr(rs(r))
	}
	for i := 0; i < r.Intn(3); i++ {
		p.Env = append(p.Env, model.Entry[model.Expr]{Key: fmt.Sprintf("K%d", i), Value: model.Expr(rs(r))})
	}
	if r.Intn(2) == 0 {
		p.On = &model.Triggers{}
		if r.Intn(2) == 0 {
			p.On.Push = &model.PushTrigger{Branches: []string{rs(r), "main"}}
		}
		if r.Intn(2) == 0 {
			p.On.Manual = &model.ManualTrigger{Inputs: model.OrderedMap[model.Input]{{Key: "n", Value: model.Input{Type: "number", Default: int64(3)}}, {Key: "f", Value: model.Input{Type: "number", Default: 1.5}}}}
		}
	}
	for i := 0; i < 1+r.Intn(3); i++ {
		j := model.Job{}
		for s := 0; s < 1+r.Intn(3); s++ {
			j.Steps = append(j.Steps, model.Step{Run: model.Expr(rs(r) + "x"), Name: model.Expr(rs(r))})
		}
		if r.Intn(2) == 0 {
			j.Matrix = &model.Matrix{Axes: model.OrderedMap[[]any]{{Key: "go", Value: []any{"1.22", int64(2), 2.5, true}}}}
			if r.Intn(2) == 0 {
				j.Matrix.Include = []model.OrderedMap[any]{{{Key: "extra", Value: "x"}}}
			}
		}
		if r.Intn(2) == 0 {
			j.Env = model.OrderedMap[model.Expr]{{Key: "A", Value: model.Expr(rs(r))}}
		}
		if r.Intn(3) == 0 {
			j.Services = model.OrderedMap[model.Service]{{Key: "db", Value: model.Service{Image: "pg", Env: model.OrderedMap[model.Expr]{{Key: "P", Value: "x"}}, Ports: []int{5432}}}}
		}
		if r.Intn(3) == 0 {
			j.Retry = 2
			j.Checkout = &model.Checkout{Depth: new(int)}
		}
		p.Jobs = append(p.Jobs, model.Entry[model.Job]{Key: fmt.Sprintf("job%d", i), Value: j})
	}
	return p
}

func TestRoundTripProperty(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 300; i++ {
		p := randModel(r)
		base, err := Render(p, "yaml")
		if err != nil {
			t.Fatal(err)
		}
		for _, to := range []string{"yaml", "toml"} {
			out, _ := Render(p, to)
			res := parse.Parse("x."+to, []byte(out))
			if len(res.Diags) != 0 {
				t.Fatalf("iter %d %s: %+v\n%s", i, to, res.Diags, out)
			}
			got, _ := Render(res.Pipeline, "yaml")
			if got != base {
				t.Fatalf("iter %d %s: model changed\n%s\n--- got\n%s\n--- text\n%s", i, to, base, got, out)
			}
		}
	}
}
