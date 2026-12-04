package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// progressReader reports how much of a file has been read, at most every 200 ms.
type progressReader struct {
	r           io.Reader
	w           io.Writer
	label       string
	total, done int64
	last        time.Time
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if p.w != nil && (time.Since(p.last) > 200*time.Millisecond || err == io.EOF) {
		p.last = time.Now()
		pct := 100
		if p.total > 0 {
			pct = int(p.done * 100 / p.total)
		}
		fmt.Fprintf(p.w, "\r%s  %d%%  %d/%d bytes", p.label, pct, p.done, p.total)
		if err == io.EOF {
			fmt.Fprintln(p.w)
		}
	}
	return n, err
}

func (c *Client) apiError(res *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	var p struct{ Rule, Detail, Title string }
	_ = json.Unmarshal(data, &p)
	msg := p.Detail
	if msg == "" {
		msg = res.Status
	}
	return &APIError{Status: res.StatusCode, Rule: p.Rule, Message: msg}
}

// uploadOne streams one file as the raw request body (one file per request).
func uploadOne(ctx context.Context, s *Session, owner, name, tag, file string, replace bool, progress io.Writer) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	base := filepath.Base(file)
	q := url.Values{"name": {base}}
	if replace {
		q.Set("replace", "true")
	}
	u := s.Client.Base + "/api/v1" + releasesPath(owner, name) + "/" + esc(tag) + "/assets?" + q.Encode()
	body := &progressReader{r: f, w: progress, label: base, total: st.Size()}
	req, err := http.NewRequestWithContext(ctx, "POST", u, body)
	if err != nil {
		return err
	}
	req.ContentLength = st.Size()
	ct := mime.TypeByExtension(filepath.Ext(base))
	if ct == "" {
		ct = "application/octet-stream"
	}
	req.Header.Set("Content-Type", ct)
	req.Header.Set("Authorization", "Bearer "+s.Client.Token)
	req.Header.Set("X-Clawhammer-Client", "cli")
	res, err := (&http.Client{Transport: s.Client.HTTP.Transport}).Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach %s: %w", s.Client.Base, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return s.Client.apiError(res)
	}
	return nil
}

func uploadFiles(ctx context.Context, s *Session, owner, name, tag string, files []string, replace bool, progress io.Writer) error {
	for _, f := range files {
		if err := uploadOne(ctx, s, owner, name, tag, f, replace, progress); err != nil {
			return fmt.Errorf("upload %s: %w", filepath.Base(f), err)
		}
	}
	return nil
}

// ReleaseUpload attaches files to a Release, one request per file.
func ReleaseUpload(ctx context.Context, hostFlag, repo, tag string, files []string, replace bool, w, progress io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, repo)
	if err != nil {
		return err
	}
	if err := uploadFiles(ctx, s, owner, name, tag, files, replace, progress); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "uploaded %d file(s) to %s\n", len(files), tag)
	return err
}

// safeName reduces a server-provided file name to a plain basename.
func safeName(n string) (string, error) {
	b := filepath.Base(filepath.FromSlash(strings.ReplaceAll(n, "\\", "/")))
	if b == "" || b == "." || b == ".." || b == string(filepath.Separator) {
		return "", fmt.Errorf("refusing unsafe file name %q", n)
	}
	return b, nil
}

// fetchTo writes the body of get to dir/name through a temp file; sum (if set) is verified.
func fetchTo(res *http.Response, dir, name, sum string, replace bool) (string, error) {
	defer res.Body.Close()
	dest := filepath.Join(dir, name)
	if _, err := os.Lstat(dest); err == nil && !replace {
		return "", fmt.Errorf("%s exists; pass --replace to overwrite it", dest)
	}
	tmp, err := os.CreateTemp(dir, ".clawhammer-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), res.Body); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); sum != "" && got != sum {
		return "", fmt.Errorf("checksum mismatch for %s: got %s, want %s", name, got, sum)
	}
	return dest, os.Rename(tmp.Name(), dest)
}

func (c *Client) getAny(ctx context.Context, rawURL string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(rawURL, c.Base+"/") {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := (&http.Client{Transport: c.HTTP.Transport}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach %s: %w", c.Base, err)
	}
	if res.StatusCode >= 300 {
		defer res.Body.Close()
		return nil, c.apiError(res)
	}
	return res, nil
}

// ReleaseDownload downloads the assets of a Release matching pattern into dir, verifying each
// sha256. With archive set it downloads the source archive (zip or tar.gz) instead. A tag of
// "latest" (or empty) means the Latest Release.
func ReleaseDownload(ctx context.Context, hostFlag, repo, tag, pattern, dir, archive string, replace bool, w io.Writer) error {
	s, owner, name, err := connectRepo(hostFlag, repo)
	if err != nil {
		return err
	}
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	r, _, err := fetchRelease(ctx, s, owner, name, tag)
	if err != nil {
		return err
	}
	if archive != "" {
		if archive != "zip" && archive != "tar.gz" {
			return fmt.Errorf("--archive must be zip or tar.gz")
		}
		res, err := s.Client.Stream(ctx, "/repos/"+esc(owner)+"/"+esc(name)+"/archive/"+esc(r.Tag)+"."+archive, nil)
		if err != nil {
			return err
		}
		fn := name + "-" + strings.TrimPrefix(r.Tag, "v") + "." + archive
		if _, p, err := mime.ParseMediaType(res.Header.Get("Content-Disposition")); err == nil && p["filename"] != "" {
			fn = p["filename"]
		}
		if fn, err = safeName(fn); err != nil {
			res.Body.Close()
			return err
		}
		dest, err := fetchTo(res, dir, fn, "", replace)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, dest)
		return err
	}
	if pattern == "" {
		pattern = "*"
	}
	n := 0
	for _, a := range r.Assets {
		if ok, err := path.Match(pattern, a.Name); err != nil {
			return fmt.Errorf("bad --pattern: %w", err)
		} else if !ok {
			continue
		}
		fn, err := safeName(a.Name)
		if err != nil {
			return err
		}
		res, err := s.Client.getAny(ctx, a.URL)
		if err != nil {
			return fmt.Errorf("download %s: %w", a.Name, err)
		}
		dest, err := fetchTo(res, dir, fn, a.SHA256, replace)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, dest)
		n++
	}
	if n == 0 {
		return &APIError{Status: 404, Rule: "release.asset_not_found", Message: fmt.Sprintf("no asset of %s matches %q", r.Tag, pattern)}
	}
	return nil
}
