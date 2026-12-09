package web

import "embed"

//go:embed index.html styles.css app.js favicon.svg fonts/*.woff2
var Assets embed.FS
