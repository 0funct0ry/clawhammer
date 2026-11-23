// Package merge is the in-tree merge engine (SPEC §9.5): three-way tree merge with
// rename detection, diff3 content merge, a recursive virtual base for criss-cross
// history, and merge commit, squash, fast-forward, rebase and cherry-pick built on
// it. It works on objects only and never touches a working directory or an index.
package merge
