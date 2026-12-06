package transport

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/protocol/packp"
	gt "github.com/go-git/go-git/v6/plumbing/transport"
	"github.com/go-git/go-git/v6/storage/filesystem"

	"github.com/0funct0ry/clawhammer/internal/gitengine/storage"
)

// Limits are the git.* push limits from SPEC §4.2. Zero means unlimited.
type Limits struct {
	MaxPushSize   int64
	MaxObjects    int64
	MaxObjectSize int64
}

// Command is one ref update of a push.
type Command struct {
	Ref, Old, New string
}

// IsDelete reports whether the command deletes the ref.
func (c Command) IsDelete() bool { return c.New == plumbing.ZeroHash.String() }

// Denial is a policy refusal rendered in the SPEC §7.4 format.
type Denial struct {
	Rule, Path, Detail, Help string
}

func (d *Denial) Error() string { return "push refused by clawhammer (" + d.Rule + ")" }

func (d *Denial) render(w io.Writer) {
	_, _ = fmt.Fprintf(w, "\xe2\x9c\x97 push refused by clawhammer\n  rule:    %s\n", d.Rule)
	if d.Path != "" {
		_, _ = fmt.Fprintf(w, "  path:    %s\n", d.Path)
	}
	_, _ = fmt.Fprintf(w, "  detail:  %s\n", d.Detail)
	if d.Help != "" {
		_, _ = fmt.Fprintf(w, "  help:    %s\n", d.Help)
	}
}

// Hooks are the in-process extension points of the pipeline (SPEC §7.4 steps 5 and 7).
type Hooks struct {
	// Evaluate runs after the pack is quarantined and connectivity is proven, before any ref
	// moves. Return a *Denial to refuse the push; any other error refuses it generically.
	Evaluate func(ctx context.Context, cmds []Command) error
	// Check is like Evaluate but also receives a view of the quarantined objects, for rules
	// that need ancestry, commit contents or signatures.
	Check func(ctx context.Context, cmds []Command, v *PushView) error
	// Warn returns notices printed in the push output without refusing the push (for example a Lease held by someone else).
	Warn func(ctx context.Context, cmds []Command, v *PushView) []string
	// After runs once the refs have moved, with the commands that were applied.
	After func(ctx context.Context, cmds []Command)
}

func toCommands(in []*packp.Command) []Command {
	out := make([]Command, 0, len(in))
	for _, c := range in {
		out = append(out, Command{Ref: c.Name.String(), Old: c.Old.String(), New: c.New.String()})
	}
	return out
}

// ReceivePack runs the receive-pack pipeline for one stateless push request:
// quarantine, limits, connectivity, evaluation, then accept (move objects into
// the main store and update refs under the Repository's ref lock) or reject
// (delete the quarantine so a failed push leaves no objects behind).
func ReceivePack(ctx context.Context, repo *storage.Repo, r io.Reader, w io.Writer, lim Limits, h Hooks) error {
	return receivePack(ctx, repo, r, w, lim, h, true)
}

// ServeReceivePack runs the same pipeline over one duplex stream (SSH): it advertises the
// references itself, then reads the commands and pack from the same stream.
func ServeReceivePack(ctx context.Context, repo *storage.Repo, r io.Reader, w io.Writer, lim Limits, h Hooks) error {
	return receivePack(ctx, repo, r, w, lim, h, false)
}

func receivePack(ctx context.Context, repo *storage.Repo, r io.Reader, w io.Writer, lim Limits, h Hooks, stateless bool) error {
	qn, err := repo.NewQuarantine()
	if err != nil {
		return err
	}
	committed := false
	var unlock func()
	var after *filesystem.Storage // the main-store handle the overlay switches to after Commit
	defer func() {
		if after != nil {
			_ = after.Close()
		}
		if unlock != nil {
			unlock()
		}
		if !committed {
			qn.Discard()
		}
	}()
	ov := qn.Storer()
	if lim.MaxPushSize > 0 {
		r = &limitReader{r: r, n: lim.MaxPushSize}
	}
	r = guardPack(r, lim.MaxObjects)
	var applied []Command

	pre := func(ctx context.Context, info *gt.PreReceiveInfo) error {
		cmds := toCommands(info.Commands)
		var tips []plumbing.Hash
		for _, c := range info.Commands {
			if !c.New.IsZero() {
				tips = append(tips, c.New)
			}
		}
		if st, err := qn.Stats(); err != nil {
			return err
		} else if lim.MaxObjects > 0 && st.Objects > lim.MaxObjects {
			return deny(info, &Denial{Rule: "pack.too_many_objects", Detail: fmt.Sprintf("the push has %d objects; the limit is %d", st.Objects, lim.MaxObjects)})
		} else if lim.MaxObjectSize > 0 && st.MaxObjectSize > lim.MaxObjectSize {
			return deny(info, &Denial{Rule: "pack.object_too_large", Detail: fmt.Sprintf("an object of %d bytes exceeds the limit of %d", st.MaxObjectSize, lim.MaxObjectSize)})
		}
		if err := qn.Connectivity(tips); err != nil {
			return deny(info, &Denial{Rule: "pack.missing_object", Detail: err.Error()})
		}
		if h.Evaluate != nil {
			if err := h.Evaluate(ctx, cmds); err != nil {
				var d *Denial
				if errors.As(err, &d) {
					return deny(info, d)
				}
				return err
			}
		}
		if h.Check != nil {
			if err := h.Check(ctx, cmds, newPushView(ov)); err != nil {
				var d *Denial
				if errors.As(err, &d) {
					return deny(info, d)
				}
				return err
			}
		}
		if h.Warn != nil {
			for _, w := range h.Warn(ctx, cmds, newPushView(ov)) {
				_, _ = fmt.Fprintf(info.Progress, "clawhammer: %s\n", w)
			}
		}
		unlock = repo.Lock()
		if err := qn.Commit(); err != nil {
			return err
		}
		committed = true
		after = repo.Storer()
		ov.SwitchToMain(after)
		return nil
	}
	post := func(ctx context.Context, info *gt.PostReceiveInfo) error {
		applied = toCommands(info.Commands)
		return nil
	}
	err = gt.ReceivePack(ctx, ov, io.NopCloser(r), nopCloser{w}, &gt.ReceivePackRequest{
		StatelessRPC: stateless,
		Hooks:        gt.ReceivePackHooks{PreReceive: pre, PostReceive: post},
	})
	if unlock != nil {
		unlock()
		unlock = nil
	}
	if len(applied) > 0 && h.After != nil {
		h.After(ctx, applied)
	}
	var d *Denial
	if errors.As(err, &d) {
		return nil // already reported to the client in the response body
	}
	return err
}

func deny(info *gt.PreReceiveInfo, d *Denial) error {
	d.render(info.Progress)
	return d
}
