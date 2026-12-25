package main

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"github.com/cloe-lang/cloe/src/lib/consts"
)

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

	return installer{
		u,
		d,
		filepath.Join(d, u.Hostname(), filepath.FromSlash(u.Path)),
	}, nil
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

	cs := map[string][]byte{}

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

		cs[filepath.Base(filepath.Dir(filepath.Join(i.moduleDirectory, p)))] = bs

		return nil
	})

	if err != nil {
		return err
	}

	d, err := consts.GetCommandsDirectory()

	if err != nil {
		return err
	}

	for n, bs := range cs {
		if err := os.WriteFile(filepath.Join(d, n), bs, 0755); err != nil {
			return err
		}
	}

	return nil
}
