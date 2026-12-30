// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	stdhtml "html"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Page shown when a reader opens a folder of the site (e.g. /js/). %[1]s is
// the folder and %[2]s the relative link to the homepage. The folder makes
// each title unique, and noindex keeps these pages out of search results.
const htFolderPage = `<!DOCTYPE html>
<html lang="en-US">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<meta name="robots" content="noindex">
<title>Folder %[1]s - History Tracers</title>
<style>body{font-family:sans-serif;line-height:1.5;max-width:40em;margin:2em auto;padding:0 1em;overflow-wrap:anywhere}</style>
</head>
<body>
<h1>%[1]s</h1>
<p>This folder keeps files that the site uses. To read our texts, please go to the <a href="%[2]s">History Tracers homepage</a>.</p>
<p lang="es-ES">Esta carpeta guarda archivos que el sitio utiliza. Para leer nuestros textos, vaya a la <a href="%[2]s">página de inicio de History Tracers</a>.</p>
<p lang="pt-BR">Esta pasta guarda arquivos que o site utiliza. Para ler nossos textos, vá para a <a href="%[2]s">página inicial do History Tracers</a>.</p>
</body>
</html>
`

// htWriteFolderPages creates an index.html in every published folder. The
// root has the homepage, hidden folders (.well-known) are only for programs,
// and .htaccess redirects pages/ because its file names are page names.
func htWriteFolderPages() error {
	root := filepath.Clean(CFG.ContentPath)
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() || path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		folder := filepath.ToSlash(rel)
		if strings.HasPrefix(entry.Name(), ".") || folder == htStaticPagesDir {
			return filepath.SkipDir
		}

		outFile := filepath.Join(path, "index.html")
		if htFileExists(outFile) {
			return nil
		}
		home := strings.Repeat("../", strings.Count(folder, "/")+1)
		page := fmt.Sprintf(htFolderPage, stdhtml.EscapeString(folder+"/"), home)
		return os.WriteFile(outFile, []byte(page), 0644)
	})
}
