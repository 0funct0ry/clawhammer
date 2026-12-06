// Package trajectory implements Trajectories (SPEC §14.7): validation of the JSONL upload format, redaction,
// summary computation, and attachment to a Pull Request or Run.
package trajectory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Schema is the header schema string.
const Schema = "clawhammer.trajectory/v1"

// Header is the first line of an upload.
type Header struct {
	Schema    string `json:"schema"`
	Agent     string `json:"agent"`
	Client    string `json:"client"`
	Model     string `json:"model"`
	StartedAt string `json:"started_at"`
}

// Parsed is a validated upload.
type Parsed struct {
	Header    Header
	StartedAt *time.Time
	Steps     []domain.TrajectoryStep
}

func lineErr(n int, format string, a ...any) error {
	return domain.Err(domain.ErrInvalid, "trajectory.invalid", fmt.Sprintf("line %d: %s", n, fmt.Sprintf(format, a...)))
}

// Parse validates a header line followed by JSON Lines steps. Blank lines are ignored. It never panics on
// arbitrary input; the byte cap is the caller's job (see Service.Upload).
func Parse(raw []byte) (*Parsed, error) {
	p := &Parsed{}
	seenHeader := false
	var prevT int64
	for i, line := range bytes.Split(raw, []byte("\n")) {
		n := i + 1
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		if !seenHeader {
			if err := strictUnmarshal(line, &p.Header); err != nil {
				return nil, lineErr(n, "header is not valid JSON: %v", err)
			}
			if p.Header.Schema != Schema {
				return nil, lineErr(n, "header schema must be %q", Schema)
			}
			if p.Header.StartedAt != "" {
				t, err := time.Parse(time.RFC3339, p.Header.StartedAt)
				if err != nil {
					return nil, lineErr(n, "started_at must be RFC 3339")
				}
				t = t.UTC()
				p.StartedAt = &t
			}
			seenHeader = true
			continue
		}
		var st domain.TrajectoryStep
		if err := strictUnmarshal(line, &st); err != nil {
			return nil, lineErr(n, "step is not valid JSON: %v", err)
		}
		if !slices.Contains(domain.TrajectoryKinds, st.Kind) {
			return nil, lineErr(n, "unknown kind %q", st.Kind)
		}
		if st.T < 0 {
			return nil, lineErr(n, "t must not be negative")
		}
		if st.T < prevT {
			return nil, lineErr(n, "t must not decrease")
		}
		if st.Title == "" {
			return nil, lineErr(n, "title is required")
		}
		prevT = st.T
		p.Steps = append(p.Steps, st)
	}
	if !seenHeader {
		return nil, domain.Err(domain.ErrInvalid, "trajectory.invalid", "empty upload: the first line must be the header")
	}
	return p, nil
}

func strictUnmarshal(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.More() {
		return fmt.Errorf("trailing data")
	}
	return nil
}

// Summarize computes the counts shown in the PR header chip. A test iteration is a `test` step, or a
// `command` step whose title or data marks a test run (`data.tests` true).
func Summarize(steps []domain.TrajectoryStep) domain.TrajectorySummary {
	s := domain.TrajectorySummary{Steps: len(steps)}
	for _, st := range steps {
		switch st.Kind {
		case "command":
			s.Commands++
		case "test":
			s.TestIterations++
		}
		if st.T > s.DurationMS {
			s.DurationMS = st.T
		}
	}
	return s
}

// Describe formats a summary like "34 steps, 6 commands, 2 test iterations, 4 m 12 s".
func Describe(s domain.TrajectorySummary) string {
	secs := s.DurationMS / 1000
	d := fmt.Sprintf("%d s", secs%60)
	if secs >= 60 {
		d = fmt.Sprintf("%d m %d s", secs/60, secs%60)
	}
	return fmt.Sprintf("%d steps, %d commands, %d test iterations, %s", s.Steps, s.Commands, s.TestIterations, d)
}
