// Package s3test is an in-memory S3 server for tests. It verifies every SigV4 signature
// (header and presigned) and implements the subset the client uses: single PUT, multipart,
// ranged GET, HEAD, DELETE, ListObjectsV2 with pagination.
package s3test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Fake is a running fake S3 server.
type Fake struct {
	*httptest.Server
	Bucket, AccessKey, SecretKey, Region string

	mu       sync.Mutex
	Objects  map[string][]byte
	uploads  map[string]map[int][]byte // uploadID -> part -> data
	upKey    map[string]string
	Discard  bool // keep only sizes (memory-bound tests)
	Sizes    map[string]int64
	FailNext int // answer the next N requests with 503
	Requests int // total requests seen
	Aborted  int // multipart uploads aborted
	Parts    int // parts received
	PageSize int // list page size (default 1000)
	BadSigs  int // requests rejected for a bad signature
}

// New starts a fake with bucket "b" and fixed test credentials.
func New() *Fake {
	f := &Fake{Bucket: "b", AccessKey: "AKTEST", SecretKey: "sekret/key+value", Region: "auto", Objects: map[string][]byte{}, Sizes: map[string]int64{},
		uploads: map[string]map[int][]byte{}, upKey: map[string]string{}, PageSize: 1000}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	return f
}

func hm(key []byte, d string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(d))
	return m.Sum(nil)
}

func enc(s string, slash bool) string {
	const hexd = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~', c == '/' && slash:
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hexd[c>>4])
			b.WriteByte(hexd[c&15])
		}
	}
	return b.String()
}

func (f *Fake) verify(r *http.Request, bodyHash string) bool {
	q := r.URL.Query()
	var cred, signedHdrs, sig, date, payload string
	presigned := q.Get("X-Amz-Signature") != ""
	if presigned {
		cred, signedHdrs, sig, date = q.Get("X-Amz-Credential"), q.Get("X-Amz-SignedHeaders"), q.Get("X-Amz-Signature"), q.Get("X-Amz-Date")
		payload = "UNSIGNED-PAYLOAD"
		exp, _ := strconv.Atoi(q.Get("X-Amz-Expires"))
		t, err := time.Parse("20060102T150405Z", date)
		if err != nil || exp <= 0 || exp > 7*24*3600 || time.Now().After(t.Add(time.Duration(exp)*time.Second)) {
			return false
		}
		q.Del("X-Amz-Signature")
	} else {
		a := r.Header.Get("Authorization")
		if !strings.HasPrefix(a, "AWS4-HMAC-SHA256 ") {
			return false
		}
		for _, kv := range strings.Split(strings.TrimPrefix(a, "AWS4-HMAC-SHA256 "), ",") {
			k, v, _ := strings.Cut(strings.TrimSpace(kv), "=")
			switch k {
			case "Credential":
				cred = v
			case "SignedHeaders":
				signedHdrs = v
			case "Signature":
				sig = v
			}
		}
		date, payload = r.Header.Get("X-Amz-Date"), r.Header.Get("X-Amz-Content-Sha256")
		if payload != "UNSIGNED-PAYLOAD" && payload != bodyHash {
			return false
		}
	}
	parts := strings.Split(cred, "/")
	if len(parts) != 5 || parts[0] != f.AccessKey || parts[4] != "aws4_request" {
		return false
	}
	var ch strings.Builder
	for _, n := range strings.Split(signedHdrs, ";") {
		v := r.Header.Get(n)
		if n == "host" {
			v = r.Host
		}
		ch.WriteString(n + ":" + strings.Join(strings.Fields(v), " ") + "\n")
	}
	var qp []string
	for k, vs := range q {
		for _, v := range vs {
			qp = append(qp, enc(k, false)+"="+enc(v, false))
		}
	}
	sort.Strings(qp)
	canon := strings.Join([]string{r.Method, r.URL.EscapedPath(), strings.Join(qp, "&"), ch.String(), signedHdrs, payload}, "\n")
	h := sha256.Sum256([]byte(canon))
	sts := strings.Join([]string{"AWS4-HMAC-SHA256", date, strings.Join(parts[1:], "/"), hex.EncodeToString(h[:])}, "\n")
	k := hm([]byte("AWS4"+f.SecretKey), parts[1])
	k = hm(k, parts[2])
	k = hm(k, parts[3])
	k = hm(k, "aws4_request")
	return hmac.Equal([]byte(hex.EncodeToString(hm(k, sts))), []byte(sig))
}

func (f *Fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	bh := sha256.Sum256(body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Requests++
	if f.FailNext > 0 {
		f.FailNext--
		http.Error(w, "<Error><Code>SlowDown</Code></Error>", http.StatusServiceUnavailable)
		return
	}
	if !f.verify(r, hex.EncodeToString(bh[:])) {
		f.BadSigs++
		http.Error(w, "<Error><Code>SignatureDoesNotMatch</Code></Error>", http.StatusForbidden)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/"+f.Bucket)
	if !strings.HasPrefix(r.URL.Path, "/"+f.Bucket) {
		http.Error(w, "<Error><Code>NoSuchBucket</Code></Error>", 404)
		return
	}
	key := strings.TrimPrefix(p, "/")
	q := r.URL.Query()
	store := func(k string, b []byte) {
		if f.Discard {
			f.Sizes[k] = int64(len(b))
			return
		}
		f.Objects[k] = b
		f.Sizes[k] = int64(len(b))
	}
	switch {
	case key == "" && r.Method == "GET":
		f.list(w, q)
	case r.Method == "POST" && q.Has("uploads"):
		id := fmt.Sprintf("up%d", len(f.upKey)+1)
		f.uploads[id], f.upKey[id] = map[int][]byte{}, key
		fmt.Fprintf(w, "<InitiateMultipartUploadResult><UploadId>%s</UploadId></InitiateMultipartUploadResult>", id)
	case r.Method == "PUT" && q.Has("uploadId"):
		n, _ := strconv.Atoi(q.Get("partNumber"))
		if _, ok := f.uploads[q.Get("uploadId")]; !ok {
			http.Error(w, "<Error><Code>NoSuchUpload</Code></Error>", 404)
			return
		}
		f.Parts++
		if f.Discard {
			f.uploads[q.Get("uploadId")][n] = make([]byte, 0)
			f.Sizes[q.Get("uploadId")+"#"+strconv.Itoa(n)] = int64(len(body))
		} else {
			f.uploads[q.Get("uploadId")][n] = body
		}
		w.Header().Set("ETag", fmt.Sprintf("\"etag-%d\"", n))
	case r.Method == "POST" && q.Has("uploadId"):
		id := q.Get("uploadId")
		ps, ok := f.uploads[id]
		if !ok {
			http.Error(w, "<Error><Code>NoSuchUpload</Code></Error>", 404)
			return
		}
		var req struct {
			Parts []struct {
				N int `xml:"PartNumber"`
			} `xml:"Part"`
		}
		_ = xml.Unmarshal(body, &req)
		var all []byte
		var total int64
		for _, pt := range req.Parts {
			all = append(all, ps[pt.N]...)
			total += f.Sizes[id+"#"+strconv.Itoa(pt.N)]
			total += int64(len(ps[pt.N]))
		}
		if f.Discard {
			f.Sizes[f.upKey[id]] = total
		} else {
			store(f.upKey[id], all)
		}
		delete(f.uploads, id)
		fmt.Fprint(w, "<CompleteMultipartUploadResult><Key>x</Key></CompleteMultipartUploadResult>")
	case r.Method == "DELETE" && q.Has("uploadId"):
		delete(f.uploads, q.Get("uploadId"))
		f.Aborted++
		w.WriteHeader(204)
	case r.Method == "PUT":
		store(key, body)
	case r.Method == "GET" || r.Method == "HEAD":
		b, ok := f.Objects[key]
		if !ok {
			if _, ok2 := f.Sizes[key]; !ok2 {
				http.Error(w, "<Error><Code>NoSuchKey</Code></Error>", 404)
				return
			}
			w.Header().Set("Content-Length", strconv.FormatInt(f.Sizes[key], 10))
			return
		}
		if rg := r.Header.Get("Range"); rg != "" {
			var a int64
			z := int64(len(b)) - 1
			spec := strings.TrimPrefix(rg, "bytes=")
			lo, hi, _ := strings.Cut(spec, "-")
			a, _ = strconv.ParseInt(lo, 10, 64)
			if hi != "" {
				z, _ = strconv.ParseInt(hi, 10, 64)
			}
			if a >= int64(len(b)) {
				w.WriteHeader(416)
				return
			}
			if z >= int64(len(b)) {
				z = int64(len(b)) - 1
			}
			w.Header().Set("Content-Length", strconv.FormatInt(z-a+1, 10))
			w.WriteHeader(206)
			if r.Method == "GET" {
				_, _ = w.Write(b[a : z+1])
			}
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		if r.Method == "GET" {
			_, _ = w.Write(b)
		}
	case r.Method == "DELETE":
		delete(f.Objects, key)
		delete(f.Sizes, key)
		w.WriteHeader(204)
	default:
		http.Error(w, "<Error><Code>NotImplemented</Code></Error>", http.StatusNotImplemented)
	}
}

func (f *Fake) list(w http.ResponseWriter, q url.Values) {
	prefix := q.Get("prefix")
	var keys []string
	for k := range f.Sizes {
		if strings.HasPrefix(k, prefix) && !strings.Contains(k, "#") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	start := 0
	if t := q.Get("continuation-token"); t != "" {
		start, _ = strconv.Atoi(t)
	}
	end := start + f.PageSize
	trunc := end < len(keys)
	if end > len(keys) {
		end = len(keys)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<ListBucketResult><IsTruncated>%v</IsTruncated>", trunc)
	if trunc {
		fmt.Fprintf(&b, "<NextContinuationToken>%d</NextContinuationToken>", end)
	}
	for _, k := range keys[start:end] {
		fmt.Fprintf(&b, "<Contents><Key>%s</Key><Size>%d</Size></Contents>", k, f.Sizes[k])
	}
	b.WriteString("</ListBucketResult>")
	_, _ = io.WriteString(w, b.String())
}

// Snapshot returns a copy of an object.
func (f *Fake) Snapshot(key string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.Objects[key]
	return b, ok
}
