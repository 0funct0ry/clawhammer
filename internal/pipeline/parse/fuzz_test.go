package parse

import "testing"

func FuzzYAMLDecode(f *testing.F) {
	for _, s := range []string{"version: 1\non:\n  push: {}\n", "a: &x [1]\nb: *x\n", "<<: {a: 1}", "x: !!str 1", "---\n---\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { Parse("a.yaml", []byte(s)) })
}

func FuzzTOMLDecode(f *testing.F) {
	for _, s := range []string{"version = 1\n[jobs.a]\n[[jobs.a.steps]]\nrun = 'x'\n", "a = {b = [1, {c = 2}]}", "[a]\n[a]\n", "[[a]]\n[a.b]\n"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { Parse("a.toml", []byte(s)) })
}
