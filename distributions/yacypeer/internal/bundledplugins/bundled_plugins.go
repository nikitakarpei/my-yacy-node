// Package bundledplugins carries the WebAssembly modules of the searchpage plugins that come with the
// peer.
package bundledplugins

import (
	"embed"
	"io/fs"
)

//go:embed all:modules
var modules embed.FS

func Modules() fs.FS {
	files, _ := fs.Sub(modules, "modules")
	return files
}
