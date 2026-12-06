// Package principal manages Users and their personal accounts, first-run
// setup, registration and invites (SPEC §4.4, §6.1, §6.4).
package principal

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Setting keys.
const (
	SettingSetupComplete = "setup_complete"
	SettingServerURL     = "server.url"
)

// InviteTTL is how long an invite link stays valid.
const InviteTTL = 7 * 24 * time.Hour

// Service holds user-management logic.
type Service struct {
	Store        *store.Store
	Now          func() time.Time
	Registration string // open | invite | closed (read through RegistrationMode, changed through SetRegistration)
	PasswordMin  int

	regMu sync.RWMutex
}

// RegistrationMode is the live registration policy: open, invite or closed.
func (s *Service) RegistrationMode() string {
	s.regMu.RLock()
	defer s.regMu.RUnlock()
	return s.Registration
}

// SetRegistration changes the registration policy of the running server (admin settings).
func (s *Service) SetRegistration(mode string) {
	s.regMu.Lock()
	s.Registration = mode
	s.regMu.Unlock()
}

// New builds a Service.
func New(s *store.Store, registration string, passwordMin int) *Service {
	return &Service{Store: s, Now: time.Now, Registration: registration, PasswordMin: passwordMin}
}

// SetupComplete reports whether first-run setup has finished.
func (s *Service) SetupComplete(ctx context.Context) (bool, error) {
	_, ok, err := s.Store.Q().GetSetting(ctx, SettingSetupComplete)
	return ok, err
}

// PublicURL returns the public base URL chosen during setup ("" when unset).
func (s *Service) PublicURL(ctx context.Context) string {
	v, _, _ := s.Store.Q().GetSetting(ctx, SettingServerURL)
	return v
}

type newUser struct {
	username, displayName, email, password string
	admin                                  bool
}

func (s *Service) prepare(n newUser) (id, hash string, err error) {
	n.username = strings.ToLower(strings.TrimSpace(n.username))
	if err = domain.ValidateSlug(n.username); err != nil {
		return
	}
	if err = auth.ValidatePassword(n.password, s.PasswordMin); err != nil {
		return
	}
	hash, err = auth.HashPassword(n.password)
	return domain.NewID(), hash, err
}

func (s *Service) create(ctx context.Context, q *store.Q, n newUser) (*store.UserRow, error) {
	n.username = strings.ToLower(strings.TrimSpace(n.username))
	email, err := domain.NormalizeEmail(n.email)
	if err != nil {
		return nil, err
	}
	id, hash, err := s.prepare(n)
	if err != nil {
		return nil, err
	}
	dn := strings.TrimSpace(n.displayName)
	if dn == "" {
		dn = n.username
	}
	if err := q.CreateUser(ctx, id, n.username, dn, email, hash, n.admin, s.Now()); err != nil {
		return nil, err
	}
	return q.UserByID(ctx, id)
}

// CompleteSetup creates the first site admin and marks setup done, atomically.
// publicURL is stored when non-empty. A second call returns ErrConflict.
func (s *Service) CompleteSetup(ctx context.Context, username, email, password, publicURL string) (*store.UserRow, error) {
	if publicURL != "" && !strings.HasPrefix(publicURL, "http://") && !strings.HasPrefix(publicURL, "https://") {
		return nil, domain.Err(domain.ErrInvalid, "setup.bad_url", "public URL must start with http:// or https://")
	}
	var u *store.UserRow
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if _, done, err := q.GetSetting(ctx, SettingSetupComplete); err != nil {
			return err
		} else if done {
			return domain.Err(domain.ErrConflict, "setup.already_done", "setup has already been completed")
		}
		var err error
		if u, err = s.create(ctx, q, newUser{username: username, email: email, password: password, admin: true}); err != nil {
			return err
		}
		if publicURL != "" {
			if err := q.SetSetting(ctx, SettingServerURL, strings.TrimRight(publicURL, "/")); err != nil {
				return err
			}
		}
		if err := q.SetSetting(ctx, SettingSetupComplete, "1"); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: u.ID, Action: "setup.complete", Subject: u.Username}, s.Now())
	})
	return u, err
}

// AdminCreateUser creates a User on behalf of an admin (CLI or API).
func (s *Service) AdminCreateUser(ctx context.Context, actorID, username, email, password string, admin bool) (*store.UserRow, error) {
	var u *store.UserRow
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		var err error
		if u, err = s.create(ctx, q, newUser{username: username, email: email, password: password, admin: admin}); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "user.create", Subject: u.Username}, s.Now())
	})
	return u, err
}

// Register creates a User via public registration according to auth.registration.
func (s *Service) Register(ctx context.Context, username, email, password, inviteToken string) (*store.UserRow, error) {
	if done, err := s.SetupComplete(ctx); err != nil {
		return nil, err
	} else if !done {
		return nil, domain.Err(domain.ErrDenied, "setup.required", "setup is not complete")
	}
	if s.RegistrationMode() == "closed" {
		return nil, domain.Err(domain.ErrDenied, "registration.closed", "registration is closed")
	}
	var u *store.UserRow
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		var iv *store.Invite
		if inviteToken != "" || s.RegistrationMode() == "invite" {
			var err error
			iv, err = q.InviteByHash(ctx, auth.HashToken(inviteToken))
			if err != nil || iv.UsedAt != nil || !iv.ExpiresAt.After(s.Now()) {
				return domain.Err(domain.ErrDenied, "registration.invite_invalid", "this invite link is invalid, used or expired")
			}
			if iv.Email != "" && !strings.EqualFold(iv.Email, strings.TrimSpace(email)) {
				return domain.Err(domain.ErrDenied, "registration.invite_email", "this invite is for a different email address")
			}
		}
		var err error
		if u, err = s.create(ctx, q, newUser{username: username, email: email, password: password}); err != nil {
			return err
		}
		if iv != nil {
			if ok, err := q.ConsumeInvite(ctx, iv.ID, u.ID, s.Now()); err != nil {
				return err
			} else if !ok {
				return domain.Err(domain.ErrDenied, "registration.invite_invalid", "this invite link is invalid, used or expired")
			}
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: u.ID, Action: "user.register", Subject: u.Username}, s.Now())
	})
	return u, err
}

// InviteInfo describes an invite for listings; the token is shown only at creation.
type InviteInfo struct {
	ID        string     `json:"id"`
	Email     string     `json:"email,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
}

// CreateInvite makes an invite and returns its single-use token.
func (s *Service) CreateInvite(ctx context.Context, actorID, email string) (token string, info InviteInfo, err error) {
	if email != "" {
		if email, err = domain.NormalizeEmail(email); err != nil {
			return "", info, err
		}
	}
	token, hash, err := auth.NewToken()
	if err != nil {
		return "", info, err
	}
	now := s.Now()
	id := domain.NewID()
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.CreateInvite(ctx, id, hash, email, actorID, now, now.Add(InviteTTL)); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "invite.create", Subject: id}, now)
	})
	return token, InviteInfo{ID: id, Email: email, CreatedAt: now, ExpiresAt: now.Add(InviteTTL)}, err
}

// InviteValid reports whether a token can still be redeemed (for the register page).
func (s *Service) InviteValid(ctx context.Context, token string) bool {
	iv, err := s.Store.Q().InviteByHash(ctx, auth.HashToken(token))
	return err == nil && iv.UsedAt == nil && iv.ExpiresAt.After(s.Now())
}

// ListInvites lists invites, newest first.
func (s *Service) ListInvites(ctx context.Context) ([]InviteInfo, error) {
	ivs, err := s.Store.Q().ListInvites(ctx)
	out := make([]InviteInfo, 0, len(ivs))
	for _, iv := range ivs {
		out = append(out, InviteInfo{ID: iv.ID, Email: iv.Email, CreatedAt: iv.CreatedAt, ExpiresAt: iv.ExpiresAt, UsedAt: iv.UsedAt})
	}
	return out, err
}

// RevokeInvite deletes an invite.
func (s *Service) RevokeInvite(ctx context.Context, actorID, id string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteInvite(ctx, id); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "invite.revoke", Subject: id}, s.Now())
	})
}

// ListUsers lists every user.
func (s *Service) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := s.Store.Q().ListUsers(ctx)
	out := make([]domain.User, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.User)
	}
	return out, err
}

// Profile returns a user by username; email is omitted (public view).
func (s *Service) Profile(ctx context.Context, username string) (*domain.User, error) {
	u, err := s.Store.Q().UserByUsername(ctx, strings.ToLower(username))
	if err != nil {
		return nil, err
	}
	pub := u.User
	pub.Email = ""
	pub.Theme, pub.TabSize, pub.DiffView = "", 0, ""
	return &pub, nil
}

// SetDisabled disables or re-enables a user; the last active admin cannot be disabled.
func (s *Service) SetDisabled(ctx context.Context, actorID, username string, disabled bool) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		u, err := q.UserByUsername(ctx, strings.ToLower(username))
		if err != nil {
			return err
		}
		if disabled {
			if u.IsSiteAdmin {
				if n, err := q.CountAdmins(ctx); err != nil {
					return err
				} else if n <= 1 {
					return domain.Err(domain.ErrConflict, "user.last_admin", "cannot disable the last site admin")
				}
			}
			now := s.Now()
			if err := q.SetDisabled(ctx, u.ID, &now); err != nil {
				return err
			}
			if err := q.DeleteUserSessions(ctx, u.ID, ""); err != nil {
				return err
			}
			// Disabling a Sponsor pauses all their Agents until a new Sponsor is assigned (SPEC §14.1).
			ids, err := q.PauseAgentsOfSponsor(ctx, u.ID, "sponsor.disabled", now)
			if err != nil {
				return err
			}
			for _, id := range ids {
				if err := q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "agent.pause", Subject: id, Rule: "sponsor.disabled"}, now); err != nil {
					return err
				}
			}
		} else if err := q.SetDisabled(ctx, u.ID, nil); err != nil {
			return err
		}
		act := "user.enable"
		if disabled {
			act = "user.disable"
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: act, Subject: u.Username}, s.Now())
	})
}

// Promote makes a user a site admin.
func (s *Service) Promote(ctx context.Context, actorID, username string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		u, err := q.UserByUsername(ctx, strings.ToLower(username))
		if err != nil {
			return err
		}
		if err := q.SetAdmin(ctx, u.ID, true); err != nil {
			return err
		}
		return q.WriteAudit(ctx, store.AuditEntry{ActorID: actorID, Action: "user.promote", Subject: u.Username}, s.Now())
	})
}

// UpdateProfile changes the signed-in user's display name and email.
func (s *Service) UpdateProfile(ctx context.Context, userID, displayName, email string) (*store.UserRow, error) {
	e, err := domain.NormalizeEmail(email)
	if err != nil {
		return nil, err
	}
	displayName = strings.TrimSpace(displayName)
	if len(displayName) > 100 {
		return nil, domain.Err(domain.ErrInvalid, "profile.display_name", "display name is too long")
	}
	q := s.Store.Q()
	u, err := q.UserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if displayName == "" {
		displayName = u.Username
	}
	if err := q.UpdateProfile(ctx, userID, displayName, e); err != nil {
		return nil, err
	}
	return q.UserByID(ctx, userID)
}

// Rename changes the signed-in user's username (their personal namespace). The old name keeps
// redirecting for 90 days (SPEC §6.1).
func (s *Service) Rename(ctx context.Context, actor *store.UserRow, newName string) (*store.UserRow, error) {
	newName = strings.ToLower(strings.TrimSpace(newName))
	if err := domain.ValidateSlug(newName); err != nil {
		return nil, err
	}
	if newName == actor.Username {
		return actor, nil
	}
	now := time.Now()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if used, err := q.SlugInUse(ctx, newName, now); err != nil {
			return err
		} else if used {
			return domain.Err(domain.ErrConflict, "slug.taken", "that name is already taken")
		}
		return q.RenameUser(ctx, actor.ID, actor.Username, newName, now.Add(90*24*time.Hour))
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().UserByID(ctx, actor.ID)
}
