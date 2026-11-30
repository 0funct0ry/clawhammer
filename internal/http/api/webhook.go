package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/pipeline/plan"
	"github.com/0funct0ry/clawhammer/internal/service/run"
)

// DefaultMaxHookBody is pipelines.max_hook_body.
const DefaultMaxHookBody = 1 << 20

// tokenBuckets is a token bucket per key (30 burst, 1 token per second).
type tokenBuckets struct {
	mu    sync.Mutex
	m     map[string]*tokenBucket
	burst float64
	rate  float64 // tokens per second
	now   func() time.Time
}

type tokenBucket struct {
	tokens float64
	at     time.Time
}

func newTokenBuckets(burst, rate float64) *tokenBuckets {
	return &tokenBuckets{m: map[string]*tokenBucket{}, burst: burst, rate: rate, now: time.Now}
}

// allow takes one token for key.
func (b *tokenBuckets) allow(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	k := b.m[key]
	if k == nil {
		if len(b.m) > 10000 { // bound memory: forget idle keys
			for kk, v := range b.m {
				if now.Sub(v.at) > time.Minute {
					delete(b.m, kk)
				}
			}
		}
		k = &tokenBucket{tokens: b.burst, at: now}
		b.m[key] = k
	}
	k.tokens += now.Sub(k.at).Seconds() * b.rate
	if k.tokens > b.burst {
		k.tokens = b.burst
	}
	k.at = now
	if k.tokens < 1 {
		return false
	}
	k.tokens--
	return true
}

// signatureOK compares the HMAC-SHA256 of body with a `sha256=<hex>` header value in constant time.
func signatureOK(secret string, body []byte, header string) bool {
	hexSig, ok := strings.CutPrefix(strings.TrimSpace(header), "sha256=")
	if !ok {
		return false
	}
	got, err := hex.DecodeString(hexSig)
	if err != nil {
		return false
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write(body)
	return hmac.Equal(m.Sum(nil), got)
}

// webhookTrigger is POST /repos/{o}/{r}/pipelines/{stem}/hooks[?ref=]: it starts a Run of a Pipeline
// with an `on.webhook` trigger. There is no session or token; the only authentication is the HMAC-SHA256
// of the raw body (X-Clawhammer-Signature, or X-Hub-Signature-256 for GitHub-style senders) with the Secret
// named in `on.webhook.secret`. Everything that could reveal why a request was refused — unknown Repository,
// Pipeline without the trigger, missing Secret, feature off, archived — answers the same 404; so does a bad
// signature for a private Repository. The request body is not exposed to the Pipeline.
func (d *Deps) webhookTrigger(c *gin.Context) {
	ctx := c.Request.Context()
	notFound := func() { Problem(c, http.StatusNotFound, "not_found", "Not found", "not found") }
	r, err := d.Store.Q().RepoByPath(ctx, c.Param("owner"), c.Param("name"))
	if err != nil || r.IsArchived {
		notFound()
		return
	}
	if f, ferr := d.Store.Q().RepoFeaturesFor(ctx, r.ID); ferr != nil || !f.Pipelines {
		notFound()
		return
	}
	stem := c.Param("stem")
	if d.hookLimit == nil {
		d.hookOnce.Do(func() { d.hookLimit = newTokenBuckets(30, 1) })
	}
	if !d.hookLimit.allow(r.ID + "/" + stem) {
		c.Header("Retry-After", "1")
		Problem(c, http.StatusTooManyRequests, "rate_limited", "Too many requests", "slow down")
		return
	}
	max := d.MaxHookBody
	if max <= 0 {
		max = DefaultMaxHookBody
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, max))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			Problem(c, http.StatusRequestEntityTooLarge, "too_large", "Payload too large", "the request body is too large")
			return
		}
		bad(c)
		return
	}
	ref := c.Query("ref")
	if ref == "" {
		ref = r.DefaultBranch
	}
	detail, res, err := d.Pipelines.Get(ctx, r, ref, stem)
	if err != nil || !res.OK || detail.Model == nil || detail.Model.On == nil || detail.Model.On.Webhook == nil || detail.Model.On.Webhook.Secret == "" {
		notFound()
		return
	}
	name := detail.Model.On.Webhook.Secret
	secret, found := d.Secrets.Reveal(ctx, r.ID, r.OwnerID, name)
	if !found {
		if d.Log != nil {
			d.Log.Warn("webhook trigger refused: its Secret is not defined", "repo", r.Owner+"/"+r.Name, "pipeline", stem, "secret", name)
		}
		notFound()
		return
	}
	sig := c.GetHeader("X-Clawhammer-Signature")
	if sig == "" {
		sig = c.GetHeader("X-Hub-Signature-256")
	}
	if !signatureOK(secret, body, sig) {
		if r.Visibility != "public" {
			notFound()
			return
		}
		Problem(c, http.StatusUnauthorized, "webhook.bad_signature", "Unauthorized", "missing or invalid signature")
		return
	}
	eventID := ""
	if dl := c.GetHeader("X-Clawhammer-Delivery"); dl != "" && len(dl) <= 200 {
		eventID = "hook:" + dl
	} else {
		eventID = "hook:" + c.GetHeader("X-Request-Id") + time.Now().UTC().Format("20060102T150405.000000000")
	}
	rn, err := d.Starter.Start(ctx, run.StartRequest{Repo: r, Stem: stem, Ref: ref, Kind: plan.KindWebhook, Trigger: "webhook", EventID: eventID,
		Actor: "webhook", ActorKind: "system", Title: "Webhook run"})
	if errors.Is(err, run.ErrDuplicate) {
		if rn, err = d.Store.Q().RunByTriggerEvent(ctx, r.ID, eventID, stem); err == nil {
			d.hookAccepted(c, r.Owner, r.Name, rn.Number)
			return
		}
	}
	if err != nil {
		d.fail(c, err)
		return
	}
	d.hookAccepted(c, r.Owner, r.Name, rn.Number)
}

func (d *Deps) hookAccepted(c *gin.Context, owner, repo string, n int) {
	url := strings.TrimRight(d.ServerURL, "/") + "/" + owner + "/" + repo + "/runs/" + itoa(n)
	c.JSON(http.StatusAccepted, gin.H{"run": gin.H{"number": n, "url": url}})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
