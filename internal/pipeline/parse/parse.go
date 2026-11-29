package parse

import (
	"bytes"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/0funct0ry/clawhammer/internal/pipeline/model"
)

// MaxFileBytes is the default size limit of one Pipeline file.
const MaxFileBytes = 256 << 10

// Result is the outcome of parsing one file. Pipeline is nil when the file has
// no usable tree (syntax error); otherwise it is filled as far as binding got.
type Result struct {
	Path     string
	Format   string // "yaml" or "toml"
	Pipeline *model.Pipeline
	Map      SourceMap
	Diags    []Diag
}

// Format returns "yaml", "toml" or "" for a file name.
func Format(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	}
	return ""
}

// Stem is the file name without its extension.
func Stem(name string) string {
	b := path.Base(name)
	return strings.TrimSuffix(b, path.Ext(b))
}

// Parse decodes and binds one Pipeline file. It never panics; problems are Diags.
func Parse(name string, src []byte) *Result {
	r := &Result{Path: name, Format: Format(name), Map: SourceMap{}}
	add := func(code, msg, hint string, p Pos) {
		r.Diags = append(r.Diags, Diag{File: name, Severity: SevError, Code: code, Pointer: "", Line: p.Line, Col: p.Col, Message: msg, Hint: hint})
	}
	if len(src) > MaxFileBytes {
		add("parse.too_large", fmt.Sprintf("File is larger than %d KiB.", MaxFileBytes>>10), "", Pos{1, 1})
		return r
	}
	src = bytes.TrimPrefix(src, []byte("\xef\xbb\xbf"))
	if bytes.IndexByte(src, 0) >= 0 || !utf8.Valid(src) {
		add("parse.encoding", "File must be valid UTF-8 without NUL bytes.", "", Pos{1, 1})
		return r
	}
	var root *Node
	var diags []Diag
	var terr *treeErr
	switch r.Format {
	case "yaml":
		src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
		root, diags, terr = decodeYAML(src)
	case "toml":
		root, terr = decodeTOML(src)
	default:
		add("parse.syntax", "Unsupported file extension.", "Use .yaml, .yml or .toml.", Pos{1, 1})
		return r
	}
	_ = diags
	if terr != nil {
		add(terr.code, terr.msg, terr.hint, terr.pos)
		return r
	}
	b := &binder{sm: r.Map}
	p := &model.Pipeline{}
	if _, i := root.get("version"); i < 0 {
		b.err("schema.version_missing", "", Pos{1, 1}, "Missing `version`.", "Add `version: 1` (YAML) or `version = 1` (TOML).")
	}
	b.bind(root, reflect.ValueOf(p).Elem(), "", Pos{1, 1})
	r.Pipeline = p
	for _, d := range b.diags {
		d.File = name
		r.Diags = append(r.Diags, d)
	}
	return r
}

// SortDiags orders diagnostics by (line, col, code).
func SortDiags(d []Diag) {
	sort.SliceStable(d, func(i, j int) bool {
		a, b := d[i], d[j]
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Col != b.Col {
			return a.Col < b.Col
		}
		return a.Code < b.Code
	})
}
