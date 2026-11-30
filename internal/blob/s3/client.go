package s3

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/0funct0ry/clawhammer/internal/blob"
)

// PartSize is the multipart part size and the single-PUT limit (one part is buffered at a time).
const PartSize = 8 << 20

// MaxPresign is the longest presigned URL lifetime S3 allows.
const MaxPresign = 7 * 24 * time.Hour

// Config configures a Store.
type Config struct {
	Endpoint  string // https://s3.amazonaws.com, http://minio:9000, ...
	Bucket    string
	Region    string // "auto" for R2
	AccessKey string
	SecretKey string
	Prefix    string // prepended to every key
	PathStyle bool   // endpoint/bucket/key (default for MinIO/R2/B2) instead of bucket.host/key

	HTTP    *http.Client
	Now     func() time.Time
	Backoff time.Duration // first retry delay (default 200ms, doubling)
}

// Store implements blob.Store on S3.
type Store struct {
	c    Config
	base *url.URL
}

var _ blob.Store = (*Store)(nil)

// New validates cfg and returns a Store.
func New(cfg Config) (*Store, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("s3: endpoint, bucket, access_key and secret_key are required")
	}
	u, err := url.Parse(cfg.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("s3: bad endpoint %q", cfg.Endpoint)
	}
	if cfg.Region == "" {
		cfg.Region = "auto"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 60 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Backoff <= 0 {
		cfg.Backoff = 200 * time.Millisecond
	}
	cfg.Prefix = strings.Trim(cfg.Prefix, "/")
	return &Store{c: cfg, base: u}, nil
}

func (s *Store) fullKey(key string) (string, error) {
	if key == "" || strings.Contains(key, "..") {
		return "", fmt.Errorf("blob: invalid key %q", key)
	}
	if s.c.Prefix != "" {
		return s.c.Prefix + "/" + key, nil
	}
	return key, nil
}

// target returns the host and encoded path of an object (key "" = the bucket).
func (s *Store) target(key string) (host, path string) {
	if s.c.PathStyle {
		p := "/" + s.c.Bucket
		if key != "" {
			p += "/" + uriEncode(key, true)
		}
		return s.base.Host, p
	}
	p := "/"
	if key != "" {
		p += uriEncode(key, true)
	}
	return s.c.Bucket + "." + s.base.Host, p
}

func (s *Store) rawURL(host, path string, q url.Values) string {
	u := s.base.Scheme + "://" + host + path
	if len(q) > 0 {
		u += "?" + canonicalQuery(q)
	}
	return u
}

// apiError is a non-2xx S3 answer.
type apiError struct {
	Status int
	Code   string
}

func (e *apiError) Error() string { return fmt.Sprintf("s3: %d %s", e.Status, e.Code) }

// do sends a signed request with a replayable body, retrying 5xx and connection errors.
func (s *Store) do(ctx context.Context, method, key string, q url.Values, body []byte, hdr map[string]string) (*http.Response, error) {
	host, path := s.target(key)
	var lastErr error
	delay := s.c.Backoff
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
		}
		now := s.c.Now().UTC()
		payload := unsignedPayload
		if s.base.Scheme == "http" {
			payload = sha256Hex(body)
		}
		hs := map[string]string{"host": host, "x-amz-content-sha256": payload, "x-amz-date": now.Format(amzDate)}
		signed := []string{"host", "x-amz-content-sha256", "x-amz-date"}
		for k, v := range hdr {
			hs[strings.ToLower(k)] = v
			signed = append(signed, strings.ToLower(k))
		}
		in := signInput{Method: method, Path: path, Query: q, Headers: hs, SignedNames: signed, PayloadHash: payload, Time: now, Region: s.c.Region, Service: "s3", Secret: s.c.SecretKey}
		req, err := http.NewRequestWithContext(ctx, method, s.rawURL(host, path, q), bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		for k, v := range hs {
			if k != "host" {
				req.Header.Set(k, v)
			}
		}
		names := append([]string(nil), signed...)
		sortStrings(names)
		req.Header.Set("Authorization", fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s", algorithm, s.c.AccessKey, in.scope(), strings.Join(names, ";"), in.signature()))
		req.ContentLength = int64(len(body))
		res, err := s.c.HTTP.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			continue
		}
		if res.StatusCode >= 500 {
			lastErr = &apiError{Status: res.StatusCode, Code: readCode(res)}
			res.Body.Close()
			continue
		}
		return res, nil
	}
	return nil, lastErr
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

func readCode(res *http.Response) string {
	var e struct {
		Code string `xml:"Code"`
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	_ = xml.Unmarshal(b, &e)
	if e.Code == "" {
		return http.StatusText(res.StatusCode)
	}
	return e.Code
}

func okOrErr(res *http.Response) error {
	if res.StatusCode/100 == 2 {
		return nil
	}
	return &apiError{Status: res.StatusCode, Code: readCode(res)}
}

// Put implements blob.Store (single request; use PutStream for large objects).
func (s *Store) Put(ctx context.Context, key string, data []byte) error {
	_, err := s.PutStream(ctx, key, bytes.NewReader(data), int64(len(data)))
	return err
}

// PutStream implements blob.Store: objects up to one part are a single PUT, anything larger
// (or longer than the first buffered part) is a multipart upload aborted on any error.
func (s *Store) PutStream(ctx context.Context, key string, r io.Reader, size int64) (int64, error) {
	fk, err := s.fullKey(key)
	if err != nil {
		return 0, err
	}
	buf := make([]byte, PartSize)
	n, err := io.ReadFull(r, buf)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		if size >= 0 && int64(n) != size {
			return 0, fmt.Errorf("blob: expected %d bytes, got %d", size, n)
		}
		return int64(n), s.putSingle(ctx, fk, buf[:n])
	}
	if err != nil {
		return 0, err
	}
	// More than one part: multipart.
	res, err := s.do(ctx, "POST", fk, url.Values{"uploads": {""}}, nil, nil)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if err := okOrErr(res); err != nil {
		return 0, err
	}
	var init struct {
		UploadID string `xml:"UploadId"`
	}
	if err := xml.NewDecoder(res.Body).Decode(&init); err != nil || init.UploadID == "" {
		return 0, errors.New("s3: bad multipart initiate response")
	}
	total, perr := s.uploadParts(ctx, fk, init.UploadID, buf, n, r, size)
	if perr != nil {
		// Abort with a fresh context so cancellation of ctx still cleans up.
		actx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if ar, aerr := s.do(actx, "DELETE", fk, url.Values{"uploadId": {init.UploadID}}, nil, nil); aerr == nil {
			ar.Body.Close()
		}
		return 0, perr
	}
	return total, nil
}

func (s *Store) putSingle(ctx context.Context, fk string, data []byte) error {
	res, err := s.do(ctx, "PUT", fk, nil, data, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return okOrErr(res)
}

func (s *Store) uploadParts(ctx context.Context, fk, uploadID string, buf []byte, n int, r io.Reader, size int64) (int64, error) {
	type part struct {
		XMLName xml.Name `xml:"Part"`
		Number  int      `xml:"PartNumber"`
		ETag    string   `xml:"ETag"`
	}
	var parts []part
	var total int64
	for num := 1; ; num++ {
		res, err := s.do(ctx, "PUT", fk, url.Values{"partNumber": {fmt.Sprint(num)}, "uploadId": {uploadID}}, buf[:n], nil)
		if err != nil {
			return 0, err
		}
		etag := res.Header.Get("ETag")
		err = okOrErr(res)
		res.Body.Close()
		if err != nil {
			return 0, err
		}
		parts = append(parts, part{Number: num, ETag: etag})
		total += int64(n)
		if n < len(buf) {
			break
		}
		n, err = io.ReadFull(r, buf)
		if err == io.EOF {
			break
		}
		if err != nil && err != io.ErrUnexpectedEOF {
			return 0, err
		}
		if n == 0 {
			break
		}
	}
	if size >= 0 && total != size {
		return 0, fmt.Errorf("blob: expected %d bytes, got %d", size, total)
	}
	body, _ := xml.Marshal(struct {
		XMLName xml.Name `xml:"CompleteMultipartUpload"`
		Parts   []part   `xml:"Part"`
	}{Parts: parts})
	res, err := s.do(ctx, "POST", fk, url.Values{"uploadId": {uploadID}}, body, nil)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if err := okOrErr(res); err != nil {
		return 0, err
	}
	// S3 may answer 200 with an <Error> body.
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if bytes.Contains(b, []byte("<Error>")) {
		return 0, errors.New("s3: multipart complete failed")
	}
	return total, nil
}

// Open implements blob.Store.
func (s *Store) Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	fk, err := s.fullKey(key)
	if err != nil {
		return nil, err
	}
	var h map[string]string
	if offset > 0 || length >= 0 {
		rg := fmt.Sprintf("bytes=%d-", offset)
		if length >= 0 {
			if length == 0 {
				return io.NopCloser(bytes.NewReader(nil)), nil
			}
			rg = fmt.Sprintf("bytes=%d-%d", offset, offset+length-1)
		}
		h = map[string]string{"Range": rg}
	}
	res, err := s.do(ctx, "GET", fk, nil, nil, h)
	if err != nil {
		return nil, err
	}
	switch {
	case res.StatusCode == 404:
		res.Body.Close()
		return nil, blob.ErrNotFound
	case res.StatusCode == 416:
		res.Body.Close()
		return io.NopCloser(bytes.NewReader(nil)), nil
	case res.StatusCode/100 != 2:
		defer res.Body.Close()
		return nil, okOrErr(res)
	}
	return res.Body, nil
}

// Get implements blob.Store.
func (s *Store) Get(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	rc, err := s.Open(ctx, key, offset, length)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// Delete implements blob.Store; a missing key is not an error.
func (s *Store) Delete(ctx context.Context, key string) error {
	fk, err := s.fullKey(key)
	if err != nil {
		return err
	}
	res, err := s.do(ctx, "DELETE", fk, nil, nil, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil
	}
	return okOrErr(res)
}

// Stat implements blob.Store.
func (s *Store) Stat(ctx context.Context, key string) (int64, error) {
	fk, err := s.fullKey(key)
	if err != nil {
		return 0, err
	}
	res, err := s.do(ctx, "HEAD", fk, nil, nil, nil)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return 0, blob.ErrNotFound
	}
	if err := okOrErr(res); err != nil {
		return 0, err
	}
	return res.ContentLength, nil
}

// List implements blob.Store using ListObjectsV2 pagination.
func (s *Store) List(ctx context.Context, prefix string) ([]blob.Item, error) {
	strip := ""
	if s.c.Prefix != "" {
		strip = s.c.Prefix + "/"
	}
	var out []blob.Item
	token := ""
	for {
		q := url.Values{"list-type": {"2"}, "prefix": {strip + prefix}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		res, err := s.do(ctx, "GET", "", q, nil, nil)
		if err != nil {
			return nil, err
		}
		var page struct {
			Truncated bool   `xml:"IsTruncated"`
			Next      string `xml:"NextContinuationToken"`
			Contents  []struct {
				Key  string `xml:"Key"`
				Size int64  `xml:"Size"`
			} `xml:"Contents"`
		}
		err = okOrErr(res)
		if err == nil {
			err = xml.NewDecoder(res.Body).Decode(&page)
		}
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		for _, c := range page.Contents {
			out = append(out, blob.Item{Key: strings.TrimPrefix(c.Key, strip), Size: c.Size})
		}
		if !page.Truncated || page.Next == "" {
			return out, nil
		}
		token = page.Next
	}
}

// Presign implements blob.Store with a query-string SigV4 URL (GET or PUT, at most 7 days).
func (s *Store) Presign(_ context.Context, method, key string, ttl time.Duration) (string, error) {
	if method != http.MethodGet && method != http.MethodPut {
		return "", fmt.Errorf("s3: cannot presign %s", method)
	}
	if ttl <= 0 || ttl > MaxPresign {
		return "", fmt.Errorf("s3: presign lifetime must be within (0, 7d]")
	}
	fk, err := s.fullKey(key)
	if err != nil {
		return "", err
	}
	host, path := s.target(fk)
	now := s.c.Now().UTC()
	in := signInput{Method: method, Path: path, Headers: map[string]string{"host": host}, SignedNames: []string{"host"}, PayloadHash: unsignedPayload, Time: now, Region: s.c.Region, Service: "s3", Secret: s.c.SecretKey}
	q := url.Values{
		"X-Amz-Algorithm":     {algorithm},
		"X-Amz-Credential":    {s.c.AccessKey + "/" + in.scope()},
		"X-Amz-Date":          {now.Format(amzDate)},
		"X-Amz-Expires":       {fmt.Sprint(int(ttl.Seconds()))},
		"X-Amz-SignedHeaders": {"host"},
	}
	in.Query = q
	q.Set("X-Amz-Signature", in.signature())
	return s.rawURL(host, path, q), nil
}
