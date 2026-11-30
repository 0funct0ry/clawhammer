package ci

import (
	"archive/tar"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
)

type ent struct {
	name, body, link string
	typ              byte
}

func mk(t *testing.T, es ...ent) *bytes.Reader {
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, e := range es {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		_ = tw.WriteHeader(&tar.Header{Name: e.name, Typeflag: typ, Size: int64(len(e.body)), Linkname: e.link, Mode: 0o644})
		_, _ = tw.Write([]byte(e.body))
	}
	_ = tw.Close()
	_ = zw.Close()
	return bytes.NewReader(buf.Bytes())
}

func TestExtractSafeArchive(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	n, err := ExtractTarZstd(mk(t, ent{name: "a/b.txt", body: "B"}, ent{name: "a/", typ: tar.TypeDir}, ent{name: "a/link", typ: tar.TypeSymlink, link: "b.txt"}), dir)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a", "b.txt")); string(b) != "B" {
		t.Fatal("content")
	}
	if l, _ := os.Readlink(filepath.Join(dir, "a", "link")); l != "b.txt" {
		t.Fatal(l)
	}
}

func TestExtractRefusesEscapes(t *testing.T) {
	for name, es := range map[string][]ent{
		"dotdot":         {{name: "../evil", body: "x"}},
		"nested dotdot":  {{name: "a/../../evil", body: "x"}},
		"absolute":       {{name: "/etc/evil", body: "x"}},
		"symlink abs":    {{name: "l", typ: tar.TypeSymlink, link: "/etc"}},
		"symlink up":     {{name: "l", typ: tar.TypeSymlink, link: "../.."}},
		"symlink nested": {{name: "d/l", typ: tar.TypeSymlink, link: "../../x"}},
		"through link":   {{name: "l", typ: tar.TypeSymlink, link: "sub"}, {name: "l/file", body: "x"}},
	} {
		base := t.TempDir()
		dir := filepath.Join(base, "out")
		if _, err := ExtractTarZstd(mk(t, es...), dir); err == nil {
			t.Errorf("%s: must be refused", name)
		}
		if _, err := os.Stat(filepath.Join(base, "evil")); err == nil {
			t.Errorf("%s: file escaped", name)
		}
	}
}
