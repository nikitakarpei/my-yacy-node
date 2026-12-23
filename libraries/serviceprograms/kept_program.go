package serviceprograms

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/nikitakarpei/yacy-rwi-node/serviceprograms/internal/filereplacement"
)

const (
	keptBuildFile = "kept-build.json"
	programFile   = "program"
	bundleFile    = "program.sigstore.json"
)

type Program struct {
	Build      Build
	Path       string
	BundlePath string
}

type keptProgram struct {
	guard     sync.Mutex
	directory string
	build     Build
}

func openKeptProgram(directory string) (*keptProgram, error) {
	kept := &keptProgram{directory: directory}

	return kept, kept.readBuild()
}

func (k *keptProgram) readBuild() error {
	content, err := os.ReadFile(filepath.Join(k.directory, keptBuildFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(content, &k.build)
	}
	if err != nil {
		k.build = Build{}

		return fmt.Errorf("read the kept build: %w", err)
	}

	return nil
}

func (k *keptProgram) program() (kept Program, found bool) {
	k.guard.Lock()
	defer k.guard.Unlock()
	if k.build.Commit == "" {
		return Program{}, false
	}

	return k.programOf(k.build), true
}

func (k *keptProgram) programOf(build Build) Program {
	directory := filepath.Join(k.directory, build.Commit)

	return Program{
		Build:      build,
		Path:       filepath.Join(directory, programFile),
		BundlePath: filepath.Join(directory, bundleFile),
	}
}

func (k *keptProgram) replaceWith(build Build, program, signedBundle []byte) error {
	k.guard.Lock()
	defer k.guard.Unlock()
	if err := k.write(build, program, signedBundle); err != nil {
		return fmt.Errorf("keep the program: %w", err)
	}
	k.build = build

	return nil
}

func (k *keptProgram) write(build Build, program, signedBundle []byte) error {
	written := k.programOf(build)
	if err := os.MkdirAll(filepath.Dir(written.Path), 0o700); err != nil {
		return fmt.Errorf("make the directory of the build: %w", err)
	}
	if err := filereplacement.Replace(written.Path, program); err != nil {
		return err
	}
	if err := filereplacement.Replace(written.BundlePath, signedBundle); err != nil {
		return err
	}
	content, err := json.Marshal(build)
	if err != nil {
		return fmt.Errorf("write the kept build: %w", err)
	}

	return filereplacement.Replace(filepath.Join(k.directory, keptBuildFile), content)
}

func (k *keptProgram) removeOtherBuilds() error {
	k.guard.Lock()
	defer k.guard.Unlock()
	entries, err := os.ReadDir(k.directory)
	if err != nil {
		return fmt.Errorf("remove other builds: %w", err)
	}
	var failures []error
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != k.build.Commit {
			failures = append(failures, os.RemoveAll(filepath.Join(k.directory, entry.Name())))
		}
	}

	return errors.Join(failures...)
}
