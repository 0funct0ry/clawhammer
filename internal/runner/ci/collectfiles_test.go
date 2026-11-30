package ci

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"path"
	"strings"
	"testing"
)

// fakeArchive serves a tar of the files under the requested path.
func fakeArchive(files map[string]string) ArchiveFunc {
	return func(_ context.Context, p string) (io.ReadCloser, error) {
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		n := 0
		for name, data := range files {
			if name != p && !strings.HasPrefix(name, strings.TrimSuffix(p, "/")+"/") {
				continue
			}
			n++
			rel := strings.TrimPrefix(name, path.Dir(p)+"/")
			_ = tw.WriteHeader(&tar.Header{Name: rel, Typeflag: tar.TypeReg, Size: int64(len(data)), Mode: 0o644})
			_, _ = tw.Write([]byte(data))
		}
		_ = tw.Close()
		if n == 0 {
			return nil, ErrNoPath
		}
		return io.NopCloser(&buf), nil
	}
}

func TestCollectFilesGlobMissingLimits(t *testing.T) {
	files := map[string]string{"/workspace/out/a.xml": "A", "/workspace/out/b.xml": "B", "/workspace/out/c.txt": "C"}
	got, notes, missing, err := CollectFiles(context.Background(), fakeArchive(files), []string{"out/*.xml", "nope.xml", "out/c.txt"})
	if err != nil || len(notes) != 0 {
		t.Fatal(err, notes)
	}
	if len(got) != 3 || len(missing) != 1 || missing[0] != "nope.xml" {
		t.Fatalf("%+v %v", got, missing)
	}
	paths := map[string]string{}
	for _, f := range got {
		paths[f.Path] = string(f.Data)
	}
	if paths["out/a.xml"] != "A" || paths["out/c.txt"] != "C" {
		t.Fatalf("%v", paths)
	}
	// 20-file cap
	many := map[string]string{}
	for i := 0; i < 25; i++ {
		many["/workspace/r/f"+string(rune('a'+i))+".xml"] = "x"
	}
	got, notes, _, _ = CollectFiles(context.Background(), fakeArchive(many), []string{"r/*.xml"})
	if len(got) != MaxReportFiles || len(notes) != 5 {
		t.Fatalf("%d %d", len(got), len(notes))
	}
}
