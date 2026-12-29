package trustedserviceprograms

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/nikitakarpei/yacy-rwi-node/filereplacement"
)

const (
	keptVersionFile = "kept-version.json"
	programFile     = "program"
	bundleFile      = "program.sigstore.json"
)

type Program struct {
	Version    ProgramVersion
	Path       string
	BundlePath string
}

type keptProgram struct {
	guard     sync.Mutex
	directory string
	version   ProgramVersion
}

func openKeptProgram(directory string) (*keptProgram, error) {
	kept := &keptProgram{directory: directory}

	return kept, kept.readVersion()
}

func (k *keptProgram) readVersion() error {
	content, err := os.ReadFile(filepath.Join(k.directory, keptVersionFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(content, &k.version)
	}
	if err != nil {
		k.version = ProgramVersion{}

		return fmt.Errorf("read the kept version: %w", err)
	}

	return nil
}

func (k *keptProgram) program() (kept Program, found bool) {
	k.guard.Lock()
	defer k.guard.Unlock()
	if k.version.Commit == "" {
		return Program{}, false
	}

	return k.programOf(k.version), true
}

func (k *keptProgram) programOf(version ProgramVersion) Program {
	directory := filepath.Join(k.directory, version.Commit)

	return Program{
		Version:    version,
		Path:       filepath.Join(directory, programFile),
		BundlePath: filepath.Join(directory, bundleFile),
	}
}

func (k *keptProgram) replaceWith(version ProgramVersion, program, signedBundle []byte) error {
	k.guard.Lock()
	defer k.guard.Unlock()
	if err := k.write(version, program, signedBundle); err != nil {
		return fmt.Errorf("keep the program: %w", err)
	}
	k.version = version

	return nil
}

func (k *keptProgram) write(version ProgramVersion, program, signedBundle []byte) error {
	written := k.programOf(version)
	if err := os.MkdirAll(filepath.Dir(written.Path), 0o700); err != nil {
		return fmt.Errorf("make the directory of the program: %w", err)
	}
	if err := filereplacement.Replace(written.Path, program); err != nil {
		return err
	}
	if err := filereplacement.Replace(written.BundlePath, signedBundle); err != nil {
		return err
	}
	content, err := json.Marshal(version)
	if err != nil {
		return fmt.Errorf("write the kept version: %w", err)
	}

	return filereplacement.Replace(filepath.Join(k.directory, keptVersionFile), content)
}

func (k *keptProgram) removeOtherPrograms() error {
	k.guard.Lock()
	defer k.guard.Unlock()
	entries, err := os.ReadDir(k.directory)
	if err != nil {
		return fmt.Errorf("remove other programs: %w", err)
	}
	var failures []error
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != k.version.Commit {
			failures = append(failures, os.RemoveAll(filepath.Join(k.directory, entry.Name())))
		}
	}

	return errors.Join(failures...)
}
