package client

import (
	"context"
	"fmt"
	"io"
)

// RepoArchive archives or unarchives a Repository.
func RepoArchive(ctx context.Context, hostFlag, ref string, archived bool, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "PUT", p+"/archived", map[string]any{"archived": archived}, nil); err != nil {
		return err
	}
	verb := "archived"
	if !archived {
		verb = "unarchived"
	}
	_, err = fmt.Fprintf(w, "%s %s\n", ref, verb)
	return err
}

// RepoRename renames a Repository; the old name redirects for 90 days.
func RepoRename(ctx context.Context, hostFlag, ref, name string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "POST", p+"/rename", map[string]any{"name": name}, nil); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s renamed to %s\n", ref, name)
	return err
}

// RepoTransfer asks to move a Repository to another owner; the target must accept.
func RepoTransfer(ctx context.Context, hostFlag, ref, to, name string, force bool, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Transfer *struct{} `json:"transfer"`
	}
	if err := s.Client.Do(ctx, "POST", p+"/transfer", map[string]any{"owner": to, "name": name, "force": force}, &out); err != nil {
		return err
	}
	if out.Transfer != nil {
		_, err = fmt.Fprintf(w, "transfer of %s to %s requested; %s must accept it\n", ref, to, to)
		return err
	}
	_, err = fmt.Fprintf(w, "%s transferred to %s\n", ref, to)
	return err
}

// RepoTransferAnswer accepts or rejects (or, for the requester, cancels) a pending transfer.
func RepoTransferAnswer(ctx context.Context, hostFlag, ref string, accept bool, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	verb, path := "rejected", "/transfer/reject"
	if accept {
		verb, path = "accepted", "/transfer/accept"
	}
	if err := s.Client.Do(ctx, "POST", p+path, nil, nil); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "transfer of %s %s\n", ref, verb)
	return err
}

// RepoDelete deletes a Repository (soft delete: a site administrator can restore it for 7 days).
func RepoDelete(ctx context.Context, hostFlag, ref string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	if err := s.Client.Do(ctx, "DELETE", p, nil, nil); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s deleted (restorable by a site administrator for 7 days)\n", ref)
	return err
}

// RepoFork forks a Repository and prints the fork's path.
func RepoFork(ctx context.Context, hostFlag, ref, to, name string, w io.Writer) error {
	p, err := repoPath(ref)
	if err != nil {
		return err
	}
	s, err := Connect(hostFlag, true)
	if err != nil {
		return err
	}
	var out struct {
		Repo struct{ Owner, Name string } `json:"repo"`
	}
	if err := s.Client.Do(ctx, "POST", p+"/fork", map[string]any{"owner": to, "name": name}, &out); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "forked %s to %s/%s\n", ref, out.Repo.Owner, out.Repo.Name)
	return err
}
