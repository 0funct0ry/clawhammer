package storage

import (
	"io"

	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/object"
	"github.com/go-git/go-git/v6/storage/memory"
)

// SignedPayload returns the bytes of a commit without its gpgsig header: what was signed.
func SignedPayload(c *object.Commit) ([]byte, error) {
	o := memory.NewStorage().NewEncodedObject()
	if err := c.EncodeWithoutSignature(o); err != nil {
		return nil, err
	}
	rd, err := o.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	return io.ReadAll(rd)
}

// CommitSignature is a commit's signature material.
type CommitSignature struct {
	Signature      string
	Payload        []byte
	CommitterEmail string
}

// CommitSignature loads the signature, signed payload and committer email of a commit.
func (r *Repo) CommitSignature(sha string) (CommitSignature, error) {
	st := r.Storer()
	defer st.Close()
	c, err := object.GetCommit(st, plumbing.NewHash(sha))
	if err != nil {
		return CommitSignature{}, ErrRevNotFound
	}
	out := CommitSignature{Signature: c.Signature, CommitterEmail: c.Committer.Email}
	if c.Signature != "" {
		if out.Payload, err = SignedPayload(c); err != nil {
			return out, err
		}
	}
	return out, nil
}
