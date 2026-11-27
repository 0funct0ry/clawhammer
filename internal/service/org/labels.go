package org

import (
	"context"
	"regexp"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/store"
)

var labelColor = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

func cleanLabel(l *domain.Label) error {
	l.Name = strings.TrimSpace(l.Name)
	l.Color = strings.TrimPrefix(l.Color, "#")
	if l.Color == "" {
		l.Color = "888888"
	}
	if l.Name == "" || len(l.Name) > 50 || !labelColor.MatchString(l.Color) {
		return domain.Err(domain.ErrInvalid, "label.invalid", "a label needs a name (up to 50 characters) and a 6-digit hex color")
	}
	l.Color = strings.ToLower(l.Color)
	return nil
}

// Labels lists the Organization-wide labels.
func (s *Service) Labels(ctx context.Context, o *domain.Org) ([]domain.Label, error) {
	return s.Store.Q().ListOrgLabels(ctx, o.ID)
}

// CreateLabel adds an Organization-wide label (owners only). Names are unique case-insensitively.
func (s *Service) CreateLabel(ctx context.Context, actor *store.UserRow, o *domain.Org, l domain.Label) (*domain.Label, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can manage labels")
	}
	if err := cleanLabel(&l); err != nil {
		return nil, err
	}
	l.ID = domain.NewID()
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		if _, err := q.OrgLabelByName(ctx, o.ID, l.Name); err == nil {
			return domain.Err(domain.ErrConflict, "label.exists", "a label with that name already exists")
		}
		return q.CreateOrgLabel(ctx, o.ID, &l)
	})
	return &l, err
}

// UpdateLabel edits a label by name (owners only).
func (s *Service) UpdateLabel(ctx context.Context, actor *store.UserRow, o *domain.Org, name string, l domain.Label) (*domain.Label, error) {
	if !s.IsOwner(ctx, actor, o) {
		return nil, denied("only Organization owners can manage labels")
	}
	if err := cleanLabel(&l); err != nil {
		return nil, err
	}
	err := s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.OrgLabelByName(ctx, o.ID, name)
		if err != nil {
			return err
		}
		l.ID = cur.ID
		return q.UpdateOrgLabel(ctx, o.ID, &l)
	})
	return &l, err
}

// DeleteLabel removes a label by name (owners only).
func (s *Service) DeleteLabel(ctx context.Context, actor *store.UserRow, o *domain.Org, name string) error {
	if !s.IsOwner(ctx, actor, o) {
		return denied("only Organization owners can manage labels")
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		cur, err := q.OrgLabelByName(ctx, o.ID, name)
		if err != nil {
			return err
		}
		return q.DeleteOrgLabel(ctx, o.ID, cur.ID)
	})
}
