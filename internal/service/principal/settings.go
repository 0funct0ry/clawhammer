package principal

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/auth"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// MaxAvatarBytes caps an uploaded avatar.
const MaxAvatarBytes = 512 * 1024

// UpdatePublicProfile sets bio, website and location (the display name and email go through UpdateProfile).
func (s *Service) UpdatePublicProfile(ctx context.Context, userID, bio, website, location string) error {
	bio, website, location = strings.TrimSpace(bio), strings.TrimSpace(website), strings.TrimSpace(location)
	if len(bio) > 500 || len(website) > 200 || len(location) > 100 {
		return domain.Err(domain.ErrInvalid, "profile.too_long", "bio (500), website (200) and location (100) have length limits")
	}
	if website != "" && !strings.HasPrefix(website, "http://") && !strings.HasPrefix(website, "https://") {
		return domain.Err(domain.ErrInvalid, "profile.website", "the website must start with http:// or https://")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetProfileFields(ctx, userID, bio, website, location) })
}

// SetPreferences stores theme (system, light, dark), tab size (2-8) and diff view (unified, split).
func (s *Service) SetPreferences(ctx context.Context, userID, theme string, tabSize int, diffView string) error {
	if theme != "system" && theme != "light" && theme != "dark" || tabSize < 2 || tabSize > 8 || diffView != "unified" && diffView != "split" {
		return domain.Err(domain.ErrInvalid, "prefs.invalid", "theme must be system, light or dark; tab size 2-8; diff view unified or split")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetPrefs(ctx, userID, theme, tabSize, diffView) })
}

// Sessions lists the user's active sessions.
func (s *Service) Sessions(ctx context.Context, userID string) ([]store.SessionInfo, error) {
	return s.Store.Q().ListSessions(ctx, userID, s.Now())
}

// RevokeSession signs one of the user's sessions out.
func (s *Service) RevokeSession(ctx context.Context, userID, id string) error {
	ok, err := s.Store.Q().DeleteSessionByID(ctx, userID, id)
	if err == nil && !ok {
		return domain.Err(domain.ErrNotFound, "session.not_found", "no such session")
	}
	return err
}

// Emails lists the primary address (verified) first, then the secondary ones.
func (s *Service) Emails(ctx context.Context, u *store.UserRow) ([]map[string]any, error) {
	rows, err := s.Store.Q().ListEmails(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	out := []map[string]any{{"id": "", "email": u.Email, "verified": true, "primary": true}}
	for _, e := range rows {
		out = append(out, map[string]any{"id": e.ID, "email": e.Email, "verified": e.Verified, "primary": false})
	}
	return out, nil
}

// AddEmail adds an unverified secondary address and returns its verification token. There is no mail sender yet,
// so the API hands the token back (see internal-docs/adr/QUESTIONS.md).
func (s *Service) AddEmail(ctx context.Context, u *store.UserRow, email string) (string, error) {
	e, err := domain.NormalizeEmail(email)
	if err != nil {
		return "", err
	}
	tok, hash, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if taken, err := q.EmailTaken(ctx, e); err != nil {
			return err
		} else if taken {
			return domain.Err(domain.ErrConflict, "email.taken", "that email is already registered")
		}
		return q.AddEmail(ctx, domain.NewID(), u.ID, e, hash, s.Now())
	})
	return tok, err
}

// VerifyEmail confirms a secondary address with its token.
func (s *Service) VerifyEmail(ctx context.Context, userID, token string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.VerifyEmail(ctx, userID, auth.HashToken(token), s.Now()) })
}

// RemoveEmail deletes a secondary address.
func (s *Service) RemoveEmail(ctx context.Context, userID, id string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if _, err := q.EmailByID(ctx, userID, id); err != nil {
			return err
		}
		return q.DeleteEmail(ctx, userID, id)
	})
}

// MakePrimaryEmail promotes a verified secondary address; the old primary becomes a secondary one.
func (s *Service) MakePrimaryEmail(ctx context.Context, u *store.UserRow, id string) error {
	return s.Store.Tx(ctx, func(q *store.Q) error {
		e, err := q.EmailByID(ctx, u.ID, id)
		if err != nil {
			return err
		}
		if !e.Verified {
			return domain.Err(domain.ErrInvalid, "email.unverified", "verify this address before making it primary")
		}
		return q.SwapPrimaryEmail(ctx, u.ID, id, u.Email, e.Email, s.Now())
	})
}

// SetAvatar stores an uploaded PNG, JPEG or GIF (empty data clears it).
func (s *Service) SetAvatar(ctx context.Context, userID string, data []byte) error {
	url := ""
	if len(data) > 0 {
		if len(data) > MaxAvatarBytes {
			return domain.Err(domain.ErrInvalid, "avatar.too_large", "the avatar must be 512 KB or smaller")
		}
		ct := http.DetectContentType(data)
		if ct != "image/png" && ct != "image/jpeg" && ct != "image/gif" {
			return domain.Err(domain.ErrInvalid, "avatar.type", "the avatar must be a PNG, JPEG or GIF image")
		}
		url = "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(data)
	}
	return s.Store.Tx(ctx, func(q *store.Q) error { return q.SetAvatar(ctx, userID, url) })
}

// AvatarBytes returns the avatar image and content type for a slug (ok false when none).
func (s *Service) AvatarBytes(ctx context.Context, slug string) ([]byte, string, bool) {
	v, err := s.Store.Q().Avatar(ctx, strings.ToLower(slug))
	if err != nil || !strings.HasPrefix(v, "data:") {
		return nil, "", false
	}
	head, body, ok := strings.Cut(strings.TrimPrefix(v, "data:"), ";base64,")
	if !ok {
		return nil, "", false
	}
	b, err := base64.StdEncoding.DecodeString(body)
	return b, head, err == nil
}

// DeleteAccount removes the user's account after the password is confirmed. It refuses when the user is the last site admin,
// still owns Repositories, or has activity that other records reference.
func (s *Service) DeleteAccount(ctx context.Context, u *store.UserRow, password string) error {
	if !auth.VerifyPassword(password, u.PasswordHash) {
		return domain.Err(domain.ErrDenied, "auth.invalid_credentials", "the password is not correct")
	}
	if u.IsSiteAdmin {
		if n, err := s.Store.Q().CountAdmins(ctx); err != nil || n <= 1 {
			return domain.Err(domain.ErrConflict, "account.last_admin", "you are the last site administrator; promote someone else first")
		}
	}
	if n, err := s.Store.Q().CountReposOwnedBy(ctx, u.ID); err != nil {
		return err
	} else if n > 0 {
		return domain.Err(domain.ErrConflict, "account.owns_repos", "transfer or delete your Repositories before deleting your account")
	}
	if err := s.Store.Tx(ctx, func(q *store.Q) error { return q.DeleteUserAccount(ctx, u.ID) }); err != nil {
		return domain.Err(domain.ErrConflict, "account.has_activity", "your account has Issues, comments or other activity that cannot be removed")
	}
	return nil
}
