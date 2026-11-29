package validate

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/parse"
)

// ErrNoPipelines is returned when no `.clawhammer/` directory is found.
var ErrNoPipelines = fmt.Errorf("no .clawhammer directory found in this directory or its parents")

// FindRoot walks up from dir (at most 16 levels) to the first directory that
// contains `.clawhammer`. It never looks for `.git`.
func FindRoot(dir string) (string, error) {
	d, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for i := 0; i < 16; i++ {
		if st, err := os.Stat(filepath.Join(d, ".clawhammer")); err == nil && st.IsDir() {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return "", ErrNoPipelines
}

// Discover reads the Pipeline files under root/.clawhammer. Paths are
// repository-relative with forward slashes. Symlinks and directories are skipped.
func Discover(root string) ([]File, error) {
	var out []File
	read := func(dir string) error {
		ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
		for _, e := range ents {
			rel := dir + "/" + e.Name()
			if !e.Type().IsRegular() || parse.Format(e.Name()) == "" || !IsPipelinePath(rel) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				return err
			}
			out = append(out, File{Path: rel, Content: string(b)})
		}
		return nil
	}
	if err := read(".clawhammer"); err != nil {
		return nil, err
	}
	if err := read(".clawhammer/pipelines"); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadFiles loads explicitly named files, keeping the names as given.
func ReadFiles(names []string) ([]File, error) {
	var out []File
	for _, n := range names {
		b, err := os.ReadFile(n)
		if err != nil {
			return nil, err
		}
		out = append(out, File{Path: strings.ReplaceAll(n, "\\", "/"), Content: string(b)})
	}
	return out, nil
}
