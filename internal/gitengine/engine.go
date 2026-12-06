package gitengine

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
	"github.com/0funct0ry/clawhammer/internal/gitengine/transport"
)

// Re-exported pipeline types so callers never import the subpackages' go-git surface.
type (
	// Limits are the git.* push limits.
	Limits = transport.Limits
	// Command is one ref update in a push.
	Command = transport.Command
	// Denial is a policy refusal rendered to the pusher.
	Denial = transport.Denial
	// Hooks are the receive-pack pipeline's evaluate and after-accept callbacks.
	Hooks = transport.Hooks
	// PushView reads quarantined objects during evaluation.
	PushView = transport.PushView
	// PushedCommit is a commit received in a push.
	PushedCommit = transport.PushedCommit
	// CommitInfo is a commit as recorded in commit_index.
	CommitInfo = storage.CommitInfo
	// Reader is the read-side handle on one repository (tree, blob, log, diff, blame).
	Reader = storage.Repo
	// Person is a commit author or committer.
	Person = storage.Person
	// CommitDetail is a commit with its message.
	CommitDetail = storage.CommitDetail
	// LogFilter narrows a commit walk (search, author, dates).
	LogFilter = storage.LogFilter
	// LangStat is a language and its byte count.
	LangStat = storage.LangStat
	// Ref is a branch or tag.
	Ref = storage.Ref
	// Entry is a directory entry.
	Entry = storage.Entry
	// BlobData is a file read with a size cap.
	BlobData = storage.BlobData
	// BlameLine is one blamed line.
	BlameLine = storage.BlameLine
	// FileDiff is one changed file between two commits.
	FileDiff = storage.FileDiff
	// DiffOptions tune Diff.
	DiffOptions = storage.DiffOptions
)

// Read-side errors.
var (
	ErrRevNotFound  = storage.ErrRevNotFound
	ErrPathNotFound = storage.ErrPathNotFound
	ErrNotBlob      = storage.ErrNotBlob
)

// Service names.
const (
	UploadPackService  = transport.UploadPackService
	ReceivePackService = transport.ReceivePackService
)

// ErrPushTooLarge is returned when a push exceeds Limits.MaxPushSize.
var ErrPushTooLarge = transport.ErrPushTooLarge

// Engine owns the bare repositories under <data>/repos.
type Engine struct {
	root   string
	limits Limits
	locker storage.Locker
}

// New returns an Engine rooted at root (normally <data_dir>/repos).
func New(root string, limits Limits) *Engine { return &Engine{root: root, limits: limits} }

func (e *Engine) repo(ownerID, repoID string) *storage.Repo {
	// Repositories are resolved by ID from the database, never from user-supplied paths (§21.1).
	return e.locker.Open(filepath.Join(e.root, ownerID, repoID+".git"))
}

// Init creates an empty bare repository with HEAD on defaultBranch.
func (e *Engine) Init(ownerID, repoID, defaultBranch string) error {
	return storage.Init(e.repo(ownerID, repoID).Path, defaultBranch)
}

// Seed creates the first commit on branch from flat files and returns its SHA.
func (e *Engine) Seed(ownerID, repoID, branch string, files map[string]string, name, email, message string, when time.Time) (string, error) {
	return e.repo(ownerID, repoID).Seed(branch, files, name, email, message, when)
}

// SetHead points HEAD at a branch.
func (e *Engine) SetHead(ownerID, repoID, branch string) error {
	return e.repo(ownerID, repoID).SetHead(branch)
}

// Remove deletes a repository from disk.
func (e *Engine) Remove(ownerID, repoID string) error {
	return os.RemoveAll(e.repo(ownerID, repoID).Path)
}

// Advertise writes the smart-HTTP advertisement for service.
func (e *Engine) Advertise(ctx context.Context, ownerID, repoID, service, gitProtocol string, w io.Writer) error {
	return transport.Advertise(ctx, e.repo(ownerID, repoID), service, gitProtocol, w)
}

// UploadPack serves a fetch/clone request.
func (e *Engine) UploadPack(ctx context.Context, ownerID, repoID, gitProtocol string, r io.Reader, w io.Writer) error {
	return transport.UploadPack(ctx, e.repo(ownerID, repoID), gitProtocol, r, w)
}

// ReceivePack runs the receive-pack pipeline for a push.
func (e *Engine) ReceivePack(ctx context.Context, ownerID, repoID string, r io.Reader, w io.Writer, h Hooks) error {
	return transport.ReceivePack(ctx, e.repo(ownerID, repoID), r, w, e.limits, h)
}

// ServeUploadPack serves a fetch over a duplex stream (SSH).
func (e *Engine) ServeUploadPack(ctx context.Context, ownerID, repoID, gitProtocol string, r io.Reader, w io.Writer) error {
	return transport.ServeUploadPack(ctx, e.repo(ownerID, repoID), gitProtocol, r, w)
}

// ServeReceivePack runs the receive-pack pipeline over a duplex stream (SSH).
func (e *Engine) ServeReceivePack(ctx context.Context, ownerID, repoID string, r io.Reader, w io.Writer, h Hooks) error {
	return transport.ServeReceivePack(ctx, e.repo(ownerID, repoID), r, w, e.limits, h)
}

// UploadArchive writes a tar archive of ref's tree (git-upload-archive over SSH).
func (e *Engine) UploadArchive(ctx context.Context, ownerID, repoID string, r io.Reader, w io.Writer) error {
	return transport.UploadArchive(ctx, e.repo(ownerID, repoID), r, w)
}

// NewCommits lists unindexed commits reachable from tips, parents first.
func (e *Engine) NewCommits(ownerID, repoID string, tips []string, known func(string) (int, bool)) ([]CommitInfo, error) {
	return e.repo(ownerID, repoID).NewCommits(tips, known)
}

// DiskSize returns the repository's size on disk in bytes.
func (e *Engine) DiskSize(ownerID, repoID string) int64 { return e.repo(ownerID, repoID).DiskSize() }

// SweepStale removes leftover quarantine directories (crash recovery).
func (e *Engine) SweepStale(ownerID, repoID string) { e.repo(ownerID, repoID).SweepStale() }

// MaintainOptions and MaintainResult are the pass settings and outcome of Maintain (SPEC §7.6).
type (
	MaintainOptions = storage.MaintainOptions
	MaintainResult  = storage.MaintainResult
	FsckReport      = storage.FsckReport
)

// Maintain consolidates packs, prunes old unreachable objects and packs refs of one repository.
func (e *Engine) Maintain(ownerID, repoID string, o MaintainOptions) (MaintainResult, error) {
	return e.repo(ownerID, repoID).Maintain(o)
}

// Fsck verifies object hashes, ref targets and connectivity of one repository.
func (e *Engine) Fsck(ownerID, repoID string) (FsckReport, error) {
	return e.repo(ownerID, repoID).Fsck()
}

// Tips lists the distinct commit/tag ids the repository's refs point at.
func (e *Engine) Tips(ownerID, repoID string) ([]string, error) {
	return e.repo(ownerID, repoID).Tips()
}

// RepoPath is the bare repository's directory.
func (e *Engine) RepoPath(ownerID, repoID string) string { return e.repo(ownerID, repoID).Path }

// WithRefLock runs fn while holding the repository's ref lock (used by dump to snapshot refs, §20.1).
func (e *Engine) WithRefLock(ownerID, repoID string, fn func() error) error {
	defer e.repo(ownerID, repoID).Lock()()
	return fn()
}

// Reader returns the read-side handle for a repository (code browser).
func (e *Engine) Reader(ownerID, repoID string) *Reader { return e.repo(ownerID, repoID) }

// Move relocates a repository to another Owner's directory (Repository transfer). The
// repository ID is unchanged, so clones keep working through the redirect.
func (e *Engine) Move(oldOwnerID, newOwnerID, repoID string) error {
	if oldOwnerID == newOwnerID {
		return nil
	}
	dst := filepath.Join(e.root, newOwnerID)
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	return os.Rename(filepath.Join(e.root, oldOwnerID, repoID+".git"), filepath.Join(dst, repoID+".git"))
}

// Archive formats.
const (
	ArchiveZip   = storage.ArchiveZip
	ArchiveTarGz = storage.ArchiveTarGz
)

// Dirs lists the (owner ID, repository ID) of every bare repository directory on disk.
func (e *Engine) Dirs() [][2]string {
	var out [][2]string
	owners, err := os.ReadDir(e.root)
	if err != nil {
		return nil
	}
	for _, o := range owners {
		if !o.IsDir() {
			continue
		}
		repos, _ := os.ReadDir(filepath.Join(e.root, o.Name()))
		for _, r := range repos {
			if r.IsDir() && strings.HasSuffix(r.Name(), ".git") {
				out = append(out, [2]string{o.Name(), strings.TrimSuffix(r.Name(), ".git")})
			}
		}
	}
	return out
}
