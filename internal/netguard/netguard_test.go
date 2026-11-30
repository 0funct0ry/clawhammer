package netguard

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAddressTable(t *testing.T) {
	g := &Guard{}
	for ip, refuse := range map[string]bool{
		"127.0.0.1": true, "::1": true, "10.1.2.3": true, "172.16.0.1": true, "192.168.1.1": true,
		"169.254.169.254": true, "100.64.0.1": true, "224.0.0.1": true, "0.0.0.0": true, "fd00::1": true,
		"fe80::1": true, "::ffff:127.0.0.1": true, "::ffff:10.0.0.1": true, "::ffff:169.254.169.254": true,
		"8.8.8.8": false, "1.1.1.1": false, "2606:4700::1111": false,
	} {
		err := g.Check(netip.MustParseAddr(ip))
		if (err != nil) != refuse {
			t.Errorf("%s: refuse=%v err=%v", ip, refuse, err)
		}
		if err != nil && !errors.Is(err, ErrPrivate) {
			t.Errorf("%s: wrong error", ip)
		}
	}
	if err := (&Guard{AllowPrivate: true}).Check(netip.MustParseAddr("127.0.0.1")); err != nil {
		t.Fatal(err)
	}
}

func TestValidateURL(t *testing.T) {
	g := &Guard{}
	for _, u := range []string{"ftp://x.test/", "http://user:pw@8.8.8.8/", "http://127.0.0.1/hook", "http://[::ffff:10.0.0.1]/", "nope", "http://" + strings.Repeat("a", 2100)} {
		if g.ValidateURL(context.Background(), u) == nil {
			t.Errorf("%q accepted", u)
		}
	}
	if err := g.ValidateURL(context.Background(), "https://8.8.8.8/hook"); err != nil {
		t.Fatal(err)
	}
}

type rebinder struct{ calls atomic.Int32 }

func (r *rebinder) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	if r.calls.Add(1) == 1 {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}
	return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
}

func TestRebindingAndMixedAnswers(t *testing.T) {
	rb := &rebinder{}
	g := &Guard{Resolver: rb}
	if _, err := g.Resolve(context.Background(), "evil.test"); err != nil {
		t.Fatal(err) // first answer is public: create-time check passes
	}
	if _, err := g.Resolve(context.Background(), "evil.test"); !errors.Is(err, ErrPrivate) {
		t.Fatalf("second (rebound) answer must be refused: %v", err)
	}
	mixed := &Guard{Resolver: stub{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("10.0.0.1")}}
	if _, err := mixed.Resolve(context.Background(), "mixed.test"); !errors.Is(err, ErrPrivate) {
		t.Fatal("every address must be validated")
	}
}

type stub []netip.Addr

func (s stub) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) { return s, nil }

func TestRedirectToPrivateRefused(t *testing.T) {
	priv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer priv.Close()
	pub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, priv.URL, http.StatusFound)
	}))
	defer pub.Close()
	// "public.test" resolves to a public address for the guard but is dialed at the local test server.
	g := &Guard{
		Resolver: hostMap{"public.test": netip.MustParseAddr("8.8.8.8")},
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, strings.TrimPrefix(pub.URL, "http://"))
		},
	}
	c := g.Client(5*time.Second, 3)
	_, err := c.Get("http://public.test:80/")
	if err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatalf("redirect to 127.0.0.1 must be refused: %v", err)
	}
}

type hostMap map[string]netip.Addr

func (h hostMap) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	if a, ok := h[host]; ok {
		return []netip.Addr{a}, nil
	}
	return nil, errors.New("nxdomain")
}
