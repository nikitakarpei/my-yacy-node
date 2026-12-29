package bundledplugins_test

import (
	"io/fs"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/yacypeer/internal/bundledplugins"
)

func TestFilesHoldEachPluginOfThePeer(t *testing.T) {
	for _, file := range []string{
		"brave.wasm", "corpustext.wasm", "mwmbl.wasm", "reciprocalrank.wasm", "yacysearch.wasm",
	} {
		module, err := fs.ReadFile(bundledplugins.Files(), file)
		if err != nil || string(module[:4]) != "\x00asm" {
			t.Errorf("%s is no WebAssembly module: %v", file, err)
		}
	}
}
