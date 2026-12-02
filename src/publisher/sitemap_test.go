// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
  <url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=main</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
  <url><loc>https://www.historytracers.org/index.html?page=first_steps_volume2</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
  <url><loc>https://www.historytracers.org/index.html?page=math_games</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>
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

func TestHTUpdateSitemapLastmodUpdatesIndex(t *testing.T) {
	useTempSource(t)

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	// 1788576533 == 2026-09-05T02:48:53Z
	htUpdateSitemapLastmod("first_steps_volume2", "1788576533")

	for _, path := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)

		want := `<url><loc>https://www.historytracers.org/index.html?page=first_steps_volume2</loc><lastmod>2026-09-05T02:48:53Z</lastmod></url>`
		if !strings.Contains(text, want) {
			t.Errorf("%s: expected updated index entry %q in:\n%s", path, want, text)
		}

		untouched := `<url><loc>https://www.historytracers.org/index.html?page=math_games</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>`
		if !strings.Contains(text, untouched) {
			t.Errorf("%s: entry for the other index was modified in:\n%s", path, text)
		}
	}
}

func TestHTUpdateSitemapLastmodUpdatesNonUUIDPage(t *testing.T) {
	useTempSource(t)

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	htUpdateSitemapLastmod("main", "1788576533")

	for _, path := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := `<url><loc>https://www.historytracers.org/index.html?page=class_content&amp;arg=main</loc><lastmod>2026-09-05T02:48:53Z</lastmod></url>`
		if !strings.Contains(string(data), want) {
			t.Errorf("%s: expected updated non-UUID page %q in:\n%s", path, want, string(data))
		}
	}
}

func TestHTGenerateSitemapUpdatesOnlyModifiedIndexes(t *testing.T) {
	dir := useTempSource(t)

	langDir := filepath.Join(dir, "lang", "en-US")
	if err := os.MkdirAll(langDir, 0755); err != nil {
		t.Fatal(err)
	}

	writeIndex := func(name string, lastUpdate string) {
		t.Helper()
		index := ClassIdx{Title: name, Type: "index", LastUpdate: []string{lastUpdate}}
		payload, err := json.Marshal(index)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(langDir, name+".json"), payload, 0644); err != nil {
			t.Fatal(err)
		}
	}

	// first_steps_volume2 has a newer last_update but was not modified in
	// this run, so its published date must stay. math_games was modified and
	// must receive a fresh timestamp.
	writeIndex("first_steps_volume2", "1788576533") // 2026-09-05T02:48:53Z
	writeIndex("math_games", "1000000000")          // 2001-09-09T01:46:40Z

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	previous := htGitModifiedMap
	htGitModifiedMap = map[string]bool{
		filepath.Join(langDir, "math_games.json"): true,
	}
	t.Cleanup(func() { htGitModifiedMap = previous })

	before := time.Now().UTC().Add(-time.Second)
	htGenerateSitemap()
	after := time.Now().UTC().Add(time.Second)

	lastmodPattern := regexp.MustCompile(`<loc>https://www\.historytracers\.org/index\.html\?page=math_games</loc><lastmod>([^<]+)</lastmod>`)
	for _, path := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)

		untouched := `<url><loc>https://www.historytracers.org/index.html?page=first_steps_volume2</loc><lastmod>2020-01-01T00:00:00Z</lastmod></url>`
		if !strings.Contains(text, untouched) {
			t.Errorf("%s: unmodified index date must not change in:\n%s", path, text)
		}

		match := lastmodPattern.FindStringSubmatch(text)
		if match == nil {
			t.Fatalf("%s: modified index entry not found in:\n%s", path, text)
		}
		updated, err := time.Parse(time.RFC3339, match[1])
		if err != nil {
			t.Fatalf("%s: invalid lastmod %q: %v", path, match[1], err)
		}
		if updated.Before(before) || updated.After(after) {
			t.Errorf("%s: modified index lastmod = %s, want between %s and %s", path, updated, before, after)
		}
	}
}

func TestHTConvertIndexTextToAudioUpdatesIndexSitemapLastmod(t *testing.T) {
	dir := useTempSource(t)

	const indexName = "first_steps_volume2"
	lang := "en-US"
	indexPath := filepath.Join(dir, "lang", lang, indexName+".json")
	if err := os.MkdirAll(filepath.Dir(indexPath), 0755); err != nil {
		t.Fatal(err)
	}

	index := ClassIdx{
		Title:      "Index",
		Type:       "index",
		LastUpdate: []string{"1000000000"},
	}
	payload, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(indexPath, payload, 0644); err != nil {
		t.Fatal(err)
	}

	srcSitemap := CFG.SrcPath + "sitemap.xml"
	wwwSitemap := CFG.ContentPath + "sitemap.xml"
	writeTestSitemap(t, srcSitemap)
	writeTestSitemap(t, wwwSitemap)

	previous := htGitModifiedMap
	htGitModifiedMap = map[string]bool{indexPath: true}
	t.Cleanup(func() { htGitModifiedMap = previous })

	htConvertIndexTextToAudio(indexName, indexPath, lang)

	updated, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	var written ClassIdx
	if err := json.Unmarshal(updated, &written); err != nil {
		t.Fatal(err)
	}
	if len(written.LastUpdate) == 0 {
		t.Fatal("index last_update was not written")
	}
	seconds, err := strconv.ParseInt(written.LastUpdate[0], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	lastmod := time.Unix(seconds, 0).UTC().Format(time.RFC3339)

	for _, path := range []string{srcSitemap, wwwSitemap} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := `<url><loc>https://www.historytracers.org/index.html?page=` + indexName + `</loc><lastmod>` + lastmod + `</lastmod></url>`
		if !strings.Contains(string(data), want) {
			t.Errorf("%s: expected lastmod %q for %s in:\n%s", path, lastmod, indexName, string(data))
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

	// An unknown non-UUID page, an invalid timestamp, and a UUID with no
	// sitemap entry must all leave the sitemap untouched.
	htUpdateSitemapLastmod("not_a_page", "1788576533")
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
