package api

import (
	"context"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/gin-gonic/gin"
)

// blobResponse describes one object to serve with HEAD, ETag and single-Range support.
type blobResponse struct {
	Store        blob.Store
	Key          string
	Size         int64
	ETag         string // hex digest, quoted here
	Filename     string
	ContentType  string
	CacheControl string
	// Extra headers (nosniff, CSP sandbox for uploaded assets).
	Headers map[string]string
}

// parseRange handles one "bytes=a-b" range. ok is false for none/invalid (serve whole), bad for 416.
func parseRange(h string, size int64) (start, length int64, ok, bad bool) {
	if !strings.HasPrefix(h, "bytes=") || strings.Contains(h, ",") {
		return 0, 0, false, false
	}
	a, b, found := strings.Cut(strings.TrimPrefix(h, "bytes="), "-")
	if !found {
		return 0, 0, false, false
	}
	switch {
	case a == "":
		n, err := strconv.ParseInt(b, 10, 64)
		if err != nil || n <= 0 {
			return 0, 0, false, true
		}
		if n > size {
			n = size
		}
		return size - n, n, true, false
	default:
		s, err := strconv.ParseInt(a, 10, 64)
		if err != nil || s < 0 || s >= size {
			return 0, 0, false, true
		}
		e := size - 1
		if b != "" {
			if e2, err := strconv.ParseInt(b, 10, 64); err == nil && e2 < e {
				e = e2
			}
			if e < s {
				return 0, 0, false, true
			}
		}
		return s, e - s + 1, true, false
	}
}

// contentDisposition builds an RFC 6266 attachment header (CR/LF-safe, UTF-8 encoded).
func contentDisposition(name string) string {
	name = strings.NewReplacer("\r", "", "\n", "").Replace(name)
	if v := mime.FormatMediaType("attachment", map[string]string{"filename": name}); v != "" {
		return v
	}
	return "attachment"
}

// serveBlob writes the object; it reports whether bytes were sent and whether the range began at 0
// (the condition for counting a download).
func serveBlob(ctx context.Context, c *gin.Context, r blobResponse) (sent, fromStart bool) {
	h := c.Writer.Header()
	etag := `"` + r.ETag + `"`
	h.Set("ETag", etag)
	h.Set("Accept-Ranges", "bytes")
	h.Set("Content-Type", r.ContentType)
	h.Set("Content-Disposition", contentDisposition(r.Filename))
	h.Set("Cache-Control", r.CacheControl)
	for k, v := range r.Headers {
		h.Set(k, v)
	}
	if c.GetHeader("If-None-Match") == etag {
		c.Status(http.StatusNotModified)
		return false, false
	}
	start, length := int64(0), r.Size
	status := http.StatusOK
	if rh := c.GetHeader("Range"); rh != "" {
		s, l, ok, bad := parseRange(rh, r.Size)
		if bad {
			h.Set("Content-Range", "bytes */"+strconv.FormatInt(r.Size, 10))
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return false, false
		}
		if ok {
			start, length, status = s, l, http.StatusPartialContent
			h.Set("Content-Range", "bytes "+strconv.FormatInt(s, 10)+"-"+strconv.FormatInt(s+l-1, 10)+"/"+strconv.FormatInt(r.Size, 10))
		}
	}
	h.Set("Content-Length", strconv.FormatInt(length, 10))
	if c.Request.Method == http.MethodHead {
		c.Status(status)
		return false, start == 0
	}
	rc, err := r.Store.Open(ctx, r.Key, start, length)
	if err != nil {
		Problem(c, http.StatusNotFound, "blob.not_found", "Not found", "the object is not available")
		return false, false
	}
	defer rc.Close()
	c.Status(status)
	_, _ = io.Copy(c.Writer, rc)
	return true, start == 0
}
