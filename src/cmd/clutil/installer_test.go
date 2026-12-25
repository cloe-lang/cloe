package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cloe-lang/cloe/src/lib/consts"
	"github.com/stretchr/testify/assert"
)

func TestNewInstaller(t *testing.T) {
	t.Setenv("CLOE_PATH", t.TempDir())
	d, err := consts.GetModulesDirectory()
	assert.Nil(t, err)

	for _, c := range []struct{ url, path string }{
		{"https://example.com/foo/bar", "example.com/foo/bar"},
		{"https://example.com/foo/bar/", "example.com/foo/bar"},
		{"https://example.com/foo/bar.git", "example.com/foo/bar.git"},
		{"https://example.com:8080/foo", "example.com/foo"},
		{"https://user@example.com/foo", "example.com/foo"},
		{"ssh://git@example.com:22/foo", "example.com/foo"},
		{"https://example.com", "example.com"},
		{"https://example.com/foo/../bar", "example.com/bar"},
		{"file:///foo/bar", "foo/bar"},
		{"/foo/bar", "foo/bar"},
	} {
		i, err := newInstaller(c.url)
		assert.Nil(t, err)
		assert.Equal(t, filepath.Join(d, filepath.FromSlash(c.path)), i.moduleDirectory)
	}
}

func TestNewInstallerWithOutsidePath(t *testing.T) {
	t.Setenv("CLOE_PATH", t.TempDir())

	for _, u := range []string{
		"http://example.com/%2e%2e/foo",
		"http://example.com/%2e%2e/%2e%2e/bin",
		"http://example.com/%2e%2e/%2e%2e/%2e%2e/foo",
		"http://example.com/foo/%2e%2e/%2e%2e/bar",
		"http://example.com/../foo",
		"http://../foo",
		"../foo",
	} {
		_, err := newInstaller(u)
		assert.ErrorContains(t, err, "is outside a modules directory")
	}
}

func TestNewInstallerWithLink(t *testing.T) {
	t.Setenv("CLOE_PATH", t.TempDir())
	d, err := consts.GetModulesDirectory()
	assert.Nil(t, err)

	assert.Nil(t, os.MkdirAll(filepath.Join(d, "example.com", "foo"), 0700))
	assert.Nil(t, os.Symlink(t.TempDir(), filepath.Join(d, "example.com", "foo", "external")))
	assert.Nil(t, os.Symlink(".", filepath.Join(d, "example.com", "foo", "internal")))
	assert.Nil(t, os.Symlink("foo", filepath.Join(d, "example.com", "bar")))

	for _, p := range []string{"foo/external/new", "foo/internal/new", "foo/external", "bar"} {
		_, err := newInstaller("https://example.com/" + p)
		assert.ErrorContains(t, err, "is a symbolic link")
	}
}

func TestInstallCommands(t *testing.T) {
	i, d := createInstaller(t)
	writeCommand(t, i.moduleDirectory, "root")
	writeCommand(t, filepath.Join(i.moduleDirectory, "foo"), "foo")
	writeCommand(t, filepath.Join(i.moduleDirectory, "foo", "bar"), "bar")

	assert.Nil(t, i.InstallCommands())
	assert.Equal(t, map[string]string{"module": "root", "foo": "foo", "bar": "bar"}, readCommands(t, d))
}

func TestInstallCommandsWithCaseInsensitiveNames(t *testing.T) {
	i, d := createInstaller(t)

	for _, p := range []string{"a/foo", "b/Foo", "c/fOO", "d/FOO", "e/foo"} {
		writeCommand(t, filepath.Join(i.moduleDirectory, filepath.FromSlash(p)), p)
	}

	assert.Nil(t, i.InstallCommands())

	bs, err := os.ReadFile(filepath.Join(d, "foo"))
	assert.Nil(t, err)
	assert.Equal(t, "e/foo", string(bs))
}

func TestInstallCommandsWithInternalLink(t *testing.T) {
	i, d := createInstaller(t)
	writeCommand(t, filepath.Join(i.moduleDirectory, "foo"), "foo")
	linkCommand(t, filepath.Join("..", "foo", "main.cloe"), filepath.Join(i.moduleDirectory, "bar"))

	assert.Nil(t, i.InstallCommands())
	assert.Equal(t, map[string]string{"foo": "foo", "bar": "foo"}, readCommands(t, d))
}

func TestInstallCommandsWithInternalDirectoryLink(t *testing.T) {
	i, d := createInstaller(t)
	writeCommand(t, filepath.Join(i.moduleDirectory, "foo"), "foo")
	assert.Nil(t, os.Symlink("foo", filepath.Join(i.moduleDirectory, "link")))
	linkCommand(t, filepath.Join("..", "link", "main.cloe"), filepath.Join(i.moduleDirectory, "bar"))

	assert.Nil(t, i.InstallCommands())
	assert.Equal(t, map[string]string{"foo": "foo", "bar": "foo"}, readCommands(t, d))
}

func TestInstallCommandsWithExternalLink(t *testing.T) {
	for _, link := range []func(*testing.T, string, string){
		func(t *testing.T, module, external string) {
			linkCommand(t, filepath.Join(external, "main.cloe"), filepath.Join(module, "foo"))
		},
		func(t *testing.T, module, external string) {
			p, err := filepath.Rel(filepath.Join(module, "foo"), filepath.Join(external, "main.cloe"))
			assert.Nil(t, err)
			linkCommand(t, p, filepath.Join(module, "foo"))
		},
		func(t *testing.T, module, external string) {
			assert.Nil(t, os.Symlink(external, filepath.Join(module, "link")))
			linkCommand(t, filepath.Join("..", "link", "main.cloe"), filepath.Join(module, "foo"))
		},
	} {
		i, d := createInstaller(t)
		external := t.TempDir()
		writeCommand(t, external, "secret")
		writeCommand(t, filepath.Join(i.moduleDirectory, "bar"), "bar")
		link(t, i.moduleDirectory, external)

		assert.ErrorContains(t, i.InstallCommands(), "path escapes from parent")
		assert.Empty(t, readCommands(t, d))
	}
}

func createInstaller(t *testing.T) (installer, string) {
	t.Setenv("CLOE_PATH", t.TempDir())
	d, err := consts.GetCommandsDirectory()
	assert.Nil(t, err)

	m := filepath.Join(t.TempDir(), "module")
	assert.Nil(t, os.Mkdir(m, 0700))

	return installer{moduleDirectory: m}, d
}

func writeCommand(t *testing.T, directory, content string) {
	assert.Nil(t, os.MkdirAll(directory, 0700))
	assert.Nil(t, os.WriteFile(filepath.Join(directory, "main.cloe"), []byte(content), 0600))
}

func linkCommand(t *testing.T, target, directory string) {
	assert.Nil(t, os.MkdirAll(directory, 0700))
	assert.Nil(t, os.Symlink(target, filepath.Join(directory, "main.cloe")))
}

func readCommands(t *testing.T, directory string) map[string]string {
	cs := map[string]string{}
	es, err := os.ReadDir(directory)
	assert.Nil(t, err)

	for _, e := range es {
		bs, err := os.ReadFile(filepath.Join(directory, e.Name()))
		assert.Nil(t, err)
		cs[e.Name()] = string(bs)
	}

	return cs
}
