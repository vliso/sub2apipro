//go:build !windows

package service

import "os"

func makeBackupDirectory(path string) error {
	return os.MkdirAll(path, 0700)
}

func createBackupTemp(dir, pattern string) (*os.File, error) {
	return os.CreateTemp(dir, pattern)
}
