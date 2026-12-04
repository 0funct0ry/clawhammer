package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Asset limits (config keys releases.*).
const (
	DefaultMaxAssetSize  = int64(2) << 30
	DefaultMaxAssets     = 100
	MaxConcurrentUploads = 3
	StaleUploadAge       = time.Hour
	ChecksumsName        = "checksums.txt"
	replacePrefix        = ".replace-"
)

var errTooBig = errors.New("asset too large")

// AssetView is an asset with its derived fields. Generated assets (checksums.txt) have no row.
type AssetView struct {
	*store.AssetRow
	Generated bool
}

type uploads struct {
	mu sync.Mutex
	n  map[string]int
}

func (u *uploads) acquire(id string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.n == nil {
		u.n = map[string]int{}
	}
	if u.n[id] >= MaxConcurrentUploads {
		return false
	}
	u.n[id]++
	return true
}

func (u *uploads) release(id string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.n[id]--; u.n[id] <= 0 {
		delete(u.n, id)
	}
}

// ValidAssetName applies the name rules: 1-255 bytes, UTF-8, no / \ NUL or control characters,
// not . or .., already trimmed.
func ValidAssetName(n string) bool {
	if n == "" || len(n) > 255 || !utf8.ValidString(n) || n == "." || n == ".." || strings.TrimSpace(n) != n {
		return false
	}
	for _, r := range n {
		if r == '/' || r == '\\' || r == 0 || r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// AssetKey is the blob key of an asset; it never contains the user-supplied name.
func AssetKey(repoID, releaseID, assetID string) string {
	return "releases/" + repoID + "/" + releaseID + "/" + assetID
}

type limitedHash struct {
	r   io.Reader
	h   interface{ Write([]byte) (int, error) }
	n   int64
	max int64
}

func (l *limitedHash) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	l.n += int64(n)
	if l.max > 0 && l.n > l.max {
		return 0, errTooBig
	}
	_, _ = l.h.Write(p[:n])
	return n, err
}

func (s *Service) maxAsset() int64 {
	if s.MaxAssetSize > 0 {
		return s.MaxAssetSize
	}
	return DefaultMaxAssetSize
}

func (s *Service) maxAssets() int {
	if s.MaxAssets > 0 {
		return s.MaxAssets
	}
	return DefaultMaxAssets
}

// UploadInput describes one upload.
type UploadInput struct {
	Name, ContentType string
	Body              io.Reader
	Declared          int64 // -1 when unknown
	Replace           bool
	SourceArtifactID  string
}

// Upload streams an asset into the blob store. The row is inserted as uploading and flipped to
// available after the blob is stored, so a crash never publishes a half-asset.
func (s *Service) Upload(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag string, in UploadInput) (*AssetView, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return nil, err
	}
	return s.upload(ctx, actor.ID, r, tag, in)
}

func (s *Service) upload(ctx context.Context, uploader string, r *domain.Repo, tag string, in UploadInput) (*AssetView, error) {
	if !ValidAssetName(in.Name) {
		return nil, domain.Err(domain.ErrInvalid, "release.asset_name_invalid", "invalid asset name")
	}
	if in.Declared > s.maxAsset() {
		return nil, domain.Err(domain.ErrTooLarge, "release.asset_too_large", "the asset exceeds the size limit")
	}
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return nil, err
	}
	if !s.up.acquire(uploader) {
		return nil, domain.Err(domain.ErrUnavailable, "release.too_many_uploads", "too many concurrent uploads")
	}
	defer s.up.release(uploader)
	q := s.Store.Q()
	old, oerr := q.AssetByName(ctx, x.ID, in.Name)
	if oerr == nil && !in.Replace {
		return nil, domain.Err(domain.ErrConflict, "release.asset_exists", "an asset with that name already exists")
	}
	if oerr == nil && old.State == store.AssetUploading {
		return nil, domain.Err(domain.ErrConflict, "release.asset_exists", "an upload with that name is in progress")
	}
	if n, _ := q.CountAssets(ctx, x.ID); oerr != nil && n >= s.maxAssets() {
		return nil, domain.Err(domain.ErrConflict, "release.too_many_assets", fmt.Sprintf("a Release holds at most %d assets", s.maxAssets()))
	}
	ct := in.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	row := &store.AssetRow{ReleaseID: x.ID, Name: in.Name, ContentType: ct, UploaderID: uploader, SourceArtifactID: in.SourceArtifactID}
	row.ID = domain.NewID()
	row.BlobKey = AssetKey(r.ID, x.ID, row.ID)
	if oerr == nil {
		row.Name = replacePrefix + row.ID // swapped in atomically at the end
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.InsertAsset(ctx, row, s.now()) }); err != nil {
		if store.IsUniqueViolation(err) {
			return nil, domain.Err(domain.ErrConflict, "release.asset_exists", "an asset with that name already exists")
		}
		return nil, err
	}
	fail := func(err error) (*AssetView, error) {
		_ = s.Blobs.Delete(context.WithoutCancel(ctx), row.BlobKey)
		_ = s.Store.Tx(context.WithoutCancel(ctx), func(q *store.Q) error { return q.DeleteAsset(ctx, row.ID) })
		if errors.Is(err, errTooBig) {
			return nil, domain.Err(domain.ErrTooLarge, "release.asset_too_large", "the asset exceeds the size limit")
		}
		return nil, err
	}
	h := sha256.New()
	lr := &limitedHash{r: in.Body, h: h, max: s.maxAsset()}
	size, err := s.Blobs.PutStream(ctx, row.BlobKey, lr, in.Declared)
	if err != nil {
		return fail(err)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	var oldKey string
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if oerr == nil {
			oldKey = old.BlobKey
			if err := q.DeleteAsset(ctx, old.ID); err != nil {
				return err
			}
			if err := q.RenameAsset(ctx, row.ID, in.Name); err != nil {
				return err
			}
		}
		return q.FinishAsset(ctx, row.ID, size, sum)
	})
	if err != nil {
		return fail(err)
	}
	if oldKey != "" {
		_ = s.Blobs.Delete(ctx, oldKey)
	}
	row.Name, row.Size, row.SHA256, row.State = in.Name, size, sum, store.AssetAvailable
	_ = s.Store.Tx(ctx, func(q *store.Q) error {
		return s.audit(ctx, q, nil, "release.asset_upload", &store.ReleaseRow{RepoID: r.ID, Tag: x.Tag}, s.now())
	})
	return &AssetView{AssetRow: row}, nil
}

// RenameAsset changes an asset name.
func (s *Service) RenameAsset(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag, id, name string) (*AssetView, error) {
	if err := s.writer(ctx, actor, r); err != nil {
		return nil, err
	}
	if !ValidAssetName(name) {
		return nil, domain.Err(domain.ErrInvalid, "release.asset_name_invalid", "invalid asset name")
	}
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return nil, err
	}
	a, err := s.Store.Q().AssetByID(ctx, x.ID, id)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error { return q.RenameAsset(ctx, a.ID, name) })
	if store.IsUniqueViolation(err) {
		return nil, domain.Err(domain.ErrConflict, "release.asset_exists", "an asset with that name already exists")
	}
	if err != nil {
		return nil, err
	}
	a.Name = name
	return &AssetView{AssetRow: a}, nil
}

// DeleteAsset removes an asset and its blob.
func (s *Service) DeleteAsset(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag, id string) error {
	if err := s.writer(ctx, actor, r); err != nil {
		return err
	}
	x, err := s.byTag(ctx, r, tag)
	if err != nil {
		return err
	}
	a, err := s.Store.Q().AssetByID(ctx, x.ID, id)
	if err != nil {
		return err
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteAsset(ctx, a.ID); err != nil {
			return err
		}
		return s.audit(ctx, q, actor, "release.asset_delete", x, s.now())
	}); err != nil {
		return err
	}
	_ = s.Blobs.Delete(ctx, a.BlobKey)
	return nil
}

// Assets lists a Release's available assets plus the generated checksums.txt pseudo-asset (when no
// real asset has that name and there is at least one real asset).
func (s *Service) Assets(ctx context.Context, x *store.ReleaseRow) ([]*AssetView, error) {
	rows, err := s.Store.Q().AssetsOfRelease(ctx, x.ID)
	if err != nil {
		return nil, err
	}
	out := make([]*AssetView, 0, len(rows)+1)
	real := false
	for _, a := range rows {
		out = append(out, &AssetView{AssetRow: a})
		if a.Name == ChecksumsName {
			real = true
		}
	}
	if !real && len(rows) > 0 {
		body := Checksums(rows)
		sum := sha256.Sum256([]byte(body))
		out = append(out, &AssetView{AssetRow: &store.AssetRow{ReleaseID: x.ID, Name: ChecksumsName, Size: int64(len(body)),
			SHA256: hex.EncodeToString(sum[:]), ContentType: "text/plain; charset=utf-8"}, Generated: true})
	}
	return out, nil
}

// Checksums renders the sha256sum-format body: "<hex>  <name>\n", sorted by name.
func Checksums(rows []*store.AssetRow) string {
	sorted := append([]*store.AssetRow(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	var b strings.Builder
	for _, a := range sorted {
		if a.Name == ChecksumsName {
			continue
		}
		b.WriteString(a.SHA256 + "  " + a.Name + "\n")
	}
	return b.String()
}

// SweepUploads deletes uploading rows older than an hour together with their blobs.
func (s *Service) SweepUploads(ctx context.Context) (int, error) {
	rows, err := s.Store.Q().StaleUploads(ctx, s.now().Add(-StaleUploadAge), 200)
	if err != nil {
		return 0, err
	}
	for _, a := range rows {
		_ = s.Blobs.Delete(ctx, a.BlobKey)
		if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteAsset(ctx, a.ID) }); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}

// FindAsset resolves a download: the Release by tag (drafts only for writers), then the asset by name.
// A generated checksums.txt is returned with Generated set and no blob.
func (s *Service) FindAsset(ctx context.Context, actor *store.UserRow, r *domain.Repo, tag, name string) (*store.ReleaseRow, *AssetView, error) {
	x, err := s.Store.Q().ReleaseByTag(ctx, r.ID, tag)
	if err != nil || (x.Draft && !s.CanSeeDrafts(ctx, actor, r)) {
		return nil, nil, domain.Err(domain.ErrNotFound, "release.not_found", "release not found")
	}
	a, err := s.Store.Q().AssetByName(ctx, x.ID, name)
	if err == nil && a.State == store.AssetAvailable {
		return x, &AssetView{AssetRow: a}, nil
	}
	if name == ChecksumsName {
		list, err := s.Assets(ctx, x)
		if err == nil {
			for _, v := range list {
				if v.Generated {
					return x, v, nil
				}
			}
		}
	}
	return nil, nil, domain.Err(domain.ErrNotFound, "release.asset_not_found", "asset not found")
}
