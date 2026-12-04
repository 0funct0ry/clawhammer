// Package webedit makes commits from the web editor and the contents API: create, edit, delete,
// rename and upload files on a branch, directly or on a new branch, honouring archive state,
// access and protection rules (SPEC §8.4).
package webedit

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Default limits (overridable on the Service).
const (
	DefaultMaxEditBytes   = 1 << 20
	DefaultMaxUploadBytes = 50 << 20
	DefaultMaxTotalBytes  = 100 << 20
	MaxFiles              = 1000
)

// Service commits file changes.
type Service struct {
	Repos   *repo.Service
	Protect *protect.Service

	MaxEditBytes, MaxUploadBytes, MaxTotalBytes int64
}

// New returns a Service with default limits.
func New(r *repo.Service, p *protect.Service) *Service {
	return &Service{Repos: r, Protect: p, MaxEditBytes: DefaultMaxEditBytes, MaxUploadBytes: DefaultMaxUploadBytes, MaxTotalBytes: DefaultMaxTotalBytes}
}

// File is one change. Content nil with Delete false is an empty file. SHA is the blob SHA being
// replaced or removed (empty when creating). FromPath makes the change a rename.
type File struct {
	Path     string
	Content  []byte
	Delete   bool
	SHA      string
	FromPath string
	// Overwrite allows replacing an existing file when SHA is empty (uploads after the user confirmed).
	Overwrite bool
}

// Input describes one commit.
type Input struct {
	Branch    string
	NewBranch string
	Message   string
	SignOff   bool
	Files     []File
}

// Result is the outcome of a commit.
type Result struct {
	Commit string            `json:"commit"`
	Branch string            `json:"branch"`
	Blobs  map[string]string `json:"blobs"`
	// NewBranch is true when the commit started a new branch (the UI then opens a Pull Request).
	NewBranch bool `json:"new_branch"`
}

// Preview says whether a direct commit to a branch is allowed for the actor, before they type.
type Preview struct {
	Branch        string `json:"branch"`
	DirectAllowed bool   `json:"direct_allowed"`
	Rule          string `json:"rule,omitempty"`
	Reason        string `json:"reason,omitempty"`
	CanWrite      bool   `json:"can_write"`
	Archived      bool   `json:"archived"`
}

func invalid(rule, msg string) error  { return domain.Err(domain.ErrInvalid, rule, msg) }
func conflict(rule, msg string) error { return domain.Err(domain.ErrConflict, rule, msg) }

// ValidatePath checks a repository-relative file path.
func ValidatePath(p string) error {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsRune(p, 0) || path.Clean(p) != p {
		return invalid("edit.bad_path", fmt.Sprintf("invalid path %q", p))
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.EqualFold(seg, ".git") {
			return invalid("edit.bad_path", fmt.Sprintf("invalid path %q", p))
		}
	}
	return nil
}

func (s *Service) write(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	d := s.Repos.Access.Effective(ctx, access.Subject{User: actor}, r, access.Write)
	if d.Allow {
		return nil
	}
	switch d.Rule {
	case "access.archived":
		return domain.Err(domain.ErrDenied, "access.archived", "this Repository is archived and read-only")
	case "repo.mirror_readonly", "repo.migrating":
		return r.ReadOnlyErr()
	default:
		return domain.Err(domain.ErrDenied, "edit.write_required", "you need write access to edit files here; fork the Repository to propose a change")
	}
}

// Preview reports what committing to branch would do for the actor.
func (s *Service) Preview(ctx context.Context, actor *store.UserRow, r *domain.Repo, branch string) Preview {
	p := Preview{Branch: branch, Archived: r.IsArchived}
	if err := s.write(ctx, actor, r); err != nil {
		p.Rule, p.Reason = ruleOf(err), err.Error()
		return p
	}
	p.CanWrite = true
	if err := s.Protect.CheckDirectWrite(ctx, r, actor.ID, branch); err != nil {
		p.Rule, p.Reason = ruleOf(err), err.Error()
		return p
	}
	p.DirectAllowed = true
	return p
}

func ruleOf(err error) string {
	var de *domain.Error
	if errors.As(err, &de) {
		return de.Rule
	}
	return ""
}

// Commit applies the changes and moves the branch (creating NewBranch from Branch when set).
func (s *Service) Commit(ctx context.Context, actor *store.UserRow, r *domain.Repo, in Input) (*Result, error) {
	if err := s.write(ctx, actor, r); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Message) == "" {
		return nil, invalid("edit.message_required", "a commit message is required")
	}
	if len(in.Files) == 0 || len(in.Files) > MaxFiles {
		return nil, invalid("edit.files", fmt.Sprintf("a commit changes between 1 and %d files", MaxFiles))
	}
	if r.Empty {
		return nil, invalid("edit.empty_repo", "the Repository has no commits yet; push a first commit")
	}
	if in.Branch == "" {
		in.Branch = r.DefaultBranch
	}
	rd := s.Repos.Engine.Reader(r.OwnerID, r.ID)
	tip, kind, err := rd.ResolveRev("refs/heads/" + in.Branch)
	if err != nil || kind != "branch" {
		return nil, invalid("edit.branch_only", "files can be edited on branches only, not on tags or commits")
	}
	target, ref, oldRef := in.Branch, "refs/heads/"+in.Branch, tip
	if in.NewBranch != "" {
		if !validBranch(in.NewBranch) {
			return nil, invalid("edit.bad_branch", "invalid branch name")
		}
		if _, _, err := rd.ResolveRev("refs/heads/" + in.NewBranch); err == nil {
			return nil, conflict("edit.branch_exists", "a branch with that name already exists")
		}
		if err := s.Protect.CheckBranchOp(ctx, r, actor.ID, in.NewBranch, "create"); err != nil {
			return nil, err
		}
		target, ref, oldRef = in.NewBranch, "refs/heads/"+in.NewBranch, ""
	} else if err := s.Protect.CheckDirectWrite(ctx, r, actor.ID, in.Branch); err != nil {
		return nil, err
	}

	changes, blobs, err := s.plan(rd, tip, in.Files)
	if err != nil {
		return nil, err
	}
	msg := strings.TrimRight(in.Message, "\n")
	name, email := actor.DisplayName, actor.Email
	if name == "" {
		name = actor.Username
	}
	if in.SignOff {
		msg += fmt.Sprintf("\n\nSigned-off-by: %s <%s>", name, email)
	}
	now := s.Repos.Now()
	sig := gitengine.Sig{Name: name, Email: email, When: now}
	sha, err := s.Repos.Engine.CommitTree(r.OwnerID, r.ID, tip, changes, sig, sig, msg+"\n")
	if err != nil {
		return nil, err
	}
	if err := s.Repos.Engine.UpdateRef(r.OwnerID, r.ID, ref, oldRef, sha); err != nil {
		if errors.Is(err, gitengine.ErrRefMoved) {
			return nil, conflict("edit.stale", "the branch changed while you were editing; reload and try again")
		}
		return nil, err
	}
	for p := range blobs {
		if b, err := rd.Blob(sha, p, 1); err == nil {
			blobs[p] = b.SHA
		}
	}
	s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{{Ref: ref, Old: orZero(oldRef), New: sha}})
	return &Result{Commit: sha, Branch: target, Blobs: blobs, NewBranch: in.NewBranch != ""}, nil
}

func orZero(s string) string {
	if s == "" {
		return strings.Repeat("0", 40)
	}
	return s
}

func validBranch(n string) bool {
	if n == "" || strings.HasPrefix(n, "-") || strings.HasPrefix(n, "/") || strings.HasSuffix(n, "/") || strings.HasSuffix(n, ".lock") ||
		strings.Contains(n, "..") || strings.Contains(n, "//") || strings.ContainsAny(n, " ~^:?*[\\\x7f") || strings.Contains(n, "@{") {
		return false
	}
	for _, c := range n {
		if c < 0x20 {
			return false
		}
	}
	return true
}

type reader interface {
	Blob(commit, path string, max int64) (gitengine.BlobData, error)
}

// plan turns the requested files into tree changes, checking stale SHAs, conflicts and size limits.
func (s *Service) plan(rd reader, tip string, files []File) ([]gitengine.TreeChange, map[string]string, error) {
	var total int64
	seen := map[string]bool{}
	var out []gitengine.TreeChange
	blobs := map[string]string{}
	var conflicts []string
	exists := func(p string) (string, bool, error) {
		b, err := rd.Blob(tip, p, 1)
		switch {
		case err == nil:
			return b.SHA, true, nil
		case errors.Is(err, gitengine.ErrPathNotFound):
			return "", false, nil
		case errors.Is(err, gitengine.ErrNotBlob):
			return "", true, conflict("edit.is_directory", fmt.Sprintf("%q is a directory", p))
		default:
			return "", false, err
		}
	}
	for _, f := range files {
		for _, p := range []string{f.Path, f.FromPath} {
			if p == "" {
				continue
			}
			if err := ValidatePath(p); err != nil {
				return nil, nil, err
			}
		}
		if seen[f.Path] {
			return nil, nil, invalid("edit.duplicate_path", fmt.Sprintf("path %q appears twice", f.Path))
		}
		seen[f.Path] = true
		cur, there, err := exists(f.Path)
		if err != nil {
			return nil, nil, err
		}
		if f.Delete {
			if !there {
				return nil, nil, domain.Err(domain.ErrNotFound, "edit.not_found", fmt.Sprintf("%q does not exist", f.Path))
			}
			if f.SHA != "" && f.SHA != cur {
				return nil, nil, conflict("edit.stale", fmt.Sprintf("%q changed since you loaded it", f.Path))
			}
			out = append(out, gitengine.TreeChange{Path: f.Path, Delete: true})
			continue
		}
		limit := s.MaxUploadBytes
		if f.SHA != "" || f.FromPath != "" {
			limit = s.MaxEditBytes
		}
		if int64(len(f.Content)) > limit {
			return nil, nil, invalid("edit.too_large", fmt.Sprintf("%q is larger than the %d byte limit", f.Path, limit))
		}
		total += int64(len(f.Content))
		if total > s.MaxTotalBytes {
			return nil, nil, invalid("edit.too_large", "the request is larger than the total size limit")
		}
		// A file cannot sit under an existing file.
		parts := strings.Split(f.Path, "/")
		for i := 1; i < len(parts); i++ {
			if _, isFile, err := exists(strings.Join(parts[:i], "/")); err == nil && isFile {
				return nil, nil, conflict("edit.path_conflict", fmt.Sprintf("%q is a file", strings.Join(parts[:i], "/")))
			}
		}
		switch {
		case f.FromPath != "":
			old, ok, err := exists(f.FromPath)
			if err != nil || !ok {
				return nil, nil, domain.Err(domain.ErrNotFound, "edit.not_found", fmt.Sprintf("%q does not exist", f.FromPath))
			}
			if f.SHA != "" && f.SHA != old {
				return nil, nil, conflict("edit.stale", fmt.Sprintf("%q changed since you loaded it", f.FromPath))
			}
			if there {
				return nil, nil, conflict("edit.exists", fmt.Sprintf("%q already exists", f.Path))
			}
			out = append(out, gitengine.TreeChange{Path: f.FromPath, Delete: true})
		case f.SHA != "":
			if !there {
				return nil, nil, domain.Err(domain.ErrNotFound, "edit.not_found", fmt.Sprintf("%q does not exist", f.Path))
			}
			if f.SHA != cur {
				return nil, nil, conflict("edit.stale", fmt.Sprintf("%q changed since you loaded it", f.Path))
			}
		case there && !f.Overwrite:
			conflicts = append(conflicts, f.Path)
			continue
		}
		out = append(out, gitengine.TreeChange{Path: f.Path, Data: f.Content})
		blobs[f.Path] = ""
	}
	if len(conflicts) > 0 {
		return nil, nil, conflict("edit.exists", "these files already exist: "+strings.Join(conflicts, ", "))
	}
	return out, blobs, nil
}
