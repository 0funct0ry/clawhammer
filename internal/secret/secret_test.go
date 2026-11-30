package secret

import (
	"encoding/base64"
	"math/rand"
	"net/url"
	"strings"
	"testing"
	"time"
)

func box(t *testing.T) *Box {
	t.Helper()
	b, err := NewBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSealOpenAndAADBinding(t *testing.T) {
	b := box(t)
	ct, n, v, err := b.Seal("repo", "r1", "TOKEN", "s3cr3t-value")
	if err != nil || v != 1 {
		t.Fatal(err, v)
	}
	got, err := b.Open("repo", "r1", "TOKEN", ct, n, v)
	if err != nil || got != "s3cr3t-value" {
		t.Fatal(got, err)
	}
	for _, c := range [][3]string{{"repo", "r2", "TOKEN"}, {"repo", "r1", "OTHER"}, {"owner", "r1", "TOKEN"}} {
		if _, err := b.Open(c[0], c[1], c[2], ct, n, v); err == nil {
			t.Fatalf("ciphertext moved to %v must not decrypt", c)
		}
	}
	if _, err := b.Open("repo", "r1", "TOKEN", ct, n, 2); err == nil {
		t.Fatal("unknown key version must fail")
	}
	ct2, n2, _, _ := b.Seal("repo", "r1", "TOKEN", "s3cr3t-value")
	if ct == ct2 || n == n2 {
		t.Fatal("nonce must be unique per write")
	}
	if _, err := NewBox(make([]byte, 16)); err == nil {
		t.Fatal("short master key must be refused")
	}
}

func TestValidName(t *testing.T) {
	for _, ok := range []string{"A", "TOKEN_1", "A" + strings.Repeat("B", 63)} {
		if ValidName(ok) != nil {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "lower", "1A", "A-B", "CLAWHAMMER_X", "A" + strings.Repeat("B", 64)} {
		if ValidName(bad) == nil {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestMaskForms(t *testing.T) {
	m := NewMasker()
	val := "p@ss word/+=value"
	m.Register("j", []string{val, "line-one-secret\nline-two-secret", "ab"})
	for _, form := range []string{
		val,
		base64.StdEncoding.EncodeToString([]byte(val)),
		base64.RawURLEncoding.EncodeToString([]byte(val)),
		url.QueryEscape(val),
		"line-one-secret", "line-two-secret",
	} {
		if out := m.Mask("j", "before "+form+" after"); strings.Contains(out, form) || !strings.Contains(out, Replacement) {
			t.Errorf("form %q not masked: %q", form, out)
		}
	}
	if m.Mask("j", "ab stays") != "ab stays" {
		t.Error("too-short secrets are not masked")
	}
	if m.Mask("other", val) != val {
		t.Error("masker is per Job")
	}
	m.Unregister("j")
	if m.Mask("j", val) != val {
		t.Error("unregister")
	}
}

func TestMaskOverlapLongestFirst(t *testing.T) {
	m := NewMasker()
	m.Register("j", []string{"abcd", "abcdefgh"})
	if got := m.Mask("j", "x abcdefgh y"); got != "x "+Replacement+" y" {
		t.Fatal(got)
	}
}

func TestMaskFuzzNoLeak(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	const alpha = "abcdefghijklmnopqrstuvwxyz0123456789 !@#$%^&*()-_=+/"
	rs := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = alpha[rng.Intn(len(alpha))]
		}
		return string(b)
	}
	for i := 0; i < 300; i++ {
		secrets := []string{rs(4 + rng.Intn(20)), rs(4 + rng.Intn(20))}
		m := NewMasker()
		m.Register("j", secrets)
		forms := Variants(secrets)
		line := rs(rng.Intn(10)) + secrets[0] + rs(rng.Intn(10)) + base64.StdEncoding.EncodeToString([]byte(secrets[1])) + rs(5)
		out := m.Mask("j", line)
		for _, s := range secrets {
			if strings.Contains(out, s) {
				t.Fatalf("leak of %q in %q", s, out)
			}
		}
		_ = forms
	}
}

func TestMaskThroughput(t *testing.T) {
	var vals []string
	for i := 0; i < 20; i++ {
		vals = append(vals, strings.Repeat(string(rune('a'+i)), 12)+"-secret")
	}
	m := NewMasker()
	m.Register("j", vals)
	line := strings.Repeat("the quick brown fox jumps over ", 4)[:100]
	start := time.Now()
	const n = 20000
	for i := 0; i < n; i++ {
		m.Mask("j", line)
	}
	if per := time.Since(start) / n; per > 50*time.Microsecond { // generous bound for loaded CI; target is ~5µs
		t.Fatalf("too slow: %v per line", per)
	}
}
