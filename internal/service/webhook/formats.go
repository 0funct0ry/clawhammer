package webhook

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/event"
)

// Formats are the supported target formats (Gitea's other formats are not built).
var Formats = []string{"json", "slack", "discord", "mattermost"}

// Summary is the human-readable line for an Event (the 8 common families plus a generic fallback).
func Summary(env event.Envelope) string {
	var d map[string]any
	_ = json.Unmarshal(env.Data, &d)
	str := func(k string) string { s, _ := d[k].(string); return s }
	num := func(k string) string {
		if f, ok := d[k].(float64); ok {
			return fmt.Sprintf("#%d", int(f))
		}
		return ""
	}
	who, repo := env.Actor.Slug, env.Repo
	title := str("title")
	if title != "" {
		title = " " + title
	}
	t := env.Type
	switch {
	case t == "push":
		ref := strings.TrimPrefix(strings.TrimPrefix(str("ref"), "refs/heads/"), "refs/tags/")
		n := 0
		if cs, ok := d["commits"].([]any); ok {
			n = len(cs)
		}
		return fmt.Sprintf("%s pushed to %s in %s (%d commits)", who, ref, repo, n)
	case strings.HasPrefix(t, "issue."):
		return fmt.Sprintf("%s %s issue %s%s in %s", who, strings.TrimPrefix(t, "issue."), num("number"), title, repo)
	case strings.HasPrefix(t, "pull."):
		return fmt.Sprintf("%s %s pull request %s%s in %s", who, strings.ReplaceAll(strings.TrimPrefix(t, "pull."), "_", " "), num("number"), title, repo)
	case strings.HasPrefix(t, "comment."):
		return fmt.Sprintf("%s %s a comment on %s in %s", who, strings.TrimPrefix(t, "comment."), num("number"), repo)
	case strings.HasPrefix(t, "review"):
		return fmt.Sprintf("%s %s a review on %s in %s", who, strings.TrimPrefix(strings.TrimPrefix(t, "review."), "review_"), num("number"), repo)
	case t == "run.completed":
		return fmt.Sprintf("Run %s (%s) in %s finished: %s", num("number"), str("stem"), repo, str("conclusion"))
	case strings.HasPrefix(t, "run."):
		return fmt.Sprintf("Run %s (%s) in %s %s", num("number"), str("stem"), repo, strings.TrimPrefix(t, "run."))
	case strings.HasPrefix(t, "job."):
		return fmt.Sprintf("Job in Run %s of %s %s", num("number"), repo, strings.TrimPrefix(t, "job."))
	case strings.HasPrefix(t, "repo."):
		return fmt.Sprintf("%s %s repository %s", who, strings.TrimPrefix(t, "repo."), repo)
	case t == "webhook.ping":
		return "Webhook test: " + str("zen")
	}
	return fmt.Sprintf("%s in %s by %s — %s", t, repo, who, env.URL)
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// Render produces the request body and Content-Type for a format.
func Render(format, contentType string, env event.Envelope) ([]byte, string, error) {
	var v any
	switch format {
	case "slack":
		text := clip(Summary(env), 3000)
		if env.URL != "" {
			text = clip(Summary(env), 2900) + " — <" + env.URL + ">"
		}
		v = map[string]any{"text": text, "blocks": []any{map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}}}
	case "discord":
		v = map[string]any{"embeds": []any{map[string]any{"title": clip(env.Type+" · "+env.Repo, 256), "description": clip(Summary(env), 4096), "url": env.URL}}}
	case "mattermost":
		text := Summary(env)
		if env.URL != "" {
			text += " — " + env.URL
		}
		v = map[string]any{"text": text}
	default:
		v = env
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, "", err
	}
	if contentType == "form" {
		return []byte("payload=" + url.QueryEscape(string(b))), "application/x-www-form-urlencoded", nil
	}
	return b, "application/json", nil
}
