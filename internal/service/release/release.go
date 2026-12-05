// Package release implements Releases (SPEC §11, M17): tag-backed, versioned publications of a
// Repository with notes, assets, source archives and a computed "latest".
//
// Rules in one place: a draft never creates its tag; publishing creates a lightweight tag through
// the same path a push uses (so push, tag.created and tag Pipelines fire); a published Release's tag
// is immutable; drafts are invisible (404) below write access; one Release per tag.
package release

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/semver"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/store"
)

const zero = "0000000000000000000000000000000000000000"

// Limits and defaults (config keys releases.* and archives.* feed these).
const (
	MaxTitle = 255
	MaxNotes = 128 << 10
	MaxTag   = 255
)

// Make-latest modes.
const (
	LatestAuto  = "auto"
	LatestPin   = "pin"
	LatestNever = "never"
)

// Service manages Releases.
type Service struct {
	Repos   *repo.Service
	Protect *protect.Service
	Store   *store.Store
	Engine  *gitengine.Engine
	Blobs   blob.Store
	Now     func() time.Time
	// OnPublish is told after a Release becomes public (eager archive builds); optional.
	OnPublish func(ctx context.Context, r *domain.Repo, x *store.ReleaseRow)
	// BaseURL builds html_url values; optional.
	BaseURL string
	// MaxAssetSize and MaxAssets override the releases.* limits when positive.
	MaxAssetSize int64
	MaxAssets    int

	// Sponsor names the Sponsor of an Agent for credits in generated notes ; optional.
	Sponsor func(agentSlug string) string

	up uploads
}

// New returns a Release service.
func New(repos *repo.Service, p *protect.Service, b blob.Store) *Service {
	return &Service{Repos: repos, Protect: p, Store: repos.Store, Engine: repos.Engine, Blobs: b, Now: time.Now}
}

// View is a Release with its computed fields.
type View struct {
	*store.ReleaseRow
	Latest     bool
	TagMissing bool
	TagMoved   bool
}

// CreateInput is the body of Create.
type CreateInput struct {
	Tag, Target, Title, Notes string
	Draft                     bool
	Prerelease                *bool
	MakeLatest                string
	Via                       string // ui|api|cli|pipeline
	SourceRunID               string
}

// UpdateInput is a partial edit; nil fields are unchanged.
type UpdateInput struct {
	Tag, Target, Title, Notes *string
	Draft, Prerelease         *bool
	MakeLatest                *string
}

func (s *Service) now() time.Time { return s.Now().UTC() }

func (s *Service) writer(ctx context.Context, actor *store.UserRow, r *domain.Repo) error {
	if actor == nil || !s.Repos.Can(ctx, actor, r, repo.Read) {
		return domain.Err(domain.ErrNotFound, "repo.not_found", "repository not found")
	}
	if r.IsArchived {
		return domain.Err(domain.ErrConflict, "repo.archived", "this Repository is archived")
	}
	if err := r.ReadOnlyErr(); err != nil {
		return err
	}
	if !s.Repos.Can(ctx, actor, r, repo.Write) {
		return domain.Err(domain.ErrDenied, "repo.write_required", "you need write access to this Repository")
	}
	return nil
}

// CanSeeDrafts reports whether the actor has write access.
func (s *Service) CanSeeDrafts(ctx context.Context, actor *store.UserRow, r *domain.Repo) bool {
	return actor != nil && s.Repos.Can(ctx, actor, r, repo.Write)
}

// ValidTag checks a tag against ref-name rules and the length cap.
func ValidTag(tag string) bool {
	return tag != "" && len(tag) <= MaxTag && repo.ValidBranch(tag) && strings.TrimSpace(tag) == tag
}

func notFound() error {
	return domain.Err(domain.ErrNotFound, "release.not_found", "release not found")
}

func isHex40(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func (s *Service) resolveTarget(r *domain.Repo, target string) (sha string, err error) {
	if target == "" {
		target = r.DefaultBranch
	}
	rd := s.Engine.Reader(r.OwnerID, r.ID)
	if isHex40(target) {
		sha, _, err = rd.ResolveRev(target)
	} else {
		var kind string
		sha, kind, err = rd.ResolveRev("refs/heads/" + target)
		if err == nil && kind != "branch" {
			err = gitengine.ErrRevNotFound
		}
	}
	if err != nil || sha == "" {
		return "", domain.Err(domain.ErrInvalid, "release.target_invalid", "the target must be an existing branch or a full commit SHA")
	}
	return sha, nil
}

func (s *Service) tagSHA(r *domain.Repo, tag string) (string, bool) {
	sha, kind, err := s.Engine.Reader(r.OwnerID, r.ID).ResolveRev("refs/tags/" + tag)
	if err != nil || sha == "" || kind != "tag" {
		return "", false
	}
	return sha, true
}

func (s *Service) audit(ctx context.Context, q *store.Q, actor *store.UserRow, action string, x *store.ReleaseRow, now time.Time) error {
	id := ""
	if actor != nil {
		id = actor.ID
	}
	return q.WriteAudit(ctx, store.AuditEntry{ActorID: id, Action: action, Subject: x.RepoID + "/" + x.Tag}, now)
}

// publishInTx makes x public inside tx: resolves or creates the tag (the ref update is the last
// step so a failure stores nothing), stores target_sha/published_at, emits release.published.
func (s *Service) publishInTx(ctx context.Context, q *store.Q, actor *store.UserRow, r *domain.Repo, x *store.ReleaseRow, now time.Time) (*gitengine.Command, error) {
	var cmd *gitengine.Command
	var create bool
	if sha, ok := s.tagSHA(r, x.Tag); ok {
		x.TargetSHA, x.TagCreatedByRelease = sha, false
	} else {
		sha, err := s.resolveTarget(r, x.TargetRef)
		if err != nil {
			return nil, err
		}
		if s.Protect != nil && actor != nil {
			if err := s.Protect.CheckTagOp(ctx, r, actor.ID, x.Tag, "create"); err != nil {
				return nil, domain.Err(domain.ErrConflict, "release.tag_protected", "the tag is protected")
			}
		}
		x.TargetSHA, x.TagCreatedByRelease, create = sha, true, true
		cmd = &gitengine.Command{Ref: "refs/tags/" + x.Tag, Old: zero, New: sha}
	}
	x.Draft, x.PublishedAt = false, &now
	if err := q.UpdateRelease(ctx, x, now); err != nil {
		return nil, err
	}
	assets, _ := q.AssetsOfRelease(ctx, x.ID)
	names := make([]string, 0, len(assets))
	for _, a := range assets {
		names = append(names, a.Name)
	}
	author := "clawhammer"
	if actor != nil {
		author = actor.Username
	}
	if err := q.InsertEvent(ctx, "release.published", r.OwnerID, r.ID, x.AuthorID, event.ReleaseData{
		ReleaseID: x.ID, Tag: x.Tag, Title: x.Title, Prerelease: x.Prerelease, TargetSHA: x.TargetSHA, Author: author, Assets: names,
		HTMLURL: s.BaseURL + "/" + r.Owner + "/" + r.Name + "/releases/tag/" + x.Tag,
	}, now); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, q, actor, "release.publish", x, now); err != nil {
		return nil, err
	}
	if create {
		if err := s.Engine.UpdateRef(r.OwnerID, r.ID, cmd.Ref, "", cmd.New); err != nil {
			return nil, err
		}
	}
	return cmd, nil
}

func (s *Service) afterPublish(ctx context.Context, r *domain.Repo, actor *store.UserRow, x *store.ReleaseRow, cmd *gitengine.Command) {
	if cmd != nil {
		s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{*cmd})
	}
	if s.OnPublish != nil {
		s.OnPublish(ctx, r, x)
	}
}

func validLatest(m string) bool {
	return m == "" || m == LatestAuto || m == LatestPin || m == LatestNever
}

func checkText(title, notes string) error {
	if len(title) > MaxTitle {
		return domain.Err(domain.ErrInvalid, "release.title_too_long", "title is limited to 255 bytes")
	}
	if len(notes) > MaxNotes {
		return domain.Err(domain.ErrInvalid, "release.notes_too_long", "notes are limited to 128 KiB")
	}
	return nil
}

// Create creates a draft or publishes at once.
func (s *Service) Create(ctx context.Context, actor *store.UserRow, r *domain.Repo, in CreateInput) (*View, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return nil, err
	}
	in.Tag = strings.TrimSpace(in.Tag)
	if !ValidTag(in.Tag) {
		return nil, domain.Err(domain.ErrInvalid, "release.tag_invalid", "invalid tag name")
	}
	if !validLatest(in.MakeLatest) {
		return nil, domain.Err(domain.ErrInvalid, "release.latest_invalid", "make_latest must be auto, pin or never")
	}
	if err := checkText(in.Title, in.Notes); err != nil {
		return nil, err
	}
	pre := false
	if in.Prerelease != nil {
		pre = *in.Prerelease
	} else if v, ok := semver.Parse(in.Tag); ok && v.Prerelease() {
		pre = true
	}
	mode := in.MakeLatest
	if mode == "" {
		mode = LatestAuto
	}
	if mode == LatestPin && (in.Draft || pre) {
		return nil, domain.Err(domain.ErrInvalid, "release.latest_invalid", "only a published, non-pre-release Release can be pinned")
	}
	title := in.Title
	if title == "" {
		title = in.Tag
	}
	targetRef := in.Target
	if _, exists := s.tagSHA(r, in.Tag); exists {
		targetRef = ""
	}
	if in.Via == "" {
		in.Via = "api"
	}
	x := &store.ReleaseRow{RepoID: r.ID, Tag: in.Tag, TargetRef: targetRef, Title: title, Notes: in.Notes, Draft: true, Prerelease: pre,
		LatestMode: LatestAuto, AuthorID: actor.ID, AuthorKind: map[bool]string{true: "agent", false: "user"}[actor.IsAgent()], CreatedVia: in.Via, SourceRunID: in.SourceRunID}
	if targetRef != "" || in.Draft {
		// validate the target early so a bad draft is rejected; a draft resolves nothing at publish-less time
		if targetRef != "" && !in.Draft {
			if _, err := s.resolveTarget(r, targetRef); err != nil {
				return nil, err
			}
		}
	}
	var cmd *gitengine.Command
	now := s.now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.InsertRelease(ctx, x, now); err != nil {
			if store.IsUniqueViolation(err) {
				return domain.Err(domain.ErrConflict, "release.tag_taken", "a Release for this tag already exists")
			}
			return err
		}
		if err := s.audit(ctx, q, actor, "release.create", x, now); err != nil {
			return err
		}
		if in.Draft {
			return nil
		}
		var err error
		if cmd, err = s.publishInTx(ctx, q, actor, r, x, now); err != nil {
			return err
		}
		if mode != LatestAuto {
			return s.setMode(ctx, q, x, mode, now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !x.Draft {
		s.afterPublish(ctx, r, actor, x, cmd)
	}
	return s.view(ctx, r, x), nil
}

func (s *Service) setMode(ctx context.Context, q *store.Q, x *store.ReleaseRow, mode string, now time.Time) error {
	if mode == LatestPin {
		if err := q.ClearPin(ctx, x.RepoID); err != nil {
			return err
		}
	}
	x.LatestMode = mode
	return q.UpdateRelease(ctx, x, now)
}

// Update edits a Release; draft=false publishes, draft=true unpublishes.
func (s *Service) Update(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag string, in UpdateInput) (*View, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return nil, err
	}
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return nil, err
	}
	if in.MakeLatest != nil && (!validLatest(*in.MakeLatest) || *in.MakeLatest == "") {
		return nil, domain.Err(domain.ErrInvalid, "release.latest_invalid", "make_latest must be auto, pin or never")
	}
	title, notes := x.Title, x.Notes
	if in.Title != nil {
		title = *in.Title
	}
	if in.Notes != nil {
		notes = *in.Notes
	}
	if err := checkText(title, notes); err != nil {
		return nil, err
	}
	wasDraft := x.Draft
	newTag, newTarget := x.Tag, x.TargetRef
	if in.Tag != nil && *in.Tag != x.Tag {
		if !wasDraft {
			return nil, domain.Err(domain.ErrConflict, "release.tag_immutable", "the tag of a published Release cannot change")
		}
		newTag = strings.TrimSpace(*in.Tag)
		if !ValidTag(newTag) {
			return nil, domain.Err(domain.ErrInvalid, "release.tag_invalid", "invalid tag name")
		}
	}
	if in.Target != nil && *in.Target != x.TargetRef {
		if !wasDraft {
			return nil, domain.Err(domain.ErrConflict, "release.tag_immutable", "the target of a published Release cannot change")
		}
		newTarget = *in.Target
	}
	var cmd *gitengine.Command
	now := s.now()
	published := false
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		x.Title, x.Notes, x.Tag, x.TargetRef = title, notes, newTag, newTarget
		if in.Prerelease != nil {
			x.Prerelease = *in.Prerelease
			if x.Prerelease && x.LatestMode == LatestPin {
				x.LatestMode = LatestAuto
			}
		}
		switch {
		case in.Draft != nil && !*in.Draft && wasDraft:
			if _, exists := s.tagSHA(r, x.Tag); exists {
				x.TargetRef = ""
			}
			var err error
			if cmd, err = s.publishInTx(ctx, q, actor, r, x, now); err != nil {
				return err
			}
			published = true
		case in.Draft != nil && *in.Draft && !wasDraft:
			x.Draft, x.PublishedAt = true, nil
			if x.LatestMode == LatestPin {
				x.LatestMode = LatestAuto
			}
			if err := q.UpdateRelease(ctx, x, now); err != nil {
				return err
			}
			if err := s.audit(ctx, q, actor, "release.unpublish", x, now); err != nil {
				return err
			}
		default:
			if err := q.UpdateRelease(ctx, x, now); err != nil {
				if store.IsUniqueViolation(err) {
					return domain.Err(domain.ErrConflict, "release.tag_taken", "a Release for this tag already exists")
				}
				return err
			}
			if err := s.audit(ctx, q, actor, "release.edit", x, now); err != nil {
				return err
			}
		}
		if in.MakeLatest != nil {
			if *in.MakeLatest == LatestPin && (x.Draft || x.Prerelease) {
				return domain.Err(domain.ErrInvalid, "release.latest_invalid", "only a published, non-pre-release Release can be pinned")
			}
			return s.setMode(ctx, q, x, *in.MakeLatest, now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if published {
		s.afterPublish(ctx, r, actor, x, cmd)
	}
	return s.view(ctx, r, x), nil
}

// Delete removes a Release and its assets; deleteTag also removes the tag (only if the Release
// created it or the caller is an admin). A protected tag refuses and the Release stays.
func (s *Service) Delete(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag string, deleteTag bool) error {
	if err := s.writer(ctx, actor, r); err != nil {
		return err
	}
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return err
	}
	var tagCmd *gitengine.Command
	if deleteTag {
		if sha, ok := s.tagSHA(r, x.Tag); ok {
			if !x.TagCreatedByRelease && !s.Repos.Can(ctx, actor, r, repo.Admin) {
				return domain.Err(domain.ErrDenied, "repo.admin_required", "only an admin can delete a tag the Release did not create")
			}
			if s.Protect != nil {
				if err := s.Protect.CheckTagOp(ctx, r, actor.ID, x.Tag, "delete"); err != nil {
					return domain.Err(domain.ErrConflict, "release.tag_protected", "the tag is protected; the Release was not deleted")
				}
			}
			tagCmd = &gitengine.Command{Ref: "refs/tags/" + x.Tag, Old: sha, New: zero}
		}
	}
	keys, _ := s.Store.Q().AssetBlobKeysOfRelease(ctx, x.ID)
	now := s.now()
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteRelease(ctx, x.ID); err != nil {
			return err
		}
		if err := s.audit(ctx, q, actor, "release.delete", x, now); err != nil {
			return err
		}
		if tagCmd != nil {
			return s.Engine.UpdateRef(r.OwnerID, r.ID, tagCmd.Ref, tagCmd.Old, "")
		}
		return nil
	})
	if err != nil {
		return err
	}
	if tagCmd != nil {
		s.Repos.PushAccepted(ctx, r, actor.ID, []gitengine.Command{*tagCmd})
	}
	if s.Blobs != nil {
		for _, k := range keys {
			_ = s.Blobs.Delete(ctx, k)
		}
	}
	return nil
}

// byTag loads by tag, falling back to a ULID id when no tag has that name. Drafts are only for writers
// (the caller has already passed writer(); public reads use Get).
func (s *Service) byTag(ctx context.Context, r *domain.Repo, tag string) (*store.ReleaseRow, error) {
	q := s.Store.Q()
	x, err := q.ReleaseByTag(ctx, r.ID, tag)
	if err != nil && len(tag) == 26 {
		x, err = q.ReleaseByID(ctx, r.ID, tag)
	}
	return x, err
}

// Get returns one Release; drafts are a uniform 404 below write access.
func (s *Service) Get(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag string) (*View, error) {
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return nil, notFound()
	}
	if x.Draft && !s.CanSeeDrafts(ctx, actor, r) {
		return nil, notFound()
	}
	return s.view(ctx, r, x), nil
}

// Latest returns the computed latest Release or not found.
func (s *Service) Latest(ctx context.Context, r *domain.Repo) (*View, error) {
	rows, err := s.Store.Q().LatestCandidates(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	x := PickLatest(rows)
	if x == nil {
		return nil, notFound()
	}
	v := s.view(ctx, r, x)
	return v, nil
}

// List returns a page of Releases (drafts first for writers).
func (s *Service) List(ctx context.Context, actor *store.UserRow, r *domain.Repo, offset, limit int) ([]*View, error) {
	rows, err := s.Store.Q().ListReleases(ctx, r.ID, s.CanSeeDrafts(ctx, actor, r), offset, limit)
	if err != nil {
		return nil, err
	}
	cands, _ := s.Store.Q().LatestCandidates(ctx, r.ID)
	latest := PickLatest(cands)
	out := make([]*View, 0, len(rows))
	for _, x := range rows {
		v := s.viewWith(r, x)
		v.Latest = latest != nil && latest.ID == x.ID
		out = append(out, v)
	}
	return out, nil
}

// Counts returns the published count and, for writers, drafts too.
func (s *Service) Counts(ctx context.Context, actor *store.UserRow, r *domain.Repo) int {
	p, d, err := s.Store.Q().ReleaseCounts(ctx, r.ID)
	if err != nil {
		return 0
	}
	if s.CanSeeDrafts(ctx, actor, r) {
		return p + d
	}
	return p
}

func (s *Service) viewWith(r *domain.Repo, x *store.ReleaseRow) *View {
	v := &View{ReleaseRow: x}
	if !x.Draft {
		sha, ok := s.tagSHA(r, x.Tag)
		v.TagMissing = !ok
		v.TagMoved = ok && x.TargetSHA != "" && sha != x.TargetSHA
	}
	return v
}

func (s *Service) view(ctx context.Context, r *domain.Repo, x *store.ReleaseRow) *View {
	v := s.viewWith(r, x)
	if !x.Draft && !x.Prerelease {
		if cands, err := s.Store.Q().LatestCandidates(ctx, r.ID); err == nil {
			if l := PickLatest(cands); l != nil && l.ID == x.ID {
				v.Latest = true
			}
		}
	}
	return v
}

// Import stores a Release read from another host (M18): original timestamps and notes, created_via
// "migration", the author's provenance. It is silent: no tag is created, no Event, no archive build.
// A Release whose tag is not in the imported history becomes a draft. The returned bool says whether a
// new row was made (false: the tag already had a Release, which is left untouched).
func (s *Service) Import(ctx context.Context, r *domain.Repo, in store.ImportedRelease) (string, bool, error) {
	in.Tag = strings.TrimSpace(in.Tag)
	if !ValidTag(in.Tag) {
		return "", false, domain.Err(domain.ErrInvalid, "release.tag_invalid", "invalid tag name")
	}
	if len(in.Notes) > MaxNotes {
		in.Notes = in.Notes[:MaxNotes]
	}
	if len(in.Title) > MaxTitle {
		in.Title = in.Title[:MaxTitle]
	}
	if in.Title == "" {
		in.Title = in.Tag
	}
	in.TargetSHA, _ = s.tagSHA(r, in.Tag)
	var id string
	created := true
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		var err error
		id, err = q.ImportRelease(ctx, r.ID, in)
		return err
	})
	if store.IsUniqueViolation(err) {
		x, gerr := s.Store.Q().ReleaseByTag(ctx, r.ID, in.Tag)
		if gerr != nil {
			return "", false, gerr
		}
		return x.ID, false, nil
	}
	return id, created, err
}

// ImportAsset stores one asset of an imported Release, streaming it into the blob store; an
// existing asset of that name is replaced so a retry never duplicates.
func (s *Service) ImportAsset(ctx context.Context, r *domain.Repo, tag, name, contentType string, size int64, body io.Reader, uploaderID string) error {
	_, err := s.upload(ctx, uploaderID, r, tag, UploadInput{Name: name, ContentType: contentType, Body: body, Declared: size, Replace: true})
	return err
}
