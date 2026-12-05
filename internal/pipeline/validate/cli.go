package validate

import (
	"encoding/json"
	"io"
)

// RunCLI validates the named files, or the discovered `.clawhammer/` tree when
// none are named, writes the report and returns the process exit code:
// 0 valid (warnings allowed), 2 any error, 1 I/O problem.
func RunCLI(dir string, names []string, asJSON bool, out, errOut io.Writer) int {
	var files []File
	var err error
	if len(names) > 0 {
		files, err = ReadFiles(names)
	} else {
		var root string
		if root, err = FindRoot(dir); err == nil {
			files, err = Discover(root)
		}
	}
	if err != nil {
		_, _ = io.WriteString(errOut, "error: "+err.Error()+"\n")
		return 1
	}
	rs := Files(files)
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"files": rs})
	} else {
		_, _ = io.WriteString(out, Text(rs))
	}
	if HasErrors(rs) {
		return 2
	}
	return 0
}
