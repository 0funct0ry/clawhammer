package sshd

import "testing"

func TestParseExec(t *testing.T) {
	ok := []struct{ in, verb, arg string }{
		{"git-upload-pack '/daniel/atlas.git'", "git-upload-pack", "/daniel/atlas.git"},
		{"git-receive-pack 'daniel/atlas'", "git-receive-pack", "daniel/atlas"},
		{`git-upload-archive "/d/a.git"`, "git-upload-archive", "/d/a.git"},
		{"git-upload-pack /d/a.git", "git-upload-pack", "/d/a.git"},
		{"clawhammer whoami", "whoami", ""},
	}
	for _, c := range ok {
		v, a, err := parseExec(c.in)
		if err != nil || v != c.verb || a != c.arg {
			t.Errorf("%q: %q %q %v", c.in, v, a, err)
		}
	}
	bad := []string{
		"", "ls", "sh -c id", "git-upload-pack", "git-upload-pack 'a' 'b'",
		"git-upload-pack 'a'; rm -rf /", "git-upload-pack $(id)", "git-upload-pack `id`",
		"git-upload-pack 'a\nb'", "git-upload-pack 'unterminated", "git-receive-pack a|b",
		"clawhammer whoami extra", "clawhammer", "clawhammer serve", "git upload-pack 'a'",
		"git-upload-pack a\\ b", "git-upload-pack ~/x",
	}
	for _, in := range bad {
		if v, a, err := parseExec(in); err == nil {
			t.Errorf("%q must be refused, got %q %q", in, v, a)
		}
	}
}

func TestRepoPath(t *testing.T) {
	for in, want := range map[string]string{"/daniel/atlas.git": "daniel/atlas", "daniel/atlas": "daniel/atlas", "/daniel/atlas/": "daniel/atlas"} {
		o, n, ok := repoPath(in)
		if !ok || o+"/"+n != want {
			t.Errorf("%q: %q %q %v", in, o, n, ok)
		}
	}
	for _, in := range []string{"", "/", "/a", "/a/b/c", "/../x", "/a/..", "//a", "/a//b", `/a\b/c`, "/a/b:c"} {
		if _, _, ok := repoPath(in); ok {
			t.Errorf("%q must be refused", in)
		}
	}
}
