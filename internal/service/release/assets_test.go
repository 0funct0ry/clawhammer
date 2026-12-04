package release

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func up(e *env, tag, name, body string, replace bool) (*AssetView, error) {
	return e.s.Upload(context.Background(), e.owner, e.repo, tag, UploadInput{Name: name, Body: strings.NewReader(body), Declared: int64(len(body)), Replace: replace})
}

func TestAssetUploadReplaceAndRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Draft: true}); err != nil {
		t.Fatal(err)
	}
	a, err := up(e, "v1.0.0", "app.tgz", "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("hello"))
	if a.Size != 5 || a.SHA256 != hex.EncodeToString(sum[:]) || a.State != store.AssetAvailable {
		t.Fatalf("%+v", a.AssetRow)
	}
	if _, err := up(e, "v1.0.0", "app.tgz", "x", false); !hasRule(err, "release.asset_exists") {
		t.Fatalf("duplicate: %v", err)
	}
	if err := e.st.Q().BumpDownloads(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	b, err := up(e, "v1.0.0", "app.tgz", "world!", true)
	if err != nil || b.Size != 6 {
		t.Fatalf("replace: %+v %v", b, err)
	}
	rel, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	list, _ := e.st.Q().AssetsOfRelease(ctx, rel.ID)
	if len(list) != 1 || list[0].Downloads != 0 || list[0].Size != 6 || list[0].Name != "app.tgz" {
		t.Fatalf("replace swaps and resets the counter: %+v", list)
	}
	if _, err := e.s.Blobs.Stat(ctx, a.BlobKey); err == nil {
		t.Fatal("old blob removed")
	}
	for _, n := range []string{"", ".", "..", "a/b", `a\b`, "a\x00b", "a\nb", " pad", strings.Repeat("x", 256), "\xff"} {
		if _, err := up(e, "v1.0.0", n, "x", false); !hasRule(err, "release.asset_name_invalid") {
			t.Errorf("name %q: %v", n, err)
		}
	}
}

func TestAssetSizeCapsAndCount(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, _ = e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Draft: true})
	e.s.MaxAssetSize = 10
	if _, err := e.s.Upload(ctx, e.owner, e.repo, "v1.0.0", UploadInput{Name: "big", Body: strings.NewReader("0123456789ab"), Declared: 12}); !hasRule(err, "release.asset_too_large") {
		t.Fatalf("declared: %v", err)
	}
	if _, err := e.s.Upload(ctx, e.owner, e.repo, "v1.0.0", UploadInput{Name: "big", Body: bytes.NewReader([]byte("0123456789abcdef")), Declared: -1}); !hasRule(err, "release.asset_too_large") {
		t.Fatalf("streamed: %v", err)
	}
	if items, _ := e.s.Blobs.List(ctx, "releases/"); len(items) != 0 {
		t.Fatalf("partial object deleted: %v", items)
	}
	rel, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	if n, _ := e.st.Q().CountAssets(ctx, rel.ID); n != 0 {
		t.Fatal("failed upload leaves no row")
	}
	e.s.MaxAssets = 2
	_, _ = up(e, "v1.0.0", "a", "1", false)
	_, _ = up(e, "v1.0.0", "b", "2", false)
	if _, err := up(e, "v1.0.0", "c", "3", false); !hasRule(err, "release.too_many_assets") {
		t.Fatalf("%v", err)
	}
}

func TestChecksumsAndDownloadLookup(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, _ = e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Draft: true})
	_, _ = up(e, "v1.0.0", "b.bin", "bb", false)
	_, _ = up(e, "v1.0.0", "a.bin", "a", false)
	rel, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	list, _ := e.s.Assets(ctx, rel)
	if len(list) != 3 || !list[2].Generated || list[2].Name != "checksums.txt" {
		t.Fatalf("pseudo row: %d", len(list))
	}
	ha, hb := sha256.Sum256([]byte("a")), sha256.Sum256([]byte("bb"))
	want := hex.EncodeToString(ha[:]) + "  a.bin\n" + hex.EncodeToString(hb[:]) + "  b.bin\n"
	rows, _ := e.st.Q().AssetsOfRelease(ctx, rel.ID)
	if got := Checksums(rows); got != want {
		t.Fatalf("sha256sum format:\n%s", got)
	}
	if _, _, err := e.s.FindAsset(ctx, nil, e.repo, "v1.0.0", "a.bin"); !hasRule(err, "release.not_found") {
		t.Fatalf("draft asset is 404 anonymously: %v", err)
	}
	if _, v, err := e.s.FindAsset(ctx, e.owner, e.repo, "v1.0.0", "checksums.txt"); err != nil || !v.Generated {
		t.Fatalf("%v", err)
	}
	_, _ = up(e, "v1.0.0", "checksums.txt", "mine", false)
	list, _ = e.s.Assets(ctx, rel)
	for _, v := range list {
		if v.Generated {
			t.Fatal("a real checksums.txt wins and the pseudo row is hidden")
		}
	}
}

func TestSweepStaleUploads(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, _ = e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Draft: true})
	rel, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	row := &store.AssetRow{ReleaseID: rel.ID, Name: "half", BlobKey: "releases/x/half"}
	_ = e.st.Tx(ctx, func(q *store.Q) error { return q.InsertAsset(ctx, row, time.Now().Add(-2*time.Hour)) })
	_ = e.s.Blobs.Put(ctx, row.BlobKey, []byte("partial"))
	if n, err := e.s.SweepUploads(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := e.s.Blobs.Stat(ctx, row.BlobKey); err == nil {
		t.Fatal("blob removed")
	}
}
