package fsx

import (
	"os"
	"time"
)

// Windows keeps a file locked for a moment after the owning process exits, so a
// RemoveAll right after a build can fail with a permission error.
const (
	removeAttempts   = 3
	removeRetryDelay = 250 * time.Millisecond
)

// RemoveTree removes path, retrying while a process still holds a file open.
// It reports the last error when every attempt failed.
func RemoveTree(path string) error {
	var err error
	for attempt := range removeAttempts {
		if err = os.RemoveAll(path); err == nil {
			return nil
		}
		if attempt < removeAttempts-1 {
			time.Sleep(removeRetryDelay)
		}
	}
	return err
}
