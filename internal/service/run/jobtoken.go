package run

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// JobTokenPrefix marks a Job clone token.
const JobTokenPrefix = "cwj_"

// JobTokenTTL is how long a Job clone token lives at most.
const JobTokenTTL = time.Hour

type jobToken struct {
	jobID, repoID string
	exp           time.Time
}

// jobTokens is the in-memory registry of Job clone tokens. A token grants read access to one
// Repository over smart HTTP, expires after an hour and is revoked when its Job completes. Tokens
// are not persisted: a restart loses them, and every claimed Job is requeued at boot anyway.
type jobTokens struct {
	mu sync.Mutex
	m  map[[32]byte]jobToken
}

func hashTok(s string) [32]byte { return sha256.Sum256([]byte(s)) }

// MintJobToken creates a read-only clone token for a Job.
func (s *Service) MintJobToken(jobID, repoID string) (secret string, exp time.Time) {
	var b [24]byte
	_, _ = rand.Read(b[:])
	secret = JobTokenPrefix + hex.EncodeToString(b[:])
	exp = s.Now().Add(JobTokenTTL)
	s.tokens.mu.Lock()
	defer s.tokens.mu.Unlock()
	if s.tokens.m == nil {
		s.tokens.m = map[[32]byte]jobToken{}
	}
	s.tokens.m[hashTok(secret)] = jobToken{jobID, repoID, exp}
	return secret, exp
}

// AuthenticateJobToken resolves a clone token to the Repository it may read.
func (s *Service) AuthenticateJobToken(secret string) (repoID string, ok bool) {
	s.tokens.mu.Lock()
	defer s.tokens.mu.Unlock()
	t, found := s.tokens.m[hashTok(secret)]
	if !found || !s.Now().Before(t.exp) {
		return "", false
	}
	return t.repoID, true
}

// RevokeJobTokens drops every token of a Job.
func (s *Service) RevokeJobTokens(jobID string) {
	s.tokens.mu.Lock()
	defer s.tokens.mu.Unlock()
	for k, t := range s.tokens.m {
		if t.jobID == jobID {
			delete(s.tokens.m, k)
		}
	}
}
