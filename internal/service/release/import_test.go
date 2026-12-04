package release

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/0funct0ry/clawhammer/internal/store"
)

func TestImportKeepsTimestampsProvenanceAndStaysSilent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// the tag arrives with the imported history
	v, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Target: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(ctx, func(q *store.Q) error { return q.DeleteRelease(ctx, v.ID) }); err != nil {
		t.Fatal(err)
	}
	var before int
	_ = e.st.DB.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&before)

	created := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	pub := created.Add(time.Hour)
	prov := store.Provenance{Author: "octocat", AuthorID: "1", AuthorURL: "https://github.com/octocat", Provider: "github"}
	id, ok, err := e.s.Import(ctx, e.repo, store.ImportedRelease{Tag: "v1.0.0", Title: "One", Notes: "notes", AuthorID: e.owner.ID, Created: created, Published: &pub, Provenance: prov})
	if err != nil || !ok || id == "" {
		t.Fatalf("%v %v %q", err, ok, id)
	}
	x, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	if x.Draft || x.CreatedVia != "migration" || !x.CreatedAt.Equal(created) || x.PublishedAt == nil || !x.PublishedAt.Equal(pub) || x.TargetSHA != e.sha {
		t.Fatalf("%+v", x)
	}
	var author, provider string
	var imported int
	_ = e.st.DB.QueryRow(e.st.Rebind(`SELECT original_author, original_provider, imported FROM releases WHERE id=?`), id).Scan(&author, &provider, &imported)
	if author != "octocat" || provider != "github" || imported != 1 {
		t.Fatalf("%q %q %d", author, provider, imported)
	}
	var after int
	_ = e.st.DB.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&after)
	if after != before {
		t.Fatalf("an import must emit no Events (%d → %d)", before, after)
	}

	// a repeated import leaves the existing Release alone
	id2, ok, err := e.s.Import(ctx, e.repo, store.ImportedRelease{Tag: "v1.0.0", Title: "Changed", AuthorID: e.owner.ID, Created: created})
	if err != nil || ok || id2 != id {
		t.Fatalf("%v %v %q", err, ok, id2)
	}
	if x, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0"); x.Title != "One" {
		t.Fatal("the first import wins")
	}

	// a tag that is not in the history becomes a draft and creates no tag
	if _, _, err := e.s.Import(ctx, e.repo, store.ImportedRelease{Tag: "v9.9.9", Title: "Ghost tag", AuthorID: e.owner.ID, Created: created, Published: &pub}); err != nil {
		t.Fatal(err)
	}
	d, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v9.9.9")
	if !d.Draft {
		t.Fatal("a Release without its tag is imported as a draft")
	}
	if _, ok := e.s.tagSHA(e.repo, "v9.9.9"); ok {
		t.Fatal("import never creates a tag")
	}
	// an invalid tag is refused
	if _, _, err := e.s.Import(ctx, e.repo, store.ImportedRelease{Tag: "bad tag", AuthorID: e.owner.ID, Created: created}); err == nil {
		t.Fatal("invalid tag")
	}
}

func TestImportAssetReplacesOnRetry(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.s.Create(ctx, e.owner, e.repo, CreateInput{Tag: "v1.0.0", Target: "main"}); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"first", "second!"} {
		if err := e.s.ImportAsset(ctx, e.repo, "v1.0.0", "app.tgz", "application/gzip", int64(len(body)), strings.NewReader(body), e.owner.ID); err != nil {
			t.Fatal(err)
		}
	}
	x, _ := e.st.Q().ReleaseByTag(ctx, e.repo.ID, "v1.0.0")
	as, _ := e.st.Q().AssetsOfRelease(ctx, x.ID)
	if len(as) != 1 || as[0].Size != int64(len("second!")) {
		t.Fatalf("%+v", as)
	}
	if err := e.s.ImportAsset(ctx, e.repo, "v1.0.0", "../evil", "", 1, strings.NewReader("x"), e.owner.ID); err == nil {
		t.Fatal("bad asset names are refused")
	}
}
