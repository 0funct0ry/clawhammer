package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/output"
)

// HookScope selects where a Webhook lives: a Repository ("owner/name") or an Organization.
type HookScope struct{ Repo, Org string }

func (s HookScope) base() (string, error) {
	switch {
	case s.Repo != "" && s.Org != "":
		return "", errors.New("use either --repo or --org, not both")
	case s.Repo != "":
		o, n, err := SplitRepo(s.Repo)
		if err != nil {
			return "", err
		}
		return "/repos/" + esc(o) + "/" + esc(n), nil
	case s.Org != "":
		return "/orgs/" + esc(s.Org), nil
	}
	return "", errors.New("give --repo owner/name or --org <organization>")
}

// HookInfo mirrors a Webhook of the REST API (the secret is never returned).
type HookInfo struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	URL                 string   `json:"url"`
	Format              string   `json:"format"`
	ContentType         string   `json:"content_type"`
	SecretSet           bool     `json:"secret_set"`
	Events              []string `json:"events"`
	BranchFilter        []string `json:"branch_filter"`
	Active              bool     `json:"active"`
	ConsecutiveFailures int      `json:"consecutive_failures"`
	DisabledReason      string   `json:"disabled_reason"`
}

// DeliveryInfo mirrors a delivery.
type DeliveryInfo struct {
	ID             string `json:"id"`
	EventType      string `json:"event_type"`
	Attempt        int    `json:"attempt"`
	Status         string `json:"status"`
	ResponseStatus int    `json:"response_status"`
	Error          string `json:"error"`
	LatencyMS      int    `json:"latency_ms"`
	RedeliveryOf   string `json:"redelivery_of"`
	CreatedAt      string `json:"created_at"`
}

// HookInput carries the flags of create and edit; nil/empty fields are left unchanged on edit.
type HookInput struct {
	Name, URL, Format, ContentType *string
	Events, BranchFilter           *[]string
	Active                         *bool
	Secret                         *string
}

func (h HookInput) body() map[string]any {
	m := map[string]any{}
	set := func(k string, v any, ok bool) {
		if ok {
			m[k] = v
		}
	}
	if h.Name != nil {
		set("name", *h.Name, true)
	}
	if h.URL != nil {
		set("url", *h.URL, true)
	}
	if h.Format != nil {
		set("format", *h.Format, true)
	}
	if h.ContentType != nil {
		set("content_type", *h.ContentType, true)
	}
	if h.Events != nil {
		set("events", *h.Events, true)
	}
	if h.BranchFilter != nil {
		set("branch_filter", *h.BranchFilter, true)
	}
	if h.Active != nil {
		set("active", *h.Active, true)
	}
	if h.Secret != nil {
		set("secret", *h.Secret, true)
	}
	return m
}

// ReadSecret reads a signing secret from a file, or from stdin when it is piped. It never comes from argv; an
// interactive terminal is refused (there is no echo-less prompt without a terminal library, which needs an ADR).
func ReadSecret(file string, stdin io.Reader) (string, error) {
	var b []byte
	var err error
	if file != "" {
		if b, err = os.ReadFile(file); err != nil {
			return "", err
		}
	} else {
		if f, ok := stdin.(*os.File); ok {
			if st, e := f.Stat(); e == nil && st.Mode()&os.ModeCharDevice != 0 {
				return "", errors.New("pipe the secret on stdin or use --secret-file (it is never read from the command line)")
			}
		}
		if b, err = io.ReadAll(io.LimitReader(stdin, 4096)); err != nil {
			return "", err
		}
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// HookList lists Webhooks.
func HookList(ctx context.Context, hostFlag string, sc HookScope, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Items      []HookInfo `json:"items"`
		NextCursor string     `json:"next_cursor"`
	}
	if err := s.Client.Do(ctx, "GET", base+"/webhooks", nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Items))
		for _, h := range out.Items {
			st := "active"
			if !h.Active {
				st = "disabled"
			}
			rows = append(rows, []string{h.ID, st, h.Format, strings.Join(h.Events, ","), h.URL})
		}
		output.Table(w, []string{"ID", "STATUS", "FORMAT", "EVENTS", "URL"}, rows)
	})
}

// HookView prints one Webhook.
func HookView(ctx context.Context, hostFlag string, sc HookScope, id string, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var h HookInfo
	if err := s.Client.Do(ctx, "GET", base+"/webhooks/"+esc(id), nil, &h); err != nil {
		return err
	}
	return output.Print(w, o, h, func(w io.Writer) {
		fmt.Fprintf(w, "ID:        %s\nName:      %s\nURL:       %s\nFormat:    %s (%s)\nEvents:    %s\nBranches:  %s\nSecret:    %t\nActive:    %t\n", h.ID, h.Name, h.URL, h.Format, h.ContentType, strings.Join(h.Events, ", "), strings.Join(h.BranchFilter, ", "), h.SecretSet, h.Active)
		if h.DisabledReason != "" {
			fmt.Fprintf(w, "Disabled:  %s\n", h.DisabledReason)
		}
	})
}

// HookCreate creates a Webhook and prints it.
func HookCreate(ctx context.Context, hostFlag string, sc HookScope, in HookInput, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var h HookInfo
	if err := s.Client.Do(ctx, "POST", base+"/webhooks", in.body(), &h); err != nil {
		return err
	}
	return output.Print(w, o, h, func(w io.Writer) { fmt.Fprintf(w, "Created Webhook %s\n", h.ID) })
}

// HookEdit changes a Webhook; with in.Active true it also clears an auto-disable.
func HookEdit(ctx context.Context, hostFlag string, sc HookScope, id string, in HookInput, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	// PATCH replaces url/format/events, so start from the stored values
	var cur HookInfo
	if err := s.Client.Do(ctx, "GET", base+"/webhooks/"+esc(id), nil, &cur); err != nil {
		return err
	}
	body := map[string]any{"name": cur.Name, "url": cur.URL, "format": cur.Format, "content_type": cur.ContentType, "events": cur.Events, "branch_filter": cur.BranchFilter}
	for k, v := range in.body() {
		body[k] = v
	}
	var h HookInfo
	if err := s.Client.Do(ctx, "PATCH", base+"/webhooks/"+esc(id), body, &h); err != nil {
		return err
	}
	return output.Print(w, o, h, func(w io.Writer) { fmt.Fprintf(w, "Updated Webhook %s\n", h.ID) })
}

// HookDelete removes a Webhook.
func HookDelete(ctx context.Context, hostFlag string, sc HookScope, id string, w io.Writer) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", base+"/webhooks/"+esc(id), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "Deleted Webhook %s\n", id)
	return nil
}

// HookTest sends a ping and prints the outcome; a failed ping is a non-zero exit.
func HookTest(ctx context.Context, hostFlag string, sc HookScope, id string, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var d DeliveryInfo
	if err := s.Client.Do(ctx, "POST", base+"/webhooks/"+esc(id)+"/tests", nil, &d); err != nil {
		return err
	}
	if err := output.Print(w, o, d, func(w io.Writer) { printDelivery(w, d) }); err != nil {
		return err
	}
	if d.Status != "success" {
		return fmt.Errorf("the test delivery %s", d.Status)
	}
	return nil
}

func printDelivery(w io.Writer, d DeliveryInfo) {
	fmt.Fprintf(w, "%s  %s  HTTP %d  %d ms", d.ID, d.Status, d.ResponseStatus, d.LatencyMS)
	if d.Error != "" {
		fmt.Fprintf(w, "  %s", d.Error)
	}
	fmt.Fprintln(w)
}

// HookDeliveries lists a Webhook's recent deliveries.
func HookDeliveries(ctx context.Context, hostFlag string, sc HookScope, id string, limit int, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out struct {
		Items      []DeliveryInfo `json:"items"`
		NextCursor string         `json:"next_cursor"`
	}
	if err := s.Client.Do(ctx, "GET", base+"/webhooks/"+esc(id)+"/deliveries?"+q.Encode(), nil, &out); err != nil {
		return err
	}
	return output.Print(w, o, out, func(w io.Writer) {
		rows := make([][]string, 0, len(out.Items))
		for _, d := range out.Items {
			rows = append(rows, []string{d.ID, d.EventType, d.Status, strconv.Itoa(d.ResponseStatus), strconv.Itoa(d.Attempt), d.CreatedAt})
		}
		output.Table(w, []string{"ID", "EVENT", "STATUS", "HTTP", "ATTEMPT", "AT"}, rows)
	})
}

// HookRedeliver re-sends a delivery once.
func HookRedeliver(ctx context.Context, hostFlag string, sc HookScope, id, deliveryID string, w io.Writer, o output.Options) error {
	base, err := sc.base()
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var d DeliveryInfo
	if err := s.Client.Do(ctx, "POST", base+"/webhooks/"+esc(id)+"/deliveries/"+esc(deliveryID)+"/redeliver", nil, &d); err != nil {
		return err
	}
	return output.Print(w, o, d, func(w io.Writer) { printDelivery(w, d) })
}
