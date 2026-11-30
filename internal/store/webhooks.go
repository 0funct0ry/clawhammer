package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
)

// Webhook is one configured Webhook (secret material stays in SecretEnc, never serialised).
type Webhook struct {
	ID, ScopeKind, ScopeID, Name, URL, Format, ContentType string
	SecretEnc                                              string
	SecretSet                                              bool
	Events, BranchFilter                                   []string
	Active                                                 bool
	ConsecutiveFailures                                    int
	DisabledReason, CreatedBy                              string
	CreatedAt, UpdatedAt                                   time.Time
}

// Delivery is one attempt record (a row is reused across automatic retries).
type Delivery struct {
	ID, WebhookID, EventID, EventType string
	Attempt                           int
	Status                            string // pending|success|failed|retrying
	RequestHeaders, RequestBody       string
	ResponseStatus                    int
	ResponseHeaders, ResponseExcerpt  string
	Error                             string
	LatencyMS                         int
	RedeliveryOf                      string
	NextAttemptAt                     *time.Time
	CreatedAt                         time.Time
}

const hookCols = `id, scope_kind, scope_id, name, url, format, content_type, secret_enc, secret_set, events, branch_filter, active, consecutive_failures, disabled_reason, created_by, created_at, updated_at`

func scanHook(r interface{ Scan(...any) error }) (*Webhook, error) {
	var h Webhook
	var set, act int
	var ev, br string
	var c, u Time
	if err := r.Scan(&h.ID, &h.ScopeKind, &h.ScopeID, &h.Name, &h.URL, &h.Format, &h.ContentType, &h.SecretEnc, &set, &ev, &br, &act, &h.ConsecutiveFailures, &h.DisabledReason, &h.CreatedBy, &c, &u); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "webhook.not_found", "webhook not found")
		}
		return nil, err
	}
	h.SecretSet, h.Active, h.CreatedAt, h.UpdatedAt = set != 0, act != 0, c.T, u.T
	h.Events, h.BranchFilter = jsonList(ev), jsonList(br)
	return &h, nil
}

// InsertWebhook stores h (ID and timestamps are the caller's).
func (q *Q) InsertWebhook(ctx context.Context, h *Webhook) error {
	_, err := q.exec(ctx, `INSERT INTO webhooks (`+hookCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		h.ID, h.ScopeKind, h.ScopeID, h.Name, h.URL, h.Format, h.ContentType, h.SecretEnc, b2i(h.SecretSet),
		listJSON(h.Events), listJSON(h.BranchFilter), b2i(h.Active), h.ConsecutiveFailures, h.DisabledReason, h.CreatedBy, q.ts(h.CreatedAt), q.ts(h.UpdatedAt))
	return err
}

// UpdateWebhook rewrites every editable column of h.
func (q *Q) UpdateWebhook(ctx context.Context, h *Webhook, now time.Time) error {
	_, err := q.exec(ctx, `UPDATE webhooks SET name=?, url=?, format=?, content_type=?, secret_enc=?, secret_set=?, events=?, branch_filter=?, active=?, consecutive_failures=?, disabled_reason=?, updated_at=? WHERE id=?`,
		h.Name, h.URL, h.Format, h.ContentType, h.SecretEnc, b2i(h.SecretSet), listJSON(h.Events), listJSON(h.BranchFilter), b2i(h.Active), h.ConsecutiveFailures, h.DisabledReason, q.ts(now), h.ID)
	return err
}

// DeleteWebhook removes a Webhook and (by cascade) its deliveries.
func (q *Q) DeleteWebhook(ctx context.Context, id string) error {
	_, err := q.exec(ctx, `DELETE FROM webhooks WHERE id = ?`, id)
	return err
}

// WebhookByID loads one Webhook.
func (q *Q) WebhookByID(ctx context.Context, id string) (*Webhook, error) {
	return scanHook(q.row(ctx, `SELECT `+hookCols+` FROM webhooks WHERE id = ?`, id))
}

// ListWebhooks lists the Webhooks of one scope.
func (q *Q) ListWebhooks(ctx context.Context, kind, scopeID string) ([]*Webhook, error) {
	rs, err := q.rows(ctx, `SELECT `+hookCols+` FROM webhooks WHERE scope_kind = ? AND scope_id = ? ORDER BY created_at, id`, kind, scopeID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Webhook
	for rs.Next() {
		h, err := scanHook(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rs.Err()
}

// CountWebhooks counts a scope's Webhooks.
func (q *Q) CountWebhooks(ctx context.Context, kind, scopeID string) (int, error) {
	var n int
	err := q.row(ctx, `SELECT COUNT(*) FROM webhooks WHERE scope_kind = ? AND scope_id = ?`, kind, scopeID).Scan(&n)
	return n, err
}

// ActiveWebhooksFor lists active Webhooks of the Repository and of its owning Organization (orgID may be "").
func (q *Q) ActiveWebhooksFor(ctx context.Context, repoID, orgID string) ([]*Webhook, error) {
	rs, err := q.rows(ctx, `SELECT `+hookCols+` FROM webhooks WHERE active = 1 AND ((scope_kind = 'repo' AND scope_id = ?) OR (scope_kind = 'org' AND scope_id = ? AND ? <> '')) ORDER BY id`, repoID, orgID, orgID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Webhook
	for rs.Next() {
		h, err := scanHook(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rs.Err()
}

const delCols = `id, webhook_id, event_id, event_type, attempt, status, request_headers, request_body, response_status, response_headers, response_body_excerpt, error, latency_ms, redelivery_of, next_attempt_at, created_at`

func scanDelivery(r interface{ Scan(...any) error }) (*Delivery, error) {
	var d Delivery
	var next NullTime
	var c Time
	if err := r.Scan(&d.ID, &d.WebhookID, &d.EventID, &d.EventType, &d.Attempt, &d.Status, &d.RequestHeaders, &d.RequestBody, &d.ResponseStatus, &d.ResponseHeaders, &d.ResponseExcerpt, &d.Error, &d.LatencyMS, &d.RedeliveryOf, &next, &c); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.Err(domain.ErrNotFound, "webhook.delivery_not_found", "delivery not found")
		}
		return nil, err
	}
	d.CreatedAt = c.T
	d.NextAttemptAt = next.T
	return &d, nil
}

// InsertDelivery stores d; created is false when (webhook, event) already has a delivery (idempotent).
func (q *Q) InsertDelivery(ctx context.Context, d *Delivery) (created bool, err error) {
	r, err := q.exec(ctx, `INSERT INTO webhook_deliveries (`+delCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		d.ID, d.WebhookID, d.EventID, d.EventType, d.Attempt, d.Status, d.RequestHeaders, d.RequestBody, d.ResponseStatus, d.ResponseHeaders, d.ResponseExcerpt, d.Error, d.LatencyMS, d.RedeliveryOf, q.tsPtr(d.NextAttemptAt), q.ts(d.CreatedAt))
	if err != nil {
		return false, err
	}
	n, _ := r.RowsAffected()
	return n > 0, nil
}

// UpdateDelivery saves the outcome of an attempt.
func (q *Q) UpdateDelivery(ctx context.Context, d *Delivery) error {
	_, err := q.exec(ctx, `UPDATE webhook_deliveries SET attempt=?, status=?, request_headers=?, response_status=?, response_headers=?, response_body_excerpt=?, error=?, latency_ms=?, next_attempt_at=? WHERE id=?`,
		d.Attempt, d.Status, d.RequestHeaders, d.ResponseStatus, d.ResponseHeaders, d.ResponseExcerpt, d.Error, d.LatencyMS, q.tsPtr(d.NextAttemptAt), d.ID)
	return err
}

// DeliveryByID loads one delivery.
func (q *Q) DeliveryByID(ctx context.Context, id string) (*Delivery, error) {
	return scanDelivery(q.row(ctx, `SELECT `+delCols+` FROM webhook_deliveries WHERE id = ?`, id))
}

// ListDeliveries lists a Webhook's deliveries newest first; before is a created_at cursor (zero = none).
func (q *Q) ListDeliveries(ctx context.Context, webhookID string, before time.Time, limit int) ([]*Delivery, error) {
	query, args := `SELECT `+delCols+` FROM webhook_deliveries WHERE webhook_id = ?`, []any{webhookID}
	if !before.IsZero() {
		query += ` AND created_at < ?`
		args = append(args, q.ts(before))
	}
	rs, err := q.rows(ctx, query+` ORDER BY created_at DESC, id DESC LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Delivery
	for rs.Next() {
		d, err := scanDelivery(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rs.Err()
}

// DueDeliveries lists deliveries waiting to be sent: pending, or retrying with next_attempt_at <= now.
func (q *Q) DueDeliveries(ctx context.Context, now time.Time, limit int) ([]*Delivery, error) {
	rs, err := q.rows(ctx, `SELECT `+delCols+` FROM webhook_deliveries WHERE (status = 'pending' AND (next_attempt_at IS NULL OR next_attempt_at <= ?)) OR (status = 'retrying' AND next_attempt_at <= ?) ORDER BY created_at, id LIMIT ?`, q.ts(now), q.ts(now), limit)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []*Delivery
	for rs.Next() {
		d, err := scanDelivery(rs)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rs.Err()
}

// SweepDeliveries deletes finished deliveries older than cutoff.
func (q *Q) SweepDeliveries(ctx context.Context, cutoff time.Time) (int64, error) {
	r, err := q.exec(ctx, `DELETE FROM webhook_deliveries WHERE created_at < ? AND status IN ('success','failed')`, q.ts(cutoff))
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func jsonList(s string) []string {
	var out []string
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = []string{}
	}
	return out
}

func listJSON(l []string) string {
	if l == nil {
		l = []string{}
	}
	b, _ := json.Marshal(l)
	return string(b)
}
