package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// idemState is one write call's use of M16's idempotency store: the first call
// with a key runs and its answer is stored; the same key and arguments replay
// it; the same key with different arguments is `idempotency.mismatch`.
type idemState struct {
	e         *Env
	pid, key  string
	err       error
	replay    string
	replayErr error
}

func (e *Env) beginIdem(ctx context.Context, t *Tool, p Principal, args json.RawMessage) *idemState {
	st := &idemState{e: e}
	if t.ReadOnly || e.Store == nil || len(args) == 0 {
		return st
	}
	var m map[string]any
	if json.Unmarshal(args, &m) != nil {
		return st
	}
	key, _ := m["idempotency_key"].(string)
	key = strings.TrimSpace(key)
	if key == "" {
		return st
	}
	if len(key) > 200 {
		st.err = invalidArg("idempotency_key must be at most 200 characters")
		return st
	}
	delete(m, "idempotency_key")
	canon, _ := json.Marshal(m) // sorted keys: same arguments, same hash
	path := "mcp/" + t.Name
	sum := sha256.Sum256(append([]byte(path+"\n"), canon...))
	hash := hex.EncodeToString(sum[:])
	rec, existed, err := e.Store.Q().IdempotencyBegin(ctx, p.User.ID, key, http.MethodPost, path, hash, e.Now(), idemTTL)
	if err != nil {
		st.err = mapError(err, "")
		return st
	}
	if !existed {
		st.pid, st.key = p.User.ID, key
		return st
	}
	switch {
	case rec.BodyHash != hash:
		st.err = &toolError{Rule: "idempotency.mismatch", Message: "this key was used with a different request", Hint: "use a new idempotency_key for a different call", Status: http.StatusUnprocessableEntity}
	case rec.Status == 0:
		st.err = &toolError{Rule: "idempotency.in_progress", Message: "a call with this key is still running", Hint: "retry shortly", Status: http.StatusConflict}
	default:
		_, body, _ := strings.Cut(rec.Response, "\n")
		st.replay = body
		if rec.Status >= 400 {
			st.replayErr = &replayedError{body: body}
		}
	}
	return st
}

// finish stores the outcome (never a 5xx: the key stays usable).
func (s *idemState) finish(ctx context.Context, err error, out string) {
	if s.key == "" {
		return
	}
	q := s.e.Store.Q()
	status, body := http.StatusOK, out
	if err != nil {
		te, ok := err.(*toolError)
		if !ok || te.Status >= 500 || te.Status == 0 {
			_ = q.IdempotencyForget(ctx, s.pid, s.key)
			return
		}
		status, body = te.Status, te.text()
	}
	_ = q.IdempotencyFinish(ctx, s.pid, s.key, status, "application/json", body)
}

// replayedError carries a stored failure body back to the caller verbatim.
type replayedError struct{ body string }

func (r *replayedError) Error() string { return r.body }

const idemTTL = 24 * time.Hour // as REST's IdempotencyTTL
