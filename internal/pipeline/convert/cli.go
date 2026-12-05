package convert

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/pipeline/validate"
)

// RunCLI converts one file. It returns the process exit code: 0 ok, 2 invalid input, 1 other.
func RunCLI(file, to string, inPlace bool, out, errOut io.Writer) int {
	to = strings.ToLower(to)
	if to == "yml" {
		to = "yaml"
	}
	if to != "yaml" && to != "toml" {
		fmt.Fprintln(errOut, "error: --to must be yaml or toml")
		return 1
	}
	b, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	res, rs, err := File(file, string(b), to)
	if err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	if res == "" {
		_, _ = io.WriteString(errOut, validate.Text(rs))
		return 2
	}
	fmt.Fprintln(errOut, Notice)
	if !inPlace {
		_, _ = io.WriteString(out, res)
		return 0
	}
	ext := ".yaml"
	if to == "toml" {
		ext = ".toml"
	}
	target := strings.TrimSuffix(file, filepath.Ext(file)) + ext
	if target == file {
		fmt.Fprintln(errOut, "error: the file is already", to)
		return 1
	}
	if _, err := os.Stat(target); err == nil {
		fmt.Fprintf(errOut, "error: %s already exists\n", target)
		return 1
	}
	if err := os.WriteFile(target, []byte(res), 0o644); err != nil {
		fmt.Fprintln(errOut, "error:", err)
		return 1
	}
	fmt.Fprintf(errOut, "wrote %s (the original %s is left in place; delete it to avoid pipeline.duplicate)\n", target, file)
	return 0
}
