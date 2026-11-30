package failures

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// MaxHeuristic is the number of matches kept; HeuristicWindow the log lines scanned.
const (
	MaxHeuristic    = 50
	HeuristicWindow = 400
)

var (
	ansiRe  = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	locRe   = regexp.MustCompile(`^(?:\./)?([\w./\\-]+\.[A-Za-z0-9]{1,6}):(\d+)(?::(\d+))?:\s*(?:(error|warning|note|fatal)\b:?\s*)?(.+)$`)
	pyFile  = regexp.MustCompile(`^\s*File "([^"]+)", line (\d+)`)
	goFrame = regexp.MustCompile(`^\s+(/workspace/[^\s:]+\.go):(\d+)`)
)

// StripANSI removes terminal escape sequences.
func StripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

// StepFailure describes the failing Step for the synthetic finding.
type StepFailure struct {
	JobKey, Name string
	Index        int
	ExitCode     int
	TimedOut     bool
	Cancelled    bool
	Timeout      string
	First, Last  int // log line numbers of the Step (0 when unknown)
}

// Heuristic extracts findings from the last HeuristicWindow lines of a failing Step.
// lineNos are the stored log line numbers parallel to logLines (may be nil).
// It always appends the synthetic Step-exit finding, so a failed Job has at least one row.
func Heuristic(logLines []string, lineNos []int, sf StepFailure) []Finding {
	if sf.Cancelled {
		return nil
	}
	start := 0
	if len(logLines) > HeuristicWindow {
		start = len(logLines) - HeuristicWindow
	}
	seen := map[string]bool{}
	var out []Finding
	add := func(f Finding, i int) {
		if len(out) >= MaxHeuristic {
			return
		}
		k := fmt.Sprintf("%s:%d:%s", f.Path, f.Line, f.Message)
		if seen[k] {
			return
		}
		seen[k] = true
		f.Tool, f.Kind, f.StepIndex = "heuristic", KindHeuristic, sf.Index
		if lineNos != nil && i < len(lineNos) {
			f.LogFirst, f.LogLast = lineNos[i], lineNos[i]
		}
		out = append(out, f)
	}
	for i := start; i < len(logLines); i++ {
		l := StripANSI(logLines[i])
		if m := locRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil && pathOK(m[1]) {
			sev := SevError
			if m[4] == "warning" {
				sev = SevWarning
			} else if m[4] == "note" {
				sev = SevNote
			}
			line, _ := strconv.Atoi(m[2])
			col, _ := strconv.Atoi(m[3])
			add(Finding{Severity: sev, Path: m[1], Line: line, Col: col, Message: m[5]}, i)
			continue
		}
		if m := pyFile.FindStringSubmatch(l); m != nil && pathOK(m[1]) {
			msg := "Python exception"
			for j := i + 1; j < len(logLines) && j < i+8; j++ {
				t := strings.TrimSpace(StripANSI(logLines[j]))
				if t != "" && !strings.HasPrefix(logLines[j], " ") {
					msg = t
					break
				}
			}
			line, _ := strconv.Atoi(m[2])
			add(Finding{Severity: SevError, Path: m[1], Line: line, Message: msg}, i)
			continue
		}
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "panic: ") {
			f := Finding{Severity: SevError, Message: t}
			for j := i + 1; j < len(logLines) && j < i+30; j++ {
				if m := goFrame.FindStringSubmatch(StripANSI(logLines[j])); m != nil {
					f.Path = m[1]
					f.Line, _ = strconv.Atoi(m[2])
					break
				}
			}
			add(f, i)
		}
	}
	// synthetic Step finding
	msg := fmt.Sprintf("step %q exited with code %d", sf.Name, sf.ExitCode)
	if sf.TimedOut {
		d := sf.Timeout
		if d == "" {
			d = "its timeout"
		}
		msg = fmt.Sprintf("step %q timed out after %s", sf.Name, d)
	}
	syn := Finding{Tool: "step", Kind: KindHeuristic, Severity: SevError, Message: msg, StepIndex: sf.Index, LogFirst: sf.First, LogLast: sf.Last, Fingerprint: StepFingerprint(sf.JobKey, sf.Name)}
	if lineNos != nil && len(lineNos) > 0 {
		lo := len(lineNos) - 20
		if lo < 0 {
			lo = 0
		}
		syn.LogFirst, syn.LogLast = lineNos[lo], lineNos[len(lineNos)-1]
	}
	out = append(out, syn)
	return out
}

// StepFingerprint is the fingerprint of the synthetic finding (matrix keys omitted so siblings share it).
func StepFingerprint(jobKey, stepName string) string { return "step:" + jobKey + ":" + stepName }

func pathOK(p string) bool {
	if strings.Contains(p, "://") || driveRe.MatchString(p) {
		return false
	}
	return NormPath(p) != "" && strings.Contains(p, ".")
}
