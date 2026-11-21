// Package app wires the server together and owns its lifecycle.
package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/http/api"
	"github.com/0funct0ry/clawhammer/internal/http/web"
)

// BuildInfo identifies the running binary.
type BuildInfo struct{ Version, Commit string }

// NewRouter builds the HTTP handler. ui may be nil.
func NewRouter(info BuildInfo, ui fs.FS) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), web.SecurityHeaders())
	api.Register(r, info.Version, info.Commit)
	web.Register(r, ui)
	return r
}

// NewLogger builds the slog logger for cfg.
func NewLogger(cfg config.Log) *slog.Logger {
	var lvl slog.Level
	_ = lvl.UnmarshalText([]byte(cfg.Level))
	opts := &slog.HandlerOptions{Level: lvl}
	if cfg.Format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, opts))
}

// RunServer serves until SIGINT/SIGTERM, then shuts down gracefully.
func RunServer(cfg *config.Config, info BuildInfo, ui fs.FS) error {
	log := NewLogger(cfg.Log)
	srv := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           NewRouter(info, ui),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() {
		log.Info("clawhammer listening", "addr", cfg.Server.Listen, "version", info.Version)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Info("shutting down")
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(sctx)
	}
}
