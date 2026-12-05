package mcp

import (
	"fmt"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/service/browse"
)

// MaxPatchBytes caps one file's patch (D6h).
const MaxPatchBytes = 64 << 10

type fileStat struct {
	Path    string `json:"path"`
	OldPath string `json:"old_path,omitempty"`
	Status  string `json:"status"`
	Binary  bool   `json:"binary,omitempty"`
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
}

func statOf(f browse.FileDoc) fileStat {
	return fileStat{Path: f.Path, OldPath: f.OldPath, Status: f.Status, Binary: f.Binary, Added: f.Added, Deleted: f.Deleted}
}

// patchView is one file's unified patch under the byte cap.
type patchView struct {
	fileStat
	Patch        string `json:"patch,omitempty"`
	Truncated    bool   `json:"truncated,omitempty"`
	OmittedHunks int    `json:"omitted_hunks,omitempty"`
	Hint         string `json:"hint,omitempty"`
}

// renderPatch formats hunks as unified diff text. Whole hunks are kept while
// they fit; the first hunk is cut at a line boundary if alone it is too big, so
// no line is ever split.
func renderPatch(f browse.FileDoc, limit int) patchView {
	out := patchView{fileStat: statOf(f)}
	if f.Binary {
		return out
	}
	var b strings.Builder
	for i, h := range f.Hunks {
		var hb strings.Builder
		fmt.Fprintf(&hb, "@@ -%d,%d +%d,%d @@\n", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
		for _, l := range h.Lines {
			hb.WriteByte(byte(l.Kind))
			hb.WriteString(l.Text)
			hb.WriteByte('\n')
		}
		if b.Len()+hb.Len() <= limit {
			b.WriteString(hb.String())
			continue
		}
		if i == 0 { // a single huge hunk: keep whole lines up to the cap
			for _, ln := range strings.SplitAfter(hb.String(), "\n") {
				if b.Len()+len(ln) > limit {
					break
				}
				b.WriteString(ln)
			}
		}
		out.Truncated, out.OmittedHunks = true, len(f.Hunks)-i
		if i == 0 {
			out.OmittedHunks = len(f.Hunks) - 1
		}
		out.Hint = "patch cut at 64 KiB; re-run with a smaller `context` or read the file with file_read"
		break
	}
	out.Patch = b.String()
	return out
}

// pickFile finds path among files (exact match on new or old path).
func pickFile(files []browse.FileDoc, path string) (browse.FileDoc, bool) {
	for _, f := range files {
		if f.Path == path || f.OldPath == path {
			return f, true
		}
	}
	return browse.FileDoc{}, false
}
