// Package filereplacement writes a file whole or not at all: a reader finds the previous content
// or the new one, also after a crash.
package filereplacement

import (
	"fmt"
	"os"
	"path/filepath"
)

func Replace(path string, content []byte) error {
	written, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer func() { _ = os.Remove(written.Name()) }()
	_, err = written.Write(content)
	if err == nil {
		err = written.Sync()
	}
	if closeErr := written.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(written.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}
