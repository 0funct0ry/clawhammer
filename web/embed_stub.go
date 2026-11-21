//go:build !embedui

// Package web exposes the built single-page UI (web/dist) as an embedded filesystem.
package web

import "io/fs"

// Dist returns nil when the binary is built without the embedui tag; the server
// then answers UI routes with a hint to run `make build`.
func Dist() fs.FS { return nil }
