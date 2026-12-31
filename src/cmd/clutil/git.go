package main

import (
	"bytes"
	"errors"
	"os"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/index"
)

func gitPull(p string) error {
	r, err := git.PlainOpen(p)

	if err != nil {
		return err
	}

	remote, err := r.Remote("origin")

	if err != nil {
		return err
	}

	if err := remote.Fetch(&git.FetchOptions{}); err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return err
	}

	head, err := r.Head()

	if err != nil {
		return err
	}

	remoteRef, err := r.Reference(plumbing.NewRemoteReferenceName("origin", head.Name().Short()), true)

	if err != nil {
		return err
	}

	if remoteRef.Hash() == head.Hash() {
		return nil
	}

	headCommit, err := r.CommitObject(head.Hash())

	if err != nil {
		return err
	}

	remoteCommit, err := r.CommitObject(remoteRef.Hash())

	if err != nil {
		return err
	}

	fastForward, err := headCommit.IsAncestor(remoteCommit)

	if err != nil {
		return err
	}

	if !fastForward {
		upToDate, err := remoteCommit.IsAncestor(headCommit)

		if err != nil {
			return err
		}

		if upToDate {
			return nil
		}

		return git.ErrNonFastForwardUpdate
	}

	w, err := r.Worktree()

	if err != nil {
		return err
	}

	status, err := w.Status()

	if err != nil {
		return err
	}

	if !status.IsClean() {
		return git.ErrWorktreeNotClean
	}

	idx, err := r.Storer.Index()

	if err != nil {
		return err
	}

	backup, err := cloneIndex(idx)

	if err != nil {
		return err
	}

	if err := w.Reset(&git.ResetOptions{Mode: git.MergeReset, Commit: remoteRef.Hash()}); err != nil {
		current, headErr := r.Head()

		if headErr == nil && current.Hash() == remoteRef.Hash() && current.Hash() != head.Hash() {
			name := head.Name()

			if !name.IsBranch() {
				name = plumbing.HEAD
			}

			_ = r.Storer.SetReference(plumbing.NewHashReference(name, head.Hash()))
			_ = r.Storer.SetIndex(backup)
		}

		return err
	}

	return nil
}

func cloneIndex(idx *index.Index) (*index.Index, error) {
	var buf bytes.Buffer

	if err := index.NewEncoder(&buf).Encode(idx); err != nil {
		return nil, err
	}

	clone := &index.Index{}

	if err := index.NewDecoder(&buf).Decode(clone); err != nil {
		return nil, err
	}

	return clone, nil
}

func gitClone(u, p string) error {
	_, err := git.PlainClone(p, false, &git.CloneOptions{
		URL:      u,
		Progress: os.Stdout,
	})

	return err
}
