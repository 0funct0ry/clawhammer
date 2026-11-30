package failures

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Parse parses one report. It never panics: any error yields no findings plus a
// non-empty notice and a report.malformed warning finding.
func Parse(format string, data []byte) (fs []Finding, notice string) {
	defer func() {
		if r := recover(); r != nil {
			fs, notice = malformed(format, fmt.Errorf("internal parser error: %v", r))
		}
	}()
	if len(data) > MaxInput {
		return malformed(format, errors.New("report exceeds 20 MiB"))
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, ""
	}
	var err error
	switch format {
	case "junit":
		fs, err = parseJUnit(data)
	case "go-test-json":
		fs, err = parseGoTest(data)
	case "sarif":
		fs, notice, err = parseSARIF(data)
	case "tap":
		fs, err = parseTAP(data)
	case "checkstyle":
		fs, err = parseCheckstyle(data)
	case "eslint-json":
		fs, err = parseESLint(data)
	case "cargo-test-json":
		fs, err = parseCargo(data)
	default:
		return malformed(format, errors.New("unknown report format"))
	}
	if err != nil {
		return malformed(format, err)
	}
	return fs, notice
}

func malformed(format string, err error) ([]Finding, string) {
	msg := "report.malformed: " + format + ": " + err.Error()
	return []Finding{{Tool: format, Severity: SevWarning, Kind: KindReport, Rule: "report.malformed", Message: msg, StepIndex: -1}}, msg
}

// lines yields the lines of data with a 1 MiB limit.
func lines(data []byte) ([]string, error) {
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), MaxLine)
	var out []string
	for sc.Scan() {
		out = append(out, clean(sc.Text()))
	}
	return out, sc.Err()
}

var posRe = regexp.MustCompile(`([\w./\\-]+\.[A-Za-z0-9]{1,6}):(\d+)(?::(\d+))?`)

// firstPos finds the first file:line[:col] in s.
func firstPos(s string) (path string, line, col int) {
	for _, m := range posRe.FindAllStringSubmatch(s, -1) {
		if strings.Contains(m[1], "://") {
			continue
		}
		path = m[1]
		line, _ = strconv.Atoi(m[2])
		col, _ = strconv.Atoi(m[3])
		return
	}
	return
}

// checkXML refuses DTDs (XXE and entity expansion).
func checkXML(data []byte) error {
	low := bytes.ToLower(data)
	if bytes.Contains(low, []byte("<!doctype")) || bytes.Contains(low, []byte("<!entity")) {
		return errors.New("DTD and entity declarations are not allowed")
	}
	return nil
}
