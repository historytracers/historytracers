// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTStaticPagePath(t *testing.T) {
	for path, want := range map[string]string{
		"?page=words":                         "pages/words.html",
		"?page=class_content&arg=sources":     "pages/class_content/sources.html",
		"?page=tree&arg=11111111-1111":        "pages/tree/11111111-1111.html",
		"?page=class_content&arg=main":        "",
		"?page=class_content&arg=../../index": "",
		"/":                                   "",
	} {
		got, ok := htStaticPagePath(path)
		if got != want || ok != (want != "") {
			t.Errorf("%s: got %q, %v; want %q", path, got, ok, want)
		}
	}
}

func TestHTStaticParagraphs(t *testing.T) {
	dates := json.RawMessage(`[{"type":"gregory","year":"862","month":"9","day":"26"},{"type":"gregory","year":"-2600","month":"-1","day":"-1"}]`)
	got := htStaticParagraphs("<p>Born on <htdate0> &amp; <b>known</b> (<htcite0>; <htcite1>).</p><script>x()</script>\n\n## Built in *Abya Yala* in <htdate1>: 2 * 3 * 4", dates)
	want := []string{"Born on September 26, 862 & known.", "Built in Abya Yala in 2600 BCE: 2 * 3 * 4"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestHTGenerateStaticPages(t *testing.T) {
	index, err := os.ReadFile("../../index.html")
	if err != nil {
		t.Fatal(err)
	}
	useTempSource(t)

	const id = "11111111-1111-4111-8111-111111111111"
	files := map[string]string{
		"index.html":                 string(index),
		"lang/en-US/" + id + ".json": `{"title":"Lesson <One>","type":"class","content":[{"id":"a","text":[{"text":"<p>A first paragraph that is long enough to be the description of the page.</p>","date_time":null}]}]}`,
		"lang/en-US/words.json":      `{"title":"Words","type":"index","content":[{"id":"a","page":"class_content","value":[{"id":"` + id + `","name":"One","desc":"First"}]}]}`,
		"lang/en-US/main.json":       `{"title":"Home","type":"class","content":[]}`,
		"lang/en-US/theme.json":      `{"type":"index","content":[]}`,
	}
	for name, content := range files {
		path := CFG.SrcPath + name
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	if err := htGenerateStaticPages(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(CFG.ContentPath + "pages/class_content/" + id + ".html")
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	if strings.Count(page, "canonical href=")+strings.Count(page, "rel=canonical") != 1 {
		t.Error("expected one canonical")
	}
	for _, want := range []string{
		"https://www.historytracers.org/?page=class_content&",
		"arg=" + id,
		"A first paragraph that is long enough",
		"data-home-description=",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, unwanted := range []string{"<title>History Tracers</title>", "text/markdown href=index.md", "#webpage\",\"@type", "<One>"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("unexpected %q", unwanted)
		}
	}

	words, err := os.ReadFile(CFG.ContentPath + "pages/words.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(words), "arg="+id) {
		t.Error("the index page does not link to its content")
	}

	for _, name := range []string{"pages/class_content/main.html", "pages/theme.html"} {
		if htFileExists(CFG.ContentPath + name) {
			t.Errorf("%s must not be created", name)
		}
	}

	// A changed index.html must stop the publication.
	if _, err := htStaticPageHTML("<html></html>", "a", "b", "c", "d"); err == nil {
		t.Error("expected an error when the tags are missing")
	}
}
