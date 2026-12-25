package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/stretchr/testify/assert"
)

func TestGitPullWithStagedChanges(t *testing.T) {
	remote, local := cloneRepository(t)
	commitFile(t, remote, "bar")

	r, err := git.PlainOpen(local)
	assert.Nil(t, err)
	before, err := r.Head()
	assert.Nil(t, err)

	w, err := r.Worktree()
	assert.Nil(t, err)
	assert.Nil(t, os.WriteFile(filepath.Join(local, "foo"), []byte("local"), 0600))
	_, err = w.Add("foo")
	assert.Nil(t, err)

	assert.ErrorIs(t, gitPull(local), git.ErrWorktreeNotClean)

	after, err := r.Head()
	assert.Nil(t, err)
	assert.Equal(t, before.Hash(), after.Hash())
	bs, err := os.ReadFile(filepath.Join(local, "foo"))
	assert.Nil(t, err)
	assert.Equal(t, "local", string(bs))
	_, err = os.Stat(filepath.Join(local, "bar"))
	assert.True(t, os.IsNotExist(err))
}

func TestGitPullWithUnstagedChanges(t *testing.T) {
	remote, local := cloneRepository(t)
	commitFile(t, remote, "bar")

	r, err := git.PlainOpen(local)
	assert.Nil(t, err)
	before, err := r.Head()
	assert.Nil(t, err)

	assert.Nil(t, os.WriteFile(filepath.Join(local, "foo"), []byte("local"), 0600))

	assert.ErrorIs(t, gitPull(local), git.ErrWorktreeNotClean)

	after, err := r.Head()
	assert.Nil(t, err)
	assert.Equal(t, before.Hash(), after.Hash())
	bs, err := os.ReadFile(filepath.Join(local, "foo"))
	assert.Nil(t, err)
	assert.Equal(t, "local", string(bs))
	_, err = os.Stat(filepath.Join(local, "bar"))
	assert.True(t, os.IsNotExist(err))
}

func TestGitPullWithUntrackedFileAddedByUpdate(t *testing.T) {
	remote, local := cloneRepository(t)
	commitFile(t, remote, "bar")

	assert.Nil(t, os.WriteFile(filepath.Join(local, "bar"), []byte("local"), 0600))

	assert.ErrorIs(t, gitPull(local), git.ErrWorktreeNotClean)

	bs, err := os.ReadFile(filepath.Join(local, "bar"))
	assert.Nil(t, err)
	assert.Equal(t, "local", string(bs))
}

func TestGitPullWithLocalChangesAndNoUpdate(t *testing.T) {
	_, local := cloneRepository(t)

	assert.Nil(t, os.WriteFile(filepath.Join(local, "foo"), []byte("local"), 0600))

	assert.Nil(t, gitPull(local))
	bs, err := os.ReadFile(filepath.Join(local, "foo"))
	assert.Nil(t, err)
	assert.Equal(t, "local", string(bs))
}

func TestUpdateContinuesAfterErrorsAndNamesModules(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CLOE_PATH", root)

	setup := func(name string) (string, *git.Repository) {
		remote, local := cloneRepository(t)
		module := filepath.Join(root, "src", "example.com", name)
		assert.Nil(t, os.MkdirAll(filepath.Dir(module), 0755))
		assert.Nil(t, os.Rename(local, module))
		return module, remote
	}

	a, remoteA := setup("a")
	commitFile(t, remoteA, "bar")
	w, err := git.PlainOpen(a)
	assert.Nil(t, err)
	wt, err := w.Worktree()
	assert.Nil(t, err)
	assert.Nil(t, os.WriteFile(filepath.Join(a, "foo"), []byte("local"), 0600))
	_, err = wt.Add("foo")
	assert.Nil(t, err)

	b, remoteB := setup("b")
	commitFile(t, remoteB, "bar")

	c, remoteC := setup("c")
	commitFile(t, remoteC, "bar")
	assert.Nil(t, os.WriteFile(filepath.Join(c, "bar"), []byte("local"), 0600))

	err = update()
	assert.Error(t, err)
	assert.ErrorContains(t, err, a)
	assert.ErrorContains(t, err, c)
	assert.NotContains(t, err.Error(), b)

	_, err = os.Stat(filepath.Join(b, "bar"))
	assert.Nil(t, err)
	_, err = os.Stat(filepath.Join(a, "bar"))
	assert.True(t, os.IsNotExist(err))
	bs, err := os.ReadFile(filepath.Join(c, "bar"))
	assert.Nil(t, err)
	assert.Equal(t, "local", string(bs))
}

func TestGitPullRestoresBranchAndIndexOnCheckoutFailure(t *testing.T) {
	remote, local := cloneRepository(t)
	commitFile(t, remote, "bar")

	r, err := git.PlainOpen(local)
	assert.Nil(t, err)
	before, err := r.Head()
	assert.Nil(t, err)

	assert.Nil(t, os.Chmod(local, 0555))
	defer os.Chmod(local, 0755)

	assert.NotNil(t, gitPull(local))

	after, err := r.Head()
	assert.Nil(t, err)
	assert.Equal(t, before.Hash(), after.Hash())

	w, err := r.Worktree()
	assert.Nil(t, err)
	status, err := w.Status()
	assert.Nil(t, err)
	assert.True(t, status.IsClean())
}
