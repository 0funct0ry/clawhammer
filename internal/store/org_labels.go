package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// ListOrgLabels lists an Organization's labels by name.
func (q *Q) ListOrgLabels(ctx context.Context, orgID string) ([]domain.Label, error) {
	rows, err := q.rows(ctx, `SELECT id, name, color, description FROM org_labels WHERE org_id = ? ORDER BY name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Label{}
	for rows.Next() {
		var l domain.Label
		if err := rows.Scan(&l.ID, &l.Name, &l.Color, &l.Description); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// OrgLabelByName finds an Organization label case-insensitively.
func (q *Q) OrgLabelByName(ctx context.Context, orgID, name string) (*domain.Label, error) {
	var l domain.Label
	err := q.row(ctx, `SELECT id, name, color, description FROM org_labels WHERE org_id = ? AND lower(name) = lower(?)`, orgID, name).
		Scan(&l.ID, &l.Name, &l.Color, &l.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.Err(domain.ErrNotFound, "label.not_found", "no such label: "+name)
	}
	return &l, err
}

// CreateOrgLabel inserts a label; duplicate names conflict.
func (q *Q) CreateOrgLabel(ctx context.Context, orgID string, l *domain.Label) error {
	if _, err := q.exec(ctx, `INSERT INTO org_labels (id, org_id, name, color, description) VALUES (?, ?, ?, ?, ?)`, l.ID, orgID, l.Name, l.Color, l.Description); err != nil {
		if IsUniqueViolation(err) {
			return domain.Err(domain.ErrConflict, "label.exists", "a label with that name already exists")
		}
		return err
	}
	return nil
}

// UpdateOrgLabel rewrites a label.
func (q *Q) UpdateOrgLabel(ctx context.Context, orgID string, l *domain.Label) error {
	_, err := q.exec(ctx, `UPDATE org_labels SET name = ?, color = ?, description = ? WHERE id = ? AND org_id = ?`, l.Name, l.Color, l.Description, l.ID, orgID)
	if err != nil && IsUniqueViolation(err) {
		return domain.Err(domain.ErrConflict, "label.exists", "a label with that name already exists")
	}
	return err
}

// DeleteOrgLabel removes a label.
func (q *Q) DeleteOrgLabel(ctx context.Context, orgID, id string) error {
	_, err := q.exec(ctx, `DELETE FROM org_labels WHERE id = ? AND org_id = ?`, id, orgID)
	return err
}

// RepoOrgID returns the owning Organization's id of a Repository ("" for a personal one).
func (q *Q) RepoOrgID(ctx context.Context, repoID string) (string, error) {
	var id string
	err := q.row(ctx, `SELECT owner_id FROM repos WHERE id = ? AND owner_kind = 'org'`, repoID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}
