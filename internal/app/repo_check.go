package app

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// RepoCheck runs the in-tree fsck on <owner>/<repo> and prints the outcome (SPEC §7.6); it returns an
// error when any problem is found, so the command exits non-zero.
func RepoCheck(ctx context.Context, cfg *config.Config, st *store.Store, slug string, out io.Writer) error {
	owner, name, ok := strings.Cut(slug, "/")
	if !ok || owner == "" || name == "" {
		return domain.Err(domain.ErrInvalid, "repo.path", "use <owner>/<repo>")
	}
	r, err := st.Q().RepoByPath(ctx, owner, name)
	if err != nil {
		return err
	}
	eng := gitengine.New(filepath.Join(cfg.Server.DataDir, "repos"), gitLimits(cfg))
	rep, err := eng.Fsck(r.OwnerID, r.ID)
	if err != nil {
		return err
	}
	for _, p := range rep.Problems {
		fmt.Fprintln(out, "error:", p)
	}
	if !rep.OK() {
		return fmt.Errorf("%s/%s: %d problem(s) found", owner, name, len(rep.Problems))
	}
	fmt.Fprintf(out, "%s/%s: ok (%d objects, %d refs)\n", owner, name, rep.Objects, rep.Refs)
	return nil
}
