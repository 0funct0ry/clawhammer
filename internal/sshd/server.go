// Package sshd is the built-in SSH server (SPEC §7.3): public-key authentication against
// the ssh_keys table, and `exec` requests handed in-process to the Git engine. There is
// no shell, no pty and no subprocess.
package sshd

import (
	"context"
	"errors"
	"github.com/0funct0ry/clawhammer/internal/service/policy"
	"github.com/0funct0ry/clawhammer/internal/service/protect"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/0funct0ry/clawhammer/internal/service/repo"
	"github.com/0funct0ry/clawhammer/internal/service/sshkey"
)

// Options configure the server. Zero values get safe defaults.
type Options struct {
	// Listen is the address to bind, e.g. "127.0.0.1:2222".
	Listen string
	// HostKeyPath is the private host key; created when missing.
	HostKeyPath string
	// MaxConns caps concurrent connections (default 100).
	MaxConns int
	// HandshakeTimeout bounds key exchange and authentication (default 20s).
	HandshakeTimeout time.Duration
	// IdleTimeout closes a connection with no traffic in either direction (default 10m).
	IdleTimeout time.Duration
	// MaxAuthTries bounds public keys offered per connection (default 6).
	MaxAuthTries int
}

// Deps are the services the server calls.
type Deps struct {
	Keys    *sshkey.Service
	Repos   *repo.Service
	Protect *protect.Service
	// Policy refuses a paused Agent with agent.paused; may be nil.
	Policy *policy.Service
	Log    *slog.Logger
	// Ready reports whether first-run setup has completed; until then every login is refused.
	Ready func(ctx context.Context) bool
}

// Server accepts SSH connections.
type Server struct {
	opt    Options
	deps   Deps
	signer ssh.Signer
	ln     net.Listener

	sem    chan struct{}
	wg     sync.WaitGroup
	mu     sync.Mutex
	conns  map[net.Conn]struct{}
	closed atomic.Bool
}

// New loads (or creates) the host key and returns a Server. Call Listen, then Serve.
func New(opt Options, deps Deps) (*Server, error) {
	if opt.MaxConns <= 0 {
		opt.MaxConns = 100
	}
	if opt.HandshakeTimeout <= 0 {
		opt.HandshakeTimeout = 20 * time.Second
	}
	if opt.IdleTimeout <= 0 {
		opt.IdleTimeout = 10 * time.Minute
	}
	if opt.MaxAuthTries <= 0 {
		opt.MaxAuthTries = 6
	}
	if deps.Log == nil {
		deps.Log = slog.New(slog.DiscardHandler)
	}
	signer, err := LoadOrCreateHostKey(opt.HostKeyPath)
	if err != nil {
		return nil, err
	}
	return &Server{opt: opt, deps: deps, signer: signer, sem: make(chan struct{}, opt.MaxConns), conns: map[net.Conn]struct{}{}}, nil
}

// HostKeyFingerprint returns the host key's SHA256 fingerprint (shown in the clone popover).
func (s *Server) HostKeyFingerprint() string { return ssh.FingerprintSHA256(s.signer.PublicKey()) }

// HostKeyType returns the host key algorithm, e.g. "ssh-ed25519".
func (s *Server) HostKeyType() string { return s.signer.PublicKey().Type() }

// Listen binds the configured address.
func (s *Server) Listen() error {
	ln, err := net.Listen("tcp", s.opt.Listen)
	if err != nil {
		return err
	}
	s.ln = ln
	return nil
}

// Addr returns the bound address (after Listen).
func (s *Server) Addr() net.Addr { return s.ln.Addr() }

// Serve accepts connections until Shutdown. It returns nil after a clean shutdown.
func (s *Server) Serve() error {
	for {
		nc, err := s.ln.Accept()
		if err != nil {
			if s.closed.Load() {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			return err
		}
		select {
		case s.sem <- struct{}{}:
		default:
			_ = nc.Close() // over the connection limit
			continue
		}
		s.track(nc, true)
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer func() { <-s.sem; s.track(nc, false); _ = nc.Close() }()
			s.handleConn(nc)
		}()
	}
}

func (s *Server) track(c net.Conn, add bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if add {
		s.conns[c] = struct{}{}
	} else {
		delete(s.conns, c)
	}
}

// Shutdown stops accepting, waits for sessions to finish until ctx ends, then closes the rest.
func (s *Server) Shutdown(ctx context.Context) error {
	s.closed.Store(true)
	if s.ln != nil {
		_ = s.ln.Close()
	}
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		s.mu.Lock()
		for c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
		<-done
		return ctx.Err()
	}
}

// idleConn extends a deadline on every read and write, so only an idle connection times out.
type idleConn struct {
	net.Conn
	idle atomic.Int64 // nanoseconds
}

func (c *idleConn) Read(p []byte) (int, error) {
	_ = c.Conn.SetReadDeadline(time.Now().Add(time.Duration(c.idle.Load())))
	return c.Conn.Read(p)
}

func (c *idleConn) Write(p []byte) (int, error) {
	_ = c.Conn.SetWriteDeadline(time.Now().Add(time.Duration(c.idle.Load())))
	return c.Conn.Write(p)
}

func (s *Server) handleConn(nc net.Conn) {
	ic := &idleConn{Conn: nc}
	ic.idle.Store(int64(s.opt.HandshakeTimeout))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	idents := map[string]*sshkey.Identity{} // by key fingerprint
	cfg := &ssh.ServerConfig{
		ServerVersion: "SSH-2.0-clawhammer",
		MaxAuthTries:  s.opt.MaxAuthTries,
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if s.deps.Ready != nil && !s.deps.Ready(ctx) {
				return nil, errors.New("clawhammer has not been set up yet")
			}
			id, err := s.deps.Keys.Authenticate(ctx, key)
			if err != nil {
				return nil, err
			}
			mu.Lock()
			idents[id.Key.Fingerprint] = id
			mu.Unlock()
			return &ssh.Permissions{Extensions: map[string]string{"fp": id.Key.Fingerprint}}, nil
		},
	}
	cfg.AddHostKey(s.signer)

	sc, chans, reqs, err := ssh.NewServerConn(ic, cfg)
	if err != nil {
		return // failed handshake or authentication; nothing to report to anyone
	}
	defer sc.Close()
	ic.idle.Store(int64(s.opt.IdleTimeout))
	go func() { _ = sc.Wait(); cancel() }()
	go ssh.DiscardRequests(reqs)

	mu.Lock()
	id := idents[sc.Permissions.Extensions["fp"]]
	mu.Unlock()
	if id == nil {
		return
	}
	var sessions sync.WaitGroup
	for nch := range chans {
		if nch.ChannelType() != "session" {
			_ = nch.Reject(ssh.UnknownChannelType, "only session channels are supported")
			continue
		}
		ch, creqs, err := nch.Accept()
		if err != nil {
			continue
		}
		sessions.Add(1)
		go func() {
			defer sessions.Done()
			s.session(ctx, ch, creqs, id)
		}()
	}
	sessions.Wait()
}
