package storage

import (
	"io"
	"path"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/filemode"
	"github.com/go-git/go-git/v6/plumbing/object"
)

// LangStat is the byte count of one language in a tree.
type LangStat struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

var langByExt = map[string]string{
	".go": "Go", ".ts": "TypeScript", ".tsx": "TypeScript", ".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript",
	".py": "Python", ".rb": "Ruby", ".rs": "Rust", ".java": "Java", ".kt": "Kotlin", ".swift": "Swift",
	".c": "C", ".h": "C", ".cc": "C++", ".cpp": "C++", ".hpp": "C++", ".cs": "C#", ".php": "PHP",
	".sh": "Shell", ".bash": "Shell", ".zsh": "Shell", ".sql": "SQL", ".html": "HTML", ".css": "CSS", ".scss": "SCSS",
	".md": "Markdown", ".yml": "YAML", ".yaml": "YAML", ".toml": "TOML", ".json": "JSON", ".lua": "Lua",
	".dart": "Dart", ".scala": "Scala", ".ex": "Elixir", ".exs": "Elixir", ".hs": "Haskell", ".vue": "Vue",
	".svelte": "Svelte", ".proto": "Protocol Buffer", ".tf": "HCL", ".dockerfile": "Dockerfile",
}

// dataLangs are counted only when no programming language exists (they otherwise dominate).
var dataLangs = map[string]bool{"Markdown": true, "JSON": true, "YAML": true, "TOML": true}

// Languages sums blob sizes by language (from the file extension) across the commit's tree,
// largest first. Prose and data formats (Markdown, JSON, YAML, TOML) are left out unless
// nothing else is found.
func (r *Repo) Languages(commit string) ([]LangStat, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(commit))
	if err != nil {
		return nil, ErrRevNotFound
	}
	t, err := c.Tree()
	if err != nil {
		return nil, err
	}
	sums := map[string]int64{}
	w := object.NewTreeWalker(t, true, nil)
	defer w.Close()
	for {
		name, e, err := w.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if e.Mode == filemode.Dir || e.Mode == filemode.Submodule || e.Mode == filemode.Symlink {
			continue
		}
		lang := langByExt[strings.ToLower(path.Ext(name))]
		if lang == "" && strings.EqualFold(path.Base(name), "Dockerfile") {
			lang = "Dockerfile"
		}
		if lang == "" || strings.HasPrefix(name, "vendor/") || strings.Contains(name, "node_modules/") {
			continue
		}
		size, _ := st.EncodedObjectSize(e.Hash)
		sums[lang] += size
	}
	var code, data []LangStat
	for n, b := range sums {
		if dataLangs[n] {
			data = append(data, LangStat{n, b})
		} else {
			code = append(code, LangStat{n, b})
		}
	}
	out := code
	if len(out) == 0 {
		out = data
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}
