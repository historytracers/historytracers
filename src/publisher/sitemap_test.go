// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	. "github.com/historytracers/common"
)

func writeTestSitemap(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}

	content := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://www.historytracers.org/</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
  <url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=11111111-1111-4111-8111-111111111111</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
  <url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=22222222-2222-4222-8222-222222222222</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
</urlset>
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestHTUpdateSitemapLastmod(t *testing.T) {
	useTempSource(t)

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	// 1788576533 == 2026-09-05T02:48:53Z
	htUpdateSitemapLastmod("11111111-1111-4111-8111-111111111111", "1788576533")

	for _, path := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)

		want := `<url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=11111111-1111-4111-8111-111111111111</loc><lastmod>2026-09-05T02:48:53Z</lastmod></url>`
		if !strings.Contains(text, want) {
			t.Errorf("%s: expected updated entry %q in:\n%s", path, want, text)
		}

		untouched := `<url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=22222222-2222-4222-8222-222222222222</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>`
		if !strings.Contains(text, untouched) {
			t.Errorf("%s: entry for the other UUID was modified in:\n%s", path, text)
		}
	}
}

func TestHTLoadClassFileFormatUpdatesSitemapLastmod(t *testing.T) {
	useTempSource(t)

	const name = "11111111-1111-4111-8111-111111111111"
	lang := "en-US"

	content := `{
   "type": "class",
   "version": 2,
   "title": "Test",
   "content": [],
   "sources": null,
   "last_update": ["1000000000"]
}`
	path := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	// htLoadClassFileFormat consults the sources database even when the file
	// has no sources; an empty placeholder is enough because there are none.
	dbDir := filepath.Join(CFG.SrcPath, "lang", "sources")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dbDir, "history_tracers.db"), nil, 0644); err != nil {
		t.Fatal(err)
	}

	previous := htGitModifiedMap
	htGitModifiedMap = map[string]bool{path: true}
	t.Cleanup(func() { htGitModifiedMap = previous })

	var cf ClassTemplateFile
	if _, err := htLoadClassFileFormat(&cf, name, lang); err != nil {
		t.Fatal(err)
	}
	// Use the exact timestamp written to the class JSON instead of a second
	// time.Now() call, which could tick into the next second and make the
	// assertion flaky.
	seconds, err := strconv.ParseInt(cf.LastUpdate[0], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	lastmod := time.Unix(seconds, 0).UTC().Format(time.RFC3339)

	for _, sitemapPath := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(sitemapPath)
		if err != nil {
			t.Fatal(err)
		}
		entry := `<url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=` + name + `</loc><lastmod>` + lastmod + `</lastmod></url>`
		if !strings.Contains(string(data), entry) {
			t.Errorf("%s: expected lastmod %q for %s in:\n%s", sitemapPath, lastmod, name, string(data))
		}
	}
}

func TestHTUpdateSitemapLastmodIgnoresInvalidInput(t *testing.T) {
	useTempSource(t)

	path := CFG.SrcPath + "sitemap.xml"
	writeTestSitemap(t, path)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	// Not a UUID, and no sitemap file under www for these calls.
	htUpdateSitemapLastmod("main", "1788576533")
	htUpdateSitemapLastmod("11111111-1111-4111-8111-111111111111", "not-a-timestamp")
	htUpdateSitemapLastmod("33333333-3333-4333-8333-333333333333", "1788576533") // no sitemap entry

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("sitemap should be unchanged for invalid input, got:\n%s", string(after))
	}
}
