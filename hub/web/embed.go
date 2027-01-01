// Package web embeds the built Angular application in the hub binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files returns the built web application. It is empty until "npm run build" has run.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist/app")
	if err != nil {
		panic(err) // Only possible with an invalid constant path.
	}
	return files
}
