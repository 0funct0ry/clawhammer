package client

import (
	"context"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/runner/ci"
	"io"
	"net/url"
	"path/filepath"
	"time"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// ArtifactInfo is one Artifact of a Run.
type ArtifactInfo struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	JobKey    string     `json:"job_key"`
	Size      int64      `json:"size"`
	FileCount int        `json:"file_count"`
	SHA256    string     `json:"sha256"`
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func listArtifacts(ctx context.Context, s *Session, owner, name string, n int) ([]ArtifactInfo, error) {
	var out struct {
		Artifacts []ArtifactInfo `json:"artifacts"`
	}
	err := s.Client.Do(ctx, "GET", runPath(owner, name, n, "/artifacts"), nil, &out)
	return out.Artifacts, err
}

// RunArtifactsList lists a Run's Artifacts.
func RunArtifactsList(ctx context.Context, hostFlag, repoSlug string, n int, w io.Writer, o output.Options) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	rows, err := listArtifacts(ctx, s, owner, name, n)
	if err != nil {
		return err
	}
	return output.Print(w, o, rows, func(w io.Writer) {
		if len(rows) == 0 {
			fmt.Fprintf(w, "Run #%d has no artifacts\n", n)
			return
		}
		for _, a := range rows {
			exp := "never expires"
			if a.Status == "expired" {
				exp = "expired"
			} else if a.ExpiresAt != nil {
				exp = "expires " + a.ExpiresAt.Format("2006-01-02")
			}
			fmt.Fprintf(w, "%s\t%s\t%d files\t%d bytes\t%s\n", a.Name, a.JobKey, a.FileCount, a.Size, exp)
		}
	})
}

// RunArtifactsDownload downloads and extracts a Run's Artifacts (all, or the one called only) into
// dir/<name>/. Extraction refuses anything that would write outside that directory.
func RunArtifactsDownload(ctx context.Context, hostFlag, repoSlug string, n int, only, dir string, w io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, repoSlug)
	if err != nil {
		return err
	}
	rows, err := listArtifacts(ctx, s, owner, name, n)
	if err != nil {
		return err
	}
	if dir == "" {
		dir = "."
	}
	got := 0
	for _, a := range rows {
		if only != "" && a.Name != only {
			continue
		}
		if a.Status != "available" {
			fmt.Fprintf(w, "skipping %s: expired\n", a.Name)
			continue
		}
		res, err := s.Client.Stream(ctx, "/artifacts/"+url.PathEscape(a.ID)+"/download", nil)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, safeDirName(a.Name))
		files, err := ci.ExtractTarZstd(res.Body, target)
		res.Body.Close()
		if err != nil {
			return fmt.Errorf("artifact %s: %w", a.Name, err)
		}
		fmt.Fprintf(w, "%s: %d files -> %s\n", a.Name, files, target)
		got++
	}
	if only != "" && got == 0 {
		return fmt.Errorf("Run #%d has no available artifact named %q", n, only)
	}
	return nil
}

// safeDirName maps an Artifact name to one directory component.
func safeDirName(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r == '/' || r == '\\' || r == 0 {
			out[i] = '_'
		}
	}
	d := string(out)
	if d == "" || d == "." || d == ".." {
		return "_"
	}
	return d
}
