// Package web embeds the static frontend (HTML, JS, CSS) served by the Go app.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:static
var embedded embed.FS

// Static returns the frontend filesystem rooted at the static directory.
func Static() fs.FS {
	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		panic(err)
	}
	return sub
}
