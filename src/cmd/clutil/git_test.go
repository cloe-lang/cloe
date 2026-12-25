package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
)

func TestGitClone(t *testing.T) {
	_, local := cloneRepository(t)

	assertFile(t, local, "foo")
}

func TestGitCloneWithInvalidRepository(t *testing.T) {
	local := filepath.Join(t.TempDir(), "local")

	assert.NotNil(t, gitClone(t.TempDir(), local))

	_, err := os.Stat(local)
	assert.True(t, os.IsNotExist(err))
}

func TestGitPull(t *testing.T) {
	r, local := cloneRepository(t)
	commitFile(t, r, "bar")

	assert.Nil(t, gitPull(local))
	assertFile(t, local, "foo")
	assertFile(t, local, "bar")
}

func TestGitPullWithNoUpdate(t *testing.T) {
	_, local := cloneRepository(t)

	assert.Nil(t, gitPull(local))
	assertFile(t, local, "foo")
}

func TestGitPullWithLocalCommit(t *testing.T) {
	_, local := cloneRepository(t)

	r, err := git.PlainOpen(local)
	assert.Nil(t, err)
	commitFile(t, r, "bar")

	assert.Nil(t, gitPull(local))
	assertFile(t, local, "bar")
}

func TestGitPullWithDivergedHistory(t *testing.T) {
	r, local := cloneRepository(t)
	commitFile(t, r, "bar")

	r, err := git.PlainOpen(local)
	assert.Nil(t, err)
	commitFile(t, r, "baz")

	assert.Equal(t, git.ErrNonFastForwardUpdate, gitPull(local))
}

func TestGitPullWithInvalidRepository(t *testing.T) {
	assert.Equal(t, git.ErrRepositoryNotExists, gitPull(t.TempDir()))
}

func cloneRepository(t *testing.T) (*git.Repository, string) {
	remote, local := t.TempDir(), filepath.Join(t.TempDir(), "local")
	r, err := git.PlainInit(remote, false)
	assert.Nil(t, err)

	commitFile(t, r, "foo")
	assert.Nil(t, gitClone(remote, local))

	return r, local
}

func commitFile(t *testing.T, r *git.Repository, name string) {
	w, err := r.Worktree()
	assert.Nil(t, err)

	assert.Nil(t, os.WriteFile(filepath.Join(w.Filesystem.Root(), name), []byte(name), 0600))

	_, err = w.Add(name)
	assert.Nil(t, err)

	_, err = w.Commit(name, &git.CommitOptions{
		Author: &object.Signature{Name: "foo", Email: "foo@example.com", When: time.Now()},
	})
	assert.Nil(t, err)
}

func assertFile(t *testing.T, directory, name string) {
	bs, err := os.ReadFile(filepath.Join(directory, name))
	assert.Nil(t, err)
	assert.Equal(t, name, string(bs))
}
