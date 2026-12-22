// Package webui serves the dashboard, which is built from web/ and embedded in the app.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var built embed.FS

const (
	// The dashboard loads nothing from anywhere but this app. The data: and blob: images are the previews of
	// photos that are about to be uploaded.
	contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; " +
		"img-src 'self' data: blob:; connect-src 'self'; base-uri 'none'; form-action 'none'; " +
		"frame-ancestors 'none'"

	// A build gives every file under assets/ a name with its content's hash in it
	hashedDirectory = "assets/"
	cacheForever    = "public, max-age=31536000, immutable"
)

// contentTypes is spelled out because the system's own table differs between computers, and the wrong type
// keeps a browser from running a script.
var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".png":  "image/png",
	".svg":  "image/svg+xml",
	".json": "application/json",
}

const notBuiltPage = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Celestial Melody</title>
<h1>The dashboard has not been built</h1>
<p>Run <code>npm install</code> and <code>npm run build</code> in <code>web/</code>, then start the app again.</p>
`

// Handler serves the dashboard at the root of a site. Every page of it is index.html: the page's own address
// is in the fragment, which a browser does not send.
func Handler() http.Handler {
	files, err := fs.Sub(built, "dist")
	if err != nil {
		// Only possible if the name above and the embed directive disagree
		panic(err)
	}
	return handler(files)
}

func handler(files fs.FS) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		header := response.Header()
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "same-origin")
		// Kept only for the files below, whose names change with their content
		header.Set("Cache-Control", "no-store")

		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			header.Set("Allow", "GET, HEAD")
			http.Error(response, "the dashboard can only be read", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(request.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		contentType, isServed := contentTypes[path.Ext(name)]
		content, err := fs.ReadFile(files, name)
		switch {
		case name == "index.html" && err != nil:
			header.Set("Content-Type", contentTypes[".html"])
			response.WriteHeader(http.StatusServiceUnavailable)
			response.Write([]byte(notBuiltPage))
			return
		case err != nil || !isServed:
			http.Error(response, "there is no such page", http.StatusNotFound)
			return
		}

		if strings.HasPrefix(name, hashedDirectory) {
			header.Set("Cache-Control", cacheForever)
		}
		header.Set("Content-Type", contentType)
		response.Write(content)
	})
}
