package main

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"github.com/cloe-lang/cloe/src/lib/consts"
)

type script struct {
	name    string
	content []byte
}

type installer struct {
	url              *url.URL
	modulesDirectory string
	moduleDirectory  string
}

func newInstaller(s string) (installer, error) {
	d, err := consts.GetModulesDirectory()

	if err != nil {
		return installer{}, err
	}

	u, err := url.Parse(s)

	if err != nil {
		return installer{}, err
	}

	p, err := resolveModulePath(d, u)

	if err != nil {
		return installer{}, err
	}

	return installer{u, d, p}, nil
}

func resolveModulePath(directory string, u *url.URL) (string, error) {
	for _, s := range []string{u.Hostname(), u.Path} {
		if !filepath.IsLocal(filepath.Join(".", filepath.FromSlash(s))) {
			return "", fmt.Errorf("module path, %s is outside a modules directory", s)
		}
	}

	m := filepath.Join(directory, u.Hostname(), filepath.FromSlash(u.Path))

	for p := m; p != directory; p = filepath.Dir(p) {
		if i, err := os.Lstat(p); err == nil && i.Mode()&fs.ModeSymlink != 0 {
			return "", fmt.Errorf("module path, %s is a symbolic link", p)
		} else if err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}

	return m, nil
}

func (i installer) InstallModule() error {
	j, err := os.Stat(i.moduleDirectory)

	if err == nil {
		if !j.IsDir() {
			return errors.New("module directory is not a directory")
		}

		return gitPull(i.moduleDirectory)
	}

	if !os.IsNotExist(err) {
		return err
	}

	return gitClone(i.url.String(), i.moduleDirectory)
}

func (i installer) InstallCommands() error {
	r, err := os.OpenRoot(i.moduleDirectory)

	if err != nil {
		return err
	}

	defer r.Close()

	ss := []script{}

	err = fs.WalkDir(r.FS(), ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		} else if e.IsDir() || e.Name() != "main.cloe" {
			return nil
		}

		bs, err := fs.ReadFile(r.FS(), p)

		if err != nil {
			return err
		}

		ss = append(ss, script{filepath.Base(filepath.Dir(filepath.Join(i.moduleDirectory, p))), bs})

		return nil
	})

	if err != nil {
		return err
	}

	d, err := consts.GetCommandsDirectory()

	if err != nil {
		return err
	}

	for _, s := range ss {
		if err := os.WriteFile(filepath.Join(d, s.name), s.content, 0755); err != nil {
			return err
		}
	}

	return nil
}
