package gitengine

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Fork copies a repository's objects and its branches and tags into a new bare repository
// (SPEC §7.1: a fork shares no objects with its parent). Nothing outside refs/heads and
// refs/tags is copied: no refs/pull/* and no internal refs. With defaultOnly, only defaultBranch
// is copied. The destination must not exist yet; on failure it is removed.
func (e *Engine) Fork(srcOwner, srcRepo, dstOwner, dstRepo, defaultBranch string, defaultOnly bool) (err error) {
	src, dst := e.repo(srcOwner, srcRepo), e.repo(dstOwner, dstRepo)
	if _, statErr := os.Stat(dst.Path); statErr == nil {
		return os.ErrExist
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(dst.Path)
		}
	}()
	if err = e.Init(dstOwner, dstRepo, defaultBranch); err != nil {
		return err
	}
	if err = copyObjects(src.Path, dst.Path, false); err != nil {
		return err
	}
	branches, tags, err := src.Refs()
	if err != nil {
		return err
	}
	for _, b := range branches {
		if defaultOnly && b.Name != defaultBranch {
			continue
		}
		if err = e.UpdateRef(dstOwner, dstRepo, "refs/heads/"+b.Name, "", b.Object); err != nil {
			return err
		}
	}
	if !defaultOnly {
		for _, t := range tags {
			if err = e.UpdateRef(dstOwner, dstRepo, "refs/tags/"+t.Name, "", t.Object); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
		return err
	}
	tmp := to + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o440)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, to)
}

// CopyObjects copies the objects src has and dst lacks (used to make a fork's commits available
// in the base repository of a cross-repository Pull Request). Nothing is shared between the two.
func (e *Engine) CopyObjects(srcOwner, srcRepo, dstOwner, dstRepo string) error {
	return copyObjects(e.repo(srcOwner, srcRepo).Path, e.repo(dstOwner, dstRepo).Path, true)
}

// ForceRef points a ref at sha, creating or replacing it (refs/pull/N/head).
func (e *Engine) ForceRef(ownerID, repoID, ref, sha string) error {
	return e.repo(ownerID, repoID).ForceRef(ref, sha)
}

func copyObjects(srcPath, dstPath string, skipExisting bool) error {
	root := filepath.Join(srcPath, "objects")
	// Pack indexes go last so a reader never sees an index without its pack.
	var late [][2]string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		if d.IsDir() && (rel == "quarantine" || rel == "tmp") {
			return filepath.SkipDir
		}
		target := filepath.Join(dstPath, "objects", rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if skipExisting {
			if _, err := os.Stat(target); err == nil {
				return nil
			}
		}
		if strings.HasSuffix(p, ".idx") || strings.HasSuffix(p, ".rev") {
			late = append(late, [2]string{p, target})
			return nil
		}
		return copyFile(p, target)
	})
	if err != nil {
		return err
	}
	for _, l := range late {
		if skipExisting {
			if _, err := os.Stat(l[1]); err == nil {
				continue
			}
		}
		if err := copyFile(l[0], l[1]); err != nil {
			return err
		}
	}
	return nil
}
