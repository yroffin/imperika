// Package lock lets one server at a time live a world: two would tell two different stories (ADR 0001).
package lock

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// Take holds the data folder until the process ends. Keep the file it returns.
func Take(dataDir string) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(dataDir, "world.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("another server already lives the world of %s: %w", dataDir, err)
	}
	return file, nil
}
