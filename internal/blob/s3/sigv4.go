// Package s3 is an in-tree S3 client (SigV4, multipart, presigned URLs) implementing blob.Store
// for AWS S3, MinIO, Cloudflare R2, Backblaze B2 and Ceph RGW.
package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	algorithm       = "AWS4-HMAC-SHA256"
	unsignedPayload = "UNSIGNED-PAYLOAD"
	amzDate         = "20060102T150405Z"
	dateOnly        = "20060102"
)

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

func sha256Hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// uriEncode percent-encodes everything but unreserved characters (and '/' when keepSlash).
func uriEncode(s string, keepSlash bool) string {
	const hexd = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		case c == '/' && keepSlash:
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hexd[c>>4])
			b.WriteByte(hexd[c&15])
		}
	}
	return b.String()
}

// canonicalQuery sorts and encodes query parameters.
func canonicalQuery(q url.Values) string {
	var parts []string
	for k, vs := range q {
		for _, v := range vs {
			parts = append(parts, uriEncode(k, false)+"="+uriEncode(v, false))
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, "&")
}

// signInput is everything the signature covers.
type signInput struct {
	Method, Path string // Path is the already-encoded canonical URI
	Query        url.Values
	Headers      map[string]string // lower-case name -> value; only SignedNames are used
	SignedNames  []string
	PayloadHash  string
	Time         time.Time
	Region       string
	Service      string
	Secret       string
}

func (in signInput) scope() string {
	return in.Time.UTC().Format(dateOnly) + "/" + in.Region + "/" + in.Service + "/aws4_request"
}

// signature computes the hex SigV4 signature.
func (in signInput) signature() string {
	names := append([]string(nil), in.SignedNames...)
	sort.Strings(names)
	var ch strings.Builder
	for _, n := range names {
		ch.WriteString(n + ":" + strings.Join(strings.Fields(in.Headers[n]), " ") + "\n")
	}
	canonical := strings.Join([]string{in.Method, in.Path, canonicalQuery(in.Query), ch.String(), strings.Join(names, ";"), in.PayloadHash}, "\n")
	sts := strings.Join([]string{algorithm, in.Time.UTC().Format(amzDate), in.scope(), sha256Hex([]byte(canonical))}, "\n")
	k := hmacSHA256([]byte("AWS4"+in.Secret), in.Time.UTC().Format(dateOnly))
	k = hmacSHA256(k, in.Region)
	k = hmacSHA256(k, in.Service)
	k = hmacSHA256(k, "aws4_request")
	return hex.EncodeToString(hmacSHA256(k, sts))
}
