// Package webhook implements Repository and Organization Webhooks: configuration, matching,
// signed delivery with a retry schedule, auto-disable, test and redelivery (SPEC §17.3, M16 D6–D8).
package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/event"
	"github.com/0funct0ry/clawhammer/internal/event/bus"
	"github.com/0funct0ry/clawhammer/internal/netguard"
	"github.com/0funct0ry/clawhammer/internal/secret"
	"github.com/0funct0ry/clawhammer/internal/service/access"
	"github.com/0funct0ry/clawhammer/internal/service/eventstream"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Limits and schedule (SPEC §17.3).
const (
	MaxPerScope      = 20
	MaxURL           = 2048
	MaxBody          = 256 << 10
	ExcerptBytes     = 4 << 10
	Timeout          = 10 * time.Second
	MaxRedirects     = 3
	DisableAfter     = 50
	MaxRetryAfter    = 6 * time.Hour
	secretName       = "secret"
	secretScopeKind  = "webhook"
	signatureHeader  = "X-Clawhammer-Signature"
	hubSignatureAlso = "X-Hub-Signature-256"
)

// RetrySchedule is the wait before attempt n+1 (5 retries, 6 attempts).
var RetrySchedule = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour}

// Service manages and delivers Webhooks.
type Service struct {
	Store   *store.Store
	Access  *access.Service
	Box     *secret.Box
	Guard   *netguard.Guard
	Events  *eventstream.Service
	Bus     *bus.Bus
	Version string
	Log     *slog.Logger
	Now     func() time.Time
	MaxConc int
	// OnDisabled is called after a Webhook is auto-disabled (notifications hook, M16 slice 4).
	OnDisabled func(ctx context.Context, h *store.Webhook)

	wake     chan struct{}
	mu       sync.Mutex
	inflight map[string]bool
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Input is the editable part of a Webhook; Secret nil keeps the stored one, "" clears it.
type Input struct {
	Name, URL, Format, ContentType string
	Events, BranchFilter           []string
	Active                         *bool
	Secret                         *string
}

// Scope identifies where a Webhook lives.
type Scope struct {
	Kind string // repo|org
	ID   string
	Repo *domain.Repo
	Org  *domain.Org
}

func (s *Service) authorize(ctx context.Context, u *store.UserRow, sc Scope) error {
	deny := domain.Err(domain.ErrDenied, "webhook.admin_required", "you need admin rights to manage Webhooks here")
	if u == nil {
		return deny
	}
	switch sc.Kind {
	case "repo":
		if !s.Access.Can(ctx, u, sc.Repo, access.Admin) {
			return deny
		}
	case "org":
		role, err := s.Store.Q().OrgRole(ctx, sc.Org.ID, u.ID)
		if err != nil || (role != domain.OrgOwner && !u.IsSiteAdmin) {
			return deny
		}
	}
	return nil
}

func (s *Service) validate(ctx context.Context, in *Input) error {
	if in.Format == "" {
		in.Format = "json"
	}
	ok := false
	for _, f := range Formats {
		ok = ok || f == in.Format
	}
	if !ok {
		return domain.Err(domain.ErrInvalid, "webhook.format", "format must be json, slack, discord or mattermost")
	}
	if in.ContentType == "" {
		in.ContentType = "json"
	}
	if in.ContentType != "json" && in.ContentType != "form" {
		return domain.Err(domain.ErrInvalid, "webhook.content_type", "content_type must be json or form")
	}
	if len(in.URL) > MaxURL {
		return domain.Err(domain.ErrInvalid, "webhook.url", "URL is longer than 2048 characters")
	}
	if err := s.Guard.ValidateURL(ctx, in.URL); err != nil {
		if errors.Is(err, netguard.ErrPrivate) {
			return domain.Err(domain.ErrInvalid, "webhook.url.private", err.Error())
		}
		return domain.Err(domain.ErrInvalid, "webhook.url", err.Error())
	}
	if len(in.Events) == 0 {
		in.Events = []string{"*"}
	}
	return nil
}

func (s *Service) seal(id, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	ct, nonce, ver, err := s.Box.Seal(secretScopeKind, id, secretName, value)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(ver) + ":" + nonce + ":" + ct, nil
}

func (s *Service) open(h *store.Webhook) (string, error) {
	if h.SecretEnc == "" {
		return "", nil
	}
	p := strings.SplitN(h.SecretEnc, ":", 3)
	if len(p) != 3 {
		return "", errors.New("webhook: bad stored secret")
	}
	ver, _ := strconv.Atoi(p[0])
	return s.Box.Open(secretScopeKind, h.ID, secretName, p[2], p[1], ver)
}

func (s *Service) audit(ctx context.Context, q *store.Q, u *store.UserRow, sc Scope, action, subject string) error {
	org := ""
	if sc.Kind == "org" {
		org = sc.Org.ID
	} else if sc.Repo != nil && sc.Repo.OwnerKind == domain.OwnerOrg {
		org = sc.Repo.OwnerID
	}
	return q.WriteAudit(ctx, store.AuditEntry{ActorID: u.ID, Action: action, Subject: subject, OrgID: org}, s.now())
}

// Create adds a Webhook (admin of the Repository, or owner of the Organization).
func (s *Service) Create(ctx context.Context, u *store.UserRow, sc Scope, in Input) (*store.Webhook, error) {
	if err := s.authorize(ctx, u, sc); err != nil {
		return nil, err
	}
	if err := s.validate(ctx, &in); err != nil {
		return nil, err
	}
	id := domain.NewID()
	sec := ""
	if in.Secret != nil {
		sec = *in.Secret
	}
	enc, err := s.seal(id, sec)
	if err != nil {
		return nil, err
	}
	now := s.now()
	h := &store.Webhook{ID: id, ScopeKind: sc.Kind, ScopeID: sc.ID, Name: in.Name, URL: in.URL, Format: in.Format, ContentType: in.ContentType,
		SecretEnc: enc, SecretSet: sec != "", Events: in.Events, BranchFilter: in.BranchFilter, Active: true, CreatedBy: u.ID, CreatedAt: now, UpdatedAt: now}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		n, err := q.CountWebhooks(ctx, sc.Kind, sc.ID)
		if err != nil {
			return err
		}
		if n >= MaxPerScope {
			return domain.Err(domain.ErrConflict, "webhook.limit", "at most 20 Webhooks are allowed here")
		}
		if err := q.InsertWebhook(ctx, h); err != nil {
			return err
		}
		return s.audit(ctx, q, u, sc, "webhook.create", h.ID)
	})
	if err != nil {
		return nil, err
	}
	return h, nil
}

// Get loads a Webhook of the scope.
func (s *Service) Get(ctx context.Context, u *store.UserRow, sc Scope, id string) (*store.Webhook, error) {
	if err := s.authorize(ctx, u, sc); err != nil {
		return nil, err
	}
	h, err := s.Store.Q().WebhookByID(ctx, id)
	if err != nil || h.ScopeKind != sc.Kind || h.ScopeID != sc.ID {
		return nil, domain.Err(domain.ErrNotFound, "webhook.not_found", "webhook not found")
	}
	return h, nil
}

// List lists the scope's Webhooks.
func (s *Service) List(ctx context.Context, u *store.UserRow, sc Scope) ([]*store.Webhook, error) {
	if err := s.authorize(ctx, u, sc); err != nil {
		return nil, err
	}
	return s.Store.Q().ListWebhooks(ctx, sc.Kind, sc.ID)
}

// Update edits a Webhook; re-activating clears the auto-disable state.
func (s *Service) Update(ctx context.Context, u *store.UserRow, sc Scope, id string, in Input) (*store.Webhook, error) {
	h, err := s.Get(ctx, u, sc, id)
	if err != nil {
		return nil, err
	}
	if err := s.validate(ctx, &in); err != nil {
		return nil, err
	}
	h.Name, h.URL, h.Format, h.ContentType, h.Events, h.BranchFilter = in.Name, in.URL, in.Format, in.ContentType, in.Events, in.BranchFilter
	if in.Secret != nil {
		if h.SecretEnc, err = s.seal(h.ID, *in.Secret); err != nil {
			return nil, err
		}
		h.SecretSet = *in.Secret != ""
	}
	action := "webhook.update"
	if in.Active != nil {
		if *in.Active && !h.Active {
			h.ConsecutiveFailures, h.DisabledReason = 0, ""
			action = "webhook.enable"
		}
		h.Active = *in.Active
	}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.UpdateWebhook(ctx, h, s.now()); err != nil {
			return err
		}
		return s.audit(ctx, q, u, sc, action, h.ID)
	})
	return h, err
}

// Delete removes a Webhook.
func (s *Service) Delete(ctx context.Context, u *store.UserRow, sc Scope, id string) error {
	h, err := s.Get(ctx, u, sc, id)
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *store.Q) error {
		if err := q.DeleteWebhook(ctx, h.ID); err != nil {
			return err
		}
		return s.audit(ctx, q, u, sc, "webhook.delete", h.ID)
	})
}

// Deliveries lists a Webhook's delivery log, newest first.
func (s *Service) Deliveries(ctx context.Context, u *store.UserRow, sc Scope, id string, before time.Time, limit int) ([]*store.Delivery, error) {
	h, err := s.Get(ctx, u, sc, id)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return s.Store.Q().ListDeliveries(ctx, h.ID, before, limit)
}

// Delivery loads one delivery of a Webhook of the scope.
func (s *Service) Delivery(ctx context.Context, u *store.UserRow, sc Scope, id, deliveryID string) (*store.Delivery, error) {
	h, err := s.Get(ctx, u, sc, id)
	if err != nil {
		return nil, err
	}
	d, err := s.Store.Q().DeliveryByID(ctx, deliveryID)
	if err != nil || d.WebhookID != h.ID {
		return nil, domain.Err(domain.ErrNotFound, "webhook.delivery_not_found", "delivery not found")
	}
	return d, nil
}

// Sign returns the hex HMAC-SHA256 of body.
func Sign(secretValue string, body []byte) string {
	m := hmac.New(sha256.New, []byte(secretValue))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// ---- matching ----

func matchEvent(patterns []string, typ string) bool {
	for _, p := range patterns {
		if p == "*" || p == typ {
			return true
		}
		if strings.HasSuffix(p, "*") && strings.HasPrefix(typ, strings.TrimSuffix(p, "*")) {
			return true
		}
	}
	return false
}

func matchBranch(filter []string, typ string, data json.RawMessage) bool {
	if len(filter) == 0 || (typ != "push" && !strings.HasPrefix(typ, "pull.")) {
		return true
	}
	var d struct {
		Ref  string `json:"ref"`
		Base string `json:"base"`
	}
	_ = json.Unmarshal(data, &d)
	br := d.Base
	if typ == "push" {
		br = strings.TrimPrefix(d.Ref, "refs/heads/")
		if strings.HasPrefix(d.Ref, "refs/tags/") {
			return true // branch filters do not apply to tags
		}
	}
	if br == "" {
		return true
	}
	for _, g := range filter {
		if ok, _ := path.Match(g, br); ok {
			return true
		}
	}
	return false
}

// Enqueue creates one delivery per matching Webhook for e (idempotent on (webhook, event)).
func (s *Service) Enqueue(ctx context.Context, e store.Event) error {
	if e.RepoID == "" {
		return nil
	}
	q := s.Store.Q()
	r, err := q.RepoByID(ctx, e.RepoID)
	if err != nil {
		return nil
	}
	org := ""
	if r.OwnerKind == domain.OwnerOrg {
		org = r.OwnerID
	}
	hooks, err := q.ActiveWebhooksFor(ctx, r.ID, org)
	if err != nil {
		return err
	}
	var env *event.Envelope
	created := false
	for _, h := range hooks {
		if !matchEvent(h.Events, e.Type) {
			continue
		}
		if env == nil {
			actor := event.System
			if e.ActorID != "" {
				if p, err := q.PrincipalByID(ctx, e.ActorID); err == nil {
					actor = event.Actor{Slug: p.Slug, Kind: p.Kind}
				}
			}
			v := eventstream.BuildEnvelope(ctx, s.Events, e, r, actor)
			env = &v
		}
		if !matchBranch(h.BranchFilter, e.Type, env.Data) {
			continue
		}
		body, _, err := Render(h.Format, h.ContentType, *env)
		if err != nil || len(body) > MaxBody {
			continue
		}
		now := s.now()
		ok, err := q.InsertDelivery(ctx, &store.Delivery{ID: domain.NewID(), WebhookID: h.ID, EventID: e.ID, EventType: e.Type,
			Status: "pending", RequestBody: string(body), CreatedAt: now})
		if err != nil {
			return err
		}
		created = created || ok
	}
	if created {
		s.Kick()
	}
	return nil
}

// Kick wakes the worker.
func (s *Service) Kick() {
	if s.wake != nil {
		select {
		case s.wake <- struct{}{}:
		default:
		}
	}
}

// ---- sending ----

var redactedResponse = map[string]bool{"authorization": true, "set-cookie": true, "proxy-authenticate": true, "www-authenticate": true, "cookie": true}

func redact(h http.Header) string {
	m := map[string]string{}
	for k, v := range h {
		if redactedResponse[strings.ToLower(k)] {
			m[k] = "[redacted]"
			continue
		}
		m[k] = strings.Join(v, ", ")
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// send performs one HTTP attempt and fills the delivery's outcome fields; it never changes status.
// retryable tells whether a failure may be retried; wait is a server-requested delay (Retry-After).
func (s *Service) send(ctx context.Context, h *store.Webhook, d *store.Delivery) (ok, retryable bool, wait time.Duration) {
	sec, err := s.open(h)
	if err != nil {
		d.Error = "cannot decrypt the signing secret"
		return false, false, 0
	}
	ct := "application/json"
	if h.ContentType == "form" {
		ct = "application/x-www-form-urlencoded"
	}
	body := []byte(d.RequestBody)
	hdr := map[string]string{"Content-Type": ct, "User-Agent": "Clawhammer/" + s.Version,
		"X-Clawhammer-Event": d.EventType, "X-Clawhammer-Delivery": d.ID}
	if sec != "" {
		sig := "sha256=" + Sign(sec, body)
		hdr[signatureHeader], hdr[hubSignatureAlso] = sig, sig
	}
	hb, _ := json.Marshal(hdr)
	d.RequestHeaders = string(hb)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, strings.NewReader(d.RequestBody))
	if err != nil {
		d.Error = err.Error()
		return false, false, 0
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	start := s.now()
	res, err := s.Guard.Client(Timeout, MaxRedirects).Do(req)
	d.LatencyMS = int(s.now().Sub(start) / time.Millisecond)
	if err != nil {
		d.Error = err.Error()
		return false, !errors.Is(err, netguard.ErrPrivate) && !strings.Contains(err.Error(), "private or reserved"), 0
	}
	defer res.Body.Close()
	ex, _ := io.ReadAll(io.LimitReader(res.Body, ExcerptBytes))
	d.ResponseStatus, d.ResponseExcerpt, d.ResponseHeaders = res.StatusCode, string(ex), redact(res.Header)
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return true, false, 0
	case res.StatusCode == 429:
		if n, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && n > 0 {
			wait = min(time.Duration(n)*time.Second, MaxRetryAfter)
		}
		return false, true, wait
	case res.StatusCode == 408 || res.StatusCode >= 500:
		return false, true, 0
	}
	return false, false, 0
}

// Process attempts one due delivery and records the result, schedules a retry, or finalises it.
func (s *Service) Process(ctx context.Context, d *store.Delivery) error {
	q := s.Store.Q()
	h, err := q.WebhookByID(ctx, d.WebhookID)
	if err != nil {
		return nil
	}
	d.Attempt++
	d.NextAttemptAt = nil
	ok, retry, wait := s.send(ctx, h, d)
	manual := d.RedeliveryOf != "" || d.EventID == ""
	switch {
	case ok:
		d.Status, d.Error = "success", ""
		if h.ConsecutiveFailures != 0 {
			h.ConsecutiveFailures = 0
			if err := q.UpdateWebhook(ctx, h, s.now()); err != nil {
				return err
			}
		}
	case retry && !manual && d.Attempt <= len(RetrySchedule):
		d.Status = "retrying"
		w := RetrySchedule[d.Attempt-1]
		if wait > 0 {
			w = wait
		}
		t := s.now().Add(w)
		d.NextAttemptAt = &t
	default:
		d.Status = "failed"
		if !manual {
			if err := s.finalFailure(ctx, q, h); err != nil {
				return err
			}
		}
	}
	return q.UpdateDelivery(ctx, d)
}

func (s *Service) finalFailure(ctx context.Context, q *store.Q, h *store.Webhook) error {
	h.ConsecutiveFailures++
	if h.ConsecutiveFailures >= DisableAfter && h.Active {
		h.Active = false
		h.DisabledReason = fmt.Sprintf("disabled after %d consecutive failed deliveries", h.ConsecutiveFailures)
		err := s.Store.Tx(ctx, func(tq *store.Q) error {
			if err := tq.UpdateWebhook(ctx, h, s.now()); err != nil {
				return err
			}
			return tq.WriteAudit(ctx, store.AuditEntry{Action: "webhook.disable", Subject: h.ID, Rule: "webhook.auto_disabled"}, s.now())
		})
		if err == nil && s.OnDisabled != nil {
			s.OnDisabled(ctx, h)
		}
		return err
	}
	return q.UpdateWebhook(ctx, h, s.now())
}

// Test sends a webhook.ping synchronously (once, no retries, not counted) and returns the delivery.
func (s *Service) Test(ctx context.Context, u *store.UserRow, sc Scope, id string) (*store.Delivery, error) {
	h, err := s.Get(ctx, u, sc, id)
	if err != nil {
		return nil, err
	}
	data, _ := json.Marshal(event.Ping{Zen: "Keep it logically awesome.", WebhookID: h.ID})
	env := event.Envelope{ID: domain.NewID(), Type: "webhook.ping", Version: event.Version, At: s.now().UTC(), Actor: event.Actor{Slug: u.Username, Kind: "user"}, Data: data}
	if sc.Repo != nil {
		env.Owner, env.Repo = sc.Repo.Owner, sc.Repo.Owner+"/"+sc.Repo.Name
	} else if sc.Org != nil {
		env.Owner = sc.Org.Slug
	}
	body, _, err := Render(h.Format, h.ContentType, env)
	if err != nil {
		return nil, err
	}
	d := &store.Delivery{ID: domain.NewID(), WebhookID: h.ID, EventType: "webhook.ping", Status: "pending", RequestBody: string(body), CreatedAt: s.now()}
	if _, err := s.Store.Q().InsertDelivery(ctx, d); err != nil {
		return nil, err
	}
	if err := s.Process(ctx, d); err != nil {
		return nil, err
	}
	return s.Store.Q().DeliveryByID(ctx, d.ID)
}

// Redeliver re-sends a stored body once, with a freshly computed signature and no automatic retries.
func (s *Service) Redeliver(ctx context.Context, u *store.UserRow, sc Scope, id, deliveryID string) (*store.Delivery, error) {
	old, err := s.Delivery(ctx, u, sc, id, deliveryID)
	if err != nil {
		return nil, err
	}
	nd := &store.Delivery{ID: domain.NewID(), WebhookID: old.WebhookID, EventID: old.EventID, EventType: old.EventType, Status: "pending",
		RequestBody: old.RequestBody, RedeliveryOf: old.ID, CreatedAt: s.now()}
	err = s.Store.Tx(ctx, func(q *store.Q) error {
		if _, err := q.InsertDelivery(ctx, nd); err != nil {
			return err
		}
		return s.audit(ctx, q, u, sc, "webhook.redeliver", old.ID)
	})
	if err != nil {
		return nil, err
	}
	if err := s.Process(ctx, nd); err != nil {
		return nil, err
	}
	return s.Store.Q().DeliveryByID(ctx, nd.ID)
}

// ---- background ----

// Start runs the bus consumer and the delivery worker until ctx ends.
func (s *Service) Start(ctx context.Context) {
	s.wake = make(chan struct{}, 1)
	s.inflight = map[string]bool{}
	if s.MaxConc <= 0 {
		s.MaxConc = 4
	}
	sub := s.Bus.Subscribe()
	go func() {
		defer sub.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case e, ok := <-sub.C:
				if !ok {
					if sub.Dropped() { // fell behind: resubscribe; the outbox keeps what we missed only until retention
						sub = s.Bus.Subscribe()
						continue
					}
					return
				}
				if err := s.Enqueue(ctx, e); err != nil && s.Log != nil {
					s.Log.Error("webhook enqueue failed", "event", e.ID, "err", err)
				}
			}
		}
	}()
	go s.worker(ctx)
}

func (s *Service) worker(ctx context.Context) {
	sem := make(chan struct{}, s.MaxConc)
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.wake:
		}
		ds, err := s.Store.Q().DueDeliveries(ctx, s.now(), 50)
		if err != nil {
			continue
		}
		for _, d := range ds {
			s.mu.Lock()
			busy := s.inflight[d.WebhookID]
			if !busy {
				s.inflight[d.WebhookID] = true
			}
			s.mu.Unlock()
			if busy { // per-webhook concurrency 1
				continue
			}
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			go func(d *store.Delivery) {
				defer func() {
					<-sem
					s.mu.Lock()
					delete(s.inflight, d.WebhookID)
					s.mu.Unlock()
				}()
				if err := s.Process(ctx, d); err != nil && s.Log != nil {
					s.Log.Error("webhook delivery failed to record", "delivery", d.ID, "err", err)
				}
			}(d)
		}
	}
}
