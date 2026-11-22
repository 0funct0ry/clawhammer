package repo

import (
	"fmt"
	"strings"
	"time"
)

// gitignoreTemplates are the .gitignore starters offered on creation.
var gitignoreTemplates = map[string]string{
	"go":     "# Binaries\n*.exe\n*.test\n*.out\n/bin/\n\n# Go workspace\ngo.work\n",
	"node":   "node_modules/\ndist/\n.env\nnpm-debug.log*\n",
	"python": "__pycache__/\n*.py[cod]\n.venv/\n.env\ndist/\n*.egg-info/\n",
	"rust":   "/target\nCargo.lock\n",
	"java":   "*.class\n*.jar\n/target/\n/build/\n.gradle/\n",
}

// GitignoreNames lists the available template names.
func GitignoreNames() []string { return []string{"go", "java", "node", "python", "rust"} }

// LicenseNames lists the available license templates.
func LicenseNames() []string { return []string{"mit", "unlicense"} }

func licenseText(name, holder string, year int) (string, bool) {
	switch strings.ToLower(name) {
	case "mit":
		return fmt.Sprintf(`MIT License

Copyright (c) %d %s

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`, year, holder), true
	case "unlicense":
		return `This is free and unencumbered software released into the public domain.

Anyone is free to copy, modify, publish, use, compile, sell, or distribute this
software, either in source code form or as a compiled binary, for any purpose,
commercial or non-commercial, and by any means.

For more information, please refer to <https://unlicense.org>
`, true
	}
	return "", false
}

func readmeText(name, description string) string {
	s := "# " + name + "\n"
	if description != "" {
		s += "\n" + description + "\n"
	}
	return s
}

const agentsMDStub = `# AGENTS.md

Guidance for AI coding agents working in this Repository.

## Build and test

<!-- Replace with the commands that build and test this project. -->

## Conventions

<!-- Style rules, directory layout, things an agent must never touch. -->
`

var _ = time.Now
