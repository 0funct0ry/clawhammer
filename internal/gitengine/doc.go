// Package gitengine is the built-in Git engine (SPEC §7, ADR 0003). It does all
// Git work in-process on go-git's storage and protocol packages; nothing is
// delegated to another program. The subpackages hold the bare-repository
// storage (storage) and the upload/receive-pack drivers (transport); this
// package is the facade the rest of clawhammer uses and exposes only plain Go
// types, never go-git ones.
package gitengine
