// Package netguard is the SSRF guard for outbound requests to user-supplied URLs
// (Webhooks in M16; Mirrors and migration reuse it in M18). It resolves the host,
// validates every address and connects to a validated IP, so DNS rebinding cannot
// swap in a private address between check and use (SPEC §21.1).
package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"
)

// ErrPrivate is wrapped by every refusal; the message names the offending address.
var ErrPrivate = errors.New("destination is a private or reserved address")

// Resolver looks a host up (net.DefaultResolver in production, a stub in tests).
type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// Guard validates destinations. The zero value refuses private addresses.
type Guard struct {
	AllowPrivate bool
	Resolver     Resolver
	// Dial connects to a validated ip:port; defaults to a net.Dialer.
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
}

var blocked = mustPrefixes(
	"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
	"192.0.0.0/24", "192.168.0.0/16", "198.18.0.0/15", "224.0.0.0/4", "240.0.0.0/4",
	"::/128", "::1/128", "fc00::/7", "fe80::/10", "ff00::/8", "64:ff9b::/96",
)

func mustPrefixes(s ...string) []netip.Prefix {
	var out []netip.Prefix
	for _, p := range s {
		out = append(out, netip.MustParsePrefix(p))
	}
	return out
}

// Check reports whether ip may be contacted. IPv4-mapped IPv6 is unmapped first.
func (g *Guard) Check(ip netip.Addr) error {
	ip = ip.Unmap()
	if g.AllowPrivate {
		return nil
	}
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() || ip.IsPrivate() {
		return fmt.Errorf("%w: %s", ErrPrivate, ip)
	}
	for _, p := range blocked {
		if p.Contains(ip) {
			return fmt.Errorf("%w: %s", ErrPrivate, ip)
		}
	}
	return nil
}

func (g *Guard) resolver() Resolver {
	if g.Resolver != nil {
		return g.Resolver
	}
	return net.DefaultResolver
}

// Resolve returns the validated addresses of host (every one must pass).
func (g *Guard) Resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		if err := g.Check(ip); err != nil {
			return nil, err
		}
		return []netip.Addr{ip}, nil
	}
	ips, err := g.resolver().LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no addresses for %s", host)
	}
	for _, ip := range ips {
		if err := g.Check(ip); err != nil {
			return nil, err
		}
	}
	return ips, nil
}

// ValidateURL checks scheme, userinfo and every address of the host (create/update time).
func (g *Guard) ValidateURL(ctx context.Context, raw string) error {
	if len(raw) > 2048 {
		return errors.New("URL is longer than 2048 characters")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("not a valid URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("URL must use http or https")
	}
	if u.User != nil {
		return errors.New("URL must not contain credentials")
	}
	_, err = g.Resolve(ctx, u.Hostname())
	return err
}

// DialContext resolves, validates every address and connects to the first one that answers,
// by IP (no second resolution).
func (g *Guard) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := g.Resolve(ctx, host)
	if err != nil {
		return nil, err
	}
	dial := g.Dial
	if dial == nil {
		dial = (&net.Dialer{Timeout: 5 * time.Second}).DialContext
	}
	var last error
	for _, ip := range ips {
		c, err := dial(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
		if err == nil {
			return c, nil
		}
		last = err
	}
	return nil, last
}

// Client returns an http.Client that ignores environment proxies, dials through the guard,
// follows at most maxRedirects (each hop re-validated by the dialer) and forwards no
// Authorization header across hops.
func (g *Guard) Client(timeout time.Duration, maxRedirects int) *http.Client {
	tr := &http.Transport{Proxy: nil, DialContext: g.DialContext, DisableKeepAlives: true, TLSHandshakeTimeout: 5 * time.Second}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return fmt.Errorf("stopped after %d redirects", maxRedirects)
			}
			req.Header.Del("Authorization")
			return nil
		},
	}
}
