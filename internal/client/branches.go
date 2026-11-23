package client

import (
	"context"
	"fmt"
	"io"
)

func repoPath(ref string) (string, error) {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return "", err
	}
	return "/repos/" + esc(owner) + "/" + esc(name), nil
}

// RepoStar stars or unstars a Repository.
func RepoStar(ctx context.Context, hostFlag, ref string, on bool, w io.Writer) error {
	owner, name, err := splitRepo(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	method, verb := "PUT", "starred"
	if !on {
		method, verb = "DELETE", "unstarred"
	}
	if err := s.Client.Do(ctx, method, "/user/starred/"+esc(owner)+"/"+esc(name), nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s %s\n", verb, ref)
	return nil
}

// RepoWatch sets the subscription mode of a Repository; an empty mode stops watching.
func RepoWatch(ctx context.Context, hostFlag, ref, mode string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if mode == "" || mode == "none" {
		if err := s.Client.Do(ctx, "DELETE", p+"/subscription", nil, nil); err != nil {
			return err
		}
		fmt.Fprintf(w, "stopped watching %s\n", ref)
		return nil
	}
	if err := s.Client.Do(ctx, "PUT", p+"/subscription", map[string]any{"mode": mode}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "watching %s (%s)\n", ref, mode)
	return nil
}

// BranchCreate creates a branch from a ref (the default branch when from is empty).
func BranchCreate(ctx context.Context, hostFlag, ref, name, from string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "POST", p+"/branches", map[string]any{"name": name, "from": from}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "created branch %s in %s\n", name, ref)
	return nil
}

// BranchRename renames a branch.
func BranchRename(ctx context.Context, hostFlag, ref, old, name string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PATCH", p+"/branches/"+old, map[string]any{"name": name}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "renamed %s to %s in %s\n", old, name, ref)
	return nil
}

// BranchDelete deletes a branch (restorable for 30 days).
func BranchDelete(ctx context.Context, hostFlag, ref, name string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", p+"/branches/"+name, nil, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "deleted branch %s in %s (restorable for 30 days)\n", name, ref)
	return nil
}

// BranchRestore restores a deleted branch.
func BranchRestore(ctx context.Context, hostFlag, ref, name string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "POST", p+"/branches/restore", map[string]any{"name": name}, nil); err != nil {
		return err
	}
	fmt.Fprintf(w, "restored branch %s in %s\n", name, ref)
	return nil
}
