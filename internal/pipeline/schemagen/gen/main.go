// Command gen writes the Pipeline JSON Schema to the paths given as arguments.
package main

import (
	"fmt"
	"os"

	"github.com/0funct0ry/clawhammer/internal/pipeline/schemagen"
)

func main() {
	b, err := schemagen.Generate("internal/pipeline/model")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, p := range os.Args[1:] {
		if err := os.WriteFile(p, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
