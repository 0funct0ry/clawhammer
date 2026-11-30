package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// IdempotencyTTL is how long an Idempotency-Key is remembered.
const IdempotencyTTL = 24 * time.Hour

// maxIdempotentBody bounds the stored response; larger ones are executed but not replayable.
const maxIdempotentBody = 256 << 10

type capture struct {
	gin.ResponseWriter
	buf bytes.Buffer
}

func (w *capture) Write(b []byte) (int, error) {
	if w.buf.Len() <= maxIdempotentBody {
		w.buf.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *capture) WriteString(s string) (int, error) { return w.Write([]byte(s)) }

// idempotency makes POSTs with an `Idempotency-Key` header safe to retry for 24 h: the first request runs and its
// answer is stored; the same key with the same body replays that answer (header `Idempotent-Replay: true`); the same
// key with a different body answers 422 `idempotency.mismatch`; a retry while the first is still running answers 409.
// Responses of 5xx are not stored, so the key stays usable.
func (d *Deps) idempotency() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		s := session(c)
		if c.Request.Method != http.MethodPost || key == "" || s == nil {
			return
		}
		if len(key) > 200 {
			Problem(c, http.StatusBadRequest, "idempotency.key", "Bad Idempotency-Key", "the key must be at most 200 characters")
			return
		}
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			Problem(c, http.StatusRequestEntityTooLarge, "request.too_large", "Request too large", "the request body is too large")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		sum := sha256.Sum256(append([]byte(c.Request.URL.Path+"\n"), body...))
		hash := hex.EncodeToString(sum[:])
		ctx := c.Request.Context()
		rec, existed, err := d.Store.Q().IdempotencyBegin(ctx, s.User.ID, key, c.Request.Method, c.Request.URL.Path, hash, time.Now(), IdempotencyTTL)
		if err != nil {
			d.fail(c, err)
			return
		}
		if existed {
			switch {
			case rec.BodyHash != hash:
				Problem(c, http.StatusUnprocessableEntity, "idempotency.mismatch", "Idempotency-Key reused", "this key was used with a different request")
			case rec.Status == 0:
				Problem(c, http.StatusConflict, "idempotency.in_progress", "Request in progress", "a request with this key is still running; retry shortly")
			default:
				ct, out, _ := strings.Cut(rec.Response, "\n")
				c.Header("Idempotent-Replay", "true")
				c.Data(rec.Status, ct, []byte(out))
				c.Abort()
			}
			return
		}
		w := &capture{ResponseWriter: c.Writer}
		c.Writer = w
		c.Next()
		status := c.Writer.Status()
		if status >= 500 || w.buf.Len() > maxIdempotentBody {
			_ = d.Store.Q().IdempotencyForget(ctx, s.User.ID, key)
			return
		}
		_ = d.Store.Q().IdempotencyFinish(ctx, s.User.ID, key, status, c.Writer.Header().Get("Content-Type"), w.buf.String())
	}
}
