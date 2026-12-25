package main

import "fmt"

func install(u string) error {
	i, err := newInstaller(u)

	if err != nil {
		return err
	}

	err = i.InstallModule()

	if err != nil {
		return fmt.Errorf("%s: %w", u, err)
	}

	if err := i.InstallCommands(); err != nil {
		return fmt.Errorf("%s: %w", u, err)
	}

	return nil
}
