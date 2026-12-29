// Package bundledplugins carries the WebAssembly modules of the searchpage plugins that come with the
// peer.
package bundledplugins

import (
	"embed"
	"io/fs"
)

//go:embed all:files
var embeddedFiles embed.FS

func Files() fs.FS {
	files, _ := fs.Sub(embeddedFiles, "files")
	return files
}
