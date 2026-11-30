package api

import "time"

// Documentation types for the M16 endpoints (the handlers build gin.H maps; these mirror their shapes and are
// the single place the OpenAPI document learns them). TestOpenAPIGolden pins the result.

// WebhookDoc is a Webhook; the secret is never returned, only `secret_set`.
type WebhookDoc struct {
	ID                  string    `json:"id"`
	Scope               string    `json:"scope"`
	Name                string    `json:"name"`
	URL                 string    `json:"url"`
	Format              string    `json:"format"`
	ContentType         string    `json:"content_type"`
	SecretSet           bool      `json:"secret_set"`
	Events              []string  `json:"events"`
	BranchFilter        []string  `json:"branch_filter"`
	Active              bool      `json:"active"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	DisabledReason      string    `json:"disabled_reason"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// WebhookInput is the body of create and edit; `secret` is write-only.
type WebhookInput struct {
	Name         string   `json:"name,omitempty"`
	URL          string   `json:"url"`
	Format       string   `json:"format,omitempty"`
	ContentType  string   `json:"content_type,omitempty"`
	Events       []string `json:"events,omitempty"`
	BranchFilter []string `json:"branch_filter,omitempty"`
	Active       *bool    `json:"active,omitempty"`
	Secret       *string  `json:"secret,omitempty"`
}

// WebhookList is {items, next_cursor}.
type WebhookList struct {
	Items      []WebhookDoc `json:"items"`
	NextCursor string       `json:"next_cursor"`
}

// DeliveryDoc is one delivery; the detail form adds the request and response.
type DeliveryDoc struct {
	ID                  string            `json:"id"`
	WebhookID           string            `json:"webhook_id"`
	EventID             string            `json:"event_id"`
	EventType           string            `json:"event_type"`
	Attempt             int               `json:"attempt"`
	Status              string            `json:"status"`
	ResponseStatus      int               `json:"response_status"`
	Error               string            `json:"error"`
	LatencyMS           int               `json:"latency_ms"`
	RedeliveryOf        string            `json:"redelivery_of"`
	NextAttemptAt       *time.Time        `json:"next_attempt_at"`
	CreatedAt           time.Time         `json:"created_at"`
	RequestHeaders      map[string]string `json:"request_headers,omitempty"`
	RequestBody         string            `json:"request_body,omitempty"`
	ResponseHeaders     map[string]string `json:"response_headers,omitempty"`
	ResponseBodyExcerpt string            `json:"response_body_excerpt,omitempty"`
}

// DeliveryList is {items, next_cursor}.
type DeliveryList struct {
	Items      []DeliveryDoc `json:"items"`
	NextCursor string        `json:"next_cursor"`
}

// NotificationDoc is one inbox row.
type NotificationDoc struct {
	ID          string    `json:"id"`
	Repo        string    `json:"repo"`
	SubjectKind string    `json:"subject_kind"`
	SubjectRef  string    `json:"subject_ref"`
	Reason      string    `json:"reason"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	State       string    `json:"state"`
	Pinned      bool      `json:"pinned"`
	Actor       string    `json:"actor"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NotificationList is {items, next_cursor}.
type NotificationList struct {
	Items      []NotificationDoc `json:"items"`
	NextCursor string            `json:"next_cursor"`
}

// NotificationPatch is the body of PATCH /user/notifications/{id}.
type NotificationPatch struct {
	State  *string `json:"state,omitempty"`
	Pinned *bool   `json:"pinned,omitempty"`
}

// NotificationMark is the body of PUT /user/notifications.
type NotificationMark struct {
	State string `json:"state"`
}

// UnreadCount is the answer of GET /user/notifications/count.
type UnreadCount struct {
	Unread int `json:"unread"`
}

// NotificationSettings maps each reason to whether it is on.
type NotificationSettings struct {
	Reasons map[string]bool `json:"reasons"`
}

func hookOp(summary string, o Op) Op {
	o.Summary = summary
	o.Scopes = []string{"webhooks:write"}
	return o
}

// typed attaches request/response types, scopes, statuses and rule codes to rows of openapi_ops.go, keyed "METHOD /path".
var typed = func() map[string]Op {
	m := map[string]Op{
		"GET /events": {Summary: "Stream Events (Server-Sent Events)", Scopes: []string{"events:read"}, Errors: []string{"auth.required", "auth.scope", "events.replay_expired", "sse.too_many", "sse.per_principal", "sse.rate"},
			Query: []Param{{"repo", "owner/name, repeatable"}, {"owner", "only this owner"}, {"types", "comma list; a trailing * matches a prefix"}, {"since", "RFC 3339 time to replay from"}, {"last_event_id", "resume point for clients that cannot set Last-Event-ID"}}},
		"GET /user/notifications":         {Res: NotificationList{}, Paged: true, Query: []Param{{"state", "unread, read, done or all"}, {"reason", "filter by reason"}, {"repo", "owner/name"}, {"cursor", "pagination cursor"}, {"limit", "page size"}}, Errors: []string{"notification.state"}},
		"GET /user/notifications/count":   {Res: UnreadCount{}},
		"PUT /user/notifications":         {Req: NotificationMark{}, Errors: []string{"notification.state"}},
		"PATCH /user/notifications/{id}":  {Req: NotificationPatch{}, Res: NotificationDoc{}, Errors: []string{"notification.not_found", "notification.state"}},
		"GET /user/notification_settings": {Res: NotificationSettings{}},
		"PUT /user/notification_settings": {Req: NotificationSettings{}, Res: NotificationSettings{}, Errors: []string{"notification.reason"}},
	}
	for _, base := range []string{"/repos/{owner}/{name}", "/orgs/{org}"} {
		m["GET "+base+"/webhooks"] = hookOp("List Webhooks", Op{Res: WebhookList{}, Paged: true, Errors: []string{"webhook.admin_required"}})
		m["POST "+base+"/webhooks"] = hookOp("Create a Webhook", Op{Req: WebhookInput{}, Res: WebhookDoc{}, Status: 201, Errors: []string{"webhook.admin_required", "webhook.url", "webhook.url.private", "webhook.format", "webhook.limit"}})
		m["GET "+base+"/webhooks/{id}"] = hookOp("Get a Webhook", Op{Res: WebhookDoc{}, Errors: []string{"webhook.not_found"}})
		m["PATCH "+base+"/webhooks/{id}"] = hookOp("Edit a Webhook", Op{Req: WebhookInput{}, Res: WebhookDoc{}, Errors: []string{"webhook.not_found", "webhook.url", "webhook.url.private"}})
		m["DELETE "+base+"/webhooks/{id}"] = hookOp("Delete a Webhook", Op{Status: 204, Errors: []string{"webhook.not_found"}})
		m["POST "+base+"/webhooks/{id}/tests"] = hookOp("Send a test ping", Op{Res: DeliveryDoc{}, Status: 201})
		m["GET "+base+"/webhooks/{id}/deliveries"] = hookOp("List deliveries", Op{Res: DeliveryList{}, Paged: true, Query: []Param{{"cursor", "pagination cursor"}, {"limit", "page size"}}})
		m["GET "+base+"/webhooks/{id}/deliveries/{did}"] = hookOp("Get a delivery", Op{Res: DeliveryDoc{}, Errors: []string{"webhook.delivery_not_found"}})
		m["POST "+base+"/webhooks/{id}/deliveries/{did}/redeliver"] = hookOp("Redeliver", Op{Res: DeliveryDoc{}, Status: 201, Errors: []string{"webhook.delivery_not_found"}})
	}
	return m
}()
