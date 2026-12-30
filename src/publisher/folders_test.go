// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"strings"
	"testing"
)

func TestHTWriteFolderPages(t *testing.T) {
	useTempSource(t)
	for _, dir := range []string{"js", "lang/en-US", "pages/tree", ".well-known/mcp"} {
		if err := os.MkdirAll(CFG.ContentPath+dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := htWriteFolderPages(); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string][]string{
		"js":         {"<title>Folder js/ - History Tracers</title>", `href="../"`, "noindex"},
		"lang":       {"<title>Folder lang/ - History Tracers</title>", `href="../"`},
		"lang/en-US": {"<title>Folder lang/en-US/ - History Tracers</title>", `href="../../"`},
	} {
		data, err := os.ReadFile(CFG.ContentPath + name + "/index.html")
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range want {
			if !strings.Contains(string(data), text) {
				t.Errorf("%s: missing %q", name, text)
			}
		}
	}
	for _, name := range []string{"", "pages/", "pages/tree/", ".well-known/", ".well-known/mcp/"} {
		if htFileExists(CFG.ContentPath + name + "index.html") {
			t.Errorf("%sindex.html must not be created", name)
		}
	}
}
