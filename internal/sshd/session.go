package sshd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/gitengine"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
)

const helpLine = "clawhammer: only git-upload-pack, git-receive-pack, git-upload-archive and `clawhammer whoami` are available over SSH (no shell)."

// session serves one channel: it collects GIT_PROTOCOL, runs exactly one exec request and
// refuses everything else (pty, shell, subsystems, forwarding).
func (s *Server) session(ctx context.Context, ch ssh.Channel, reqs <-chan *ssh.Request, id *sshkey.Identity) {
	defer ch.Close()
	gitProtocol := ""
	started := false
	for req := range reqs {
		switch req.Type {
		case "env":
			var e struct{ Name, Value string }
			ok := ssh.Unmarshal(req.Payload, &e) == nil && e.Name == "GIT_PROTOCOL" && len(e.Value) <= 64
			if ok {
				gitProtocol = e.Value
			}
			_ = req.Reply(ok, nil)
		case "exec":
			var e struct{ Command string }
			if started || ssh.Unmarshal(req.Payload, &e) != nil {
				_ = req.Reply(false, nil)
				continue
			}
			started = true
			_ = req.Reply(true, nil)
			go func() {
				status := s.run(ctx, ch, id, e.Command, gitProtocol)
				_ = ch.CloseWrite()
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
				_ = ch.Close()
			}()
		case "shell":
			if started {
				_ = req.Reply(false, nil)
				continue
			}
			started = true
			_ = req.Reply(true, nil)
			go func() {
				_, _ = io.WriteString(ch.Stderr(), s.whoami(ctx, id)+"\r\n"+helpLine+"\r\n")
				_ = ch.CloseWrite()
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{1}))
				_ = ch.Close()
			}()
		default: // pty-req, subsystem, x11-req, auth-agent-req@openssh.com, window-change, ...
			_ = req.Reply(false, nil)
		}
	}
}

func fail(ch ssh.Channel, format string, a ...any) uint32 {
	_, _ = fmt.Fprintf(ch.Stderr(), "ERROR: "+format+"\n", a...)
	return 1
}

var (
	errNotFound  = errors.New("Repository not found.")
	errArchived  = errors.New("this Repository is archived and read-only")
	errMirror    = errors.New("repo.mirror_readonly: this Repository is a Mirror and is read-only")
	errMigrating = errors.New("repo.migrating: this Repository is still being migrated")
	errNoWrite   = errors.New("you do not have write access to this Repository")
	errPaused    = errors.New("agent.paused: this Agent is paused; its Sponsor must resume it")
	errKeyRO     = errors.New("this deploy key is read-only")
)

// run executes one exec request and returns the exit status.
func (s *Server) run(ctx context.Context, ch ssh.Channel, id *sshkey.Identity, command, gitProtocol string) uint32 {
	verb, arg, err := parseExec(command)
	if err != nil {
		_, _ = io.WriteString(ch.Stderr(), helpLine+"\n")
		return 1
	}
	if verb == cmdWhoami {
		_, _ = io.WriteString(ch, s.whoami(ctx, id)+"\n")
		return 0
	}
	owner, name, ok := repoPath(arg)
	if !ok {
		return fail(ch, "%v", errNotFound)
	}
	r, moved, err := s.deps.Repos.ResolveMoved(ctx, owner, name)
	if err != nil {
		return fail(ch, "%v", errNotFound)
	}
	write := verb == cmdReceivePack
	if err := s.authorize(ctx, id, r, write); err != nil {
		return fail(ch, "%v", err)
	}
	if moved {
		// SSH has no redirect; keep serving and tell the user the new path.
		_, _ = fmt.Fprintf(ch.Stderr(), "warning: repository moved to %s/%s; update your remote\n", r.Owner, r.Name)
	}
	switch verb {
	case cmdUploadPack:
		err = s.deps.Repos.Engine.ServeUploadPack(ctx, r.OwnerID, r.ID, gitProtocol, ch, ch)
	case cmdUploadArchive:
		err = s.deps.Repos.Engine.UploadArchive(ctx, r.OwnerID, r.ID, ch, ch)
	case cmdReceivePack:
		actor := "deploy:" + id.Key.ID
		if id.Owner != nil {
			actor = id.Owner.ID
		}
		err = s.deps.Repos.Engine.ServeReceivePack(ctx, r.OwnerID, r.ID, ch, ch, gitengine.Hooks{
			Check: s.deps.Protect.PushCheck(r, actor),
			Warn:  s.deps.Protect.PushWarn(r, actor),
			After: func(ctx context.Context, cmds []gitengine.Command) { s.deps.Repos.PushAccepted(ctx, r, actor, cmds) },
		})
	}
	if err != nil {
		s.deps.Log.Warn("ssh git request failed", "op", verb, "repo", r.ID, "key", id.Key.ID, "err", err)
		return fail(ch, "%s failed: %v", verb, userError(err))
	}
	return 0
}

// userError hides internals but keeps limit messages the pusher can act on.
func userError(err error) string {
	if errors.Is(err, gitengine.ErrPushTooLarge) {
		return err.Error()
	}
	return "internal error"
}

// authorize applies the permission check for the presented key. A Repository the key cannot
// see looks exactly like a missing one.
func (s *Server) authorize(ctx context.Context, id *sshkey.Identity, r *domain.Repo, write bool) error {
	sub := access.Subject{User: id.Owner}
	if id.Key.IsDeploy() {
		sub = access.Subject{Deploy: id.Key}
	}
	if id.Owner != nil && id.Owner.IsAgent() && s.deps.Policy.Locked(ctx, id.Owner.ID) != nil {
		return errPaused
	}
	ac := s.deps.Repos.Access
	if !ac.Effective(ctx, sub, r, access.Read).Allow {
		return errNotFound
	}
	if !write {
		return nil
	}
	d := access.Decision{}
	if id.Owner != nil && id.Owner.IsAgent() {
		d = ac.EffectiveCap(ctx, sub, r, access.Write, domain.CapPush)
	} else {
		d = ac.Effective(ctx, sub, r, access.Write)
	}
	switch {
	case d.Allow:
		return nil
	case d.Rule == "access.archived":
		return errArchived
	case d.Rule == "repo.mirror_readonly":
		return errMirror
	case d.Rule == "repo.migrating":
		return errMigrating
	case d.Rule == "access.deploy_key_read_only":
		return errKeyRO
	}
	return errNoWrite
}

// whoami describes the authenticated identity.
func (s *Server) whoami(ctx context.Context, id *sshkey.Identity) string {
	if id.Owner != nil {
		return fmt.Sprintf("Hi %s! You've authenticated with the key %q (%s).", id.Owner.Username, id.Key.Title, id.Key.Fingerprint)
	}
	scope := "read-only"
	if !id.Key.ReadOnly {
		scope = "read-write"
	}
	where := "a Repository"
	if r, err := s.deps.Repos.Store.Q().RepoByID(ctx, id.Key.RepoID); err == nil {
		where = r.Owner + "/" + r.Name
	}
	return fmt.Sprintf("Hi! You've authenticated with the %s deploy key %q for %s (%s).", scope, id.Key.Title, where, strings.TrimSpace(id.Key.Fingerprint))
}
