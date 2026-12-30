// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	stdhtml "html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"
	"github.com/tdewolff/minify/v2"

	. "github.com/historytracers/common"
)

// The site is a single-page application: without these files every
// "/?page=..." URL returns the same index.html, and search engines group the
// pages as duplicates before running JavaScript. htGenerateStaticPages writes
// one copy of index.html per page, with its own title, description, canonical
// and text. The rules in .htaccess serve each copy at the public URL, so the
// addresses do not change:
//
//	/?page=words                   -> pages/words.html
//	/?page=class_content&arg=<id>  -> pages/class_content/<id>.html
//	/?page=tree&arg=<id>           -> pages/tree/<id>.html
//
// The text is in English, the language search engines receive.

const (
	htStaticPagesDir = "pages"

	// Limit of the text of one page. It is enough to identify the page
	// without making the first download of long family files heavy.
	htStaticTextLimit = 20000

	htStaticTitleTag     = "<title>History Tracers</title>"
	htStaticContainerTag = `<div class="main-data" id="page_data"></div>`
)

var (
	htStaticDescriptionTag = regexp.MustCompile(`<meta name="description" content="([^"]*)">`)
	htStaticAlternateTag   = regexp.MustCompile(`[ \t]*<link rel="alternate" type="text/markdown"[^>]*>\r?\n?`)
	htStaticJSONLD         = regexp.MustCompile(`(?s)(<script type="application/ld\+json" id="htJsonLd">)(.*?)(</script>)`)

	htStaticName       = regexp.MustCompile(`^[0-9a-z_-]+$`)
	htStaticIgnored    = regexp.MustCompile(`(?is)<!--.*?-->|<script\b.*?</script>|<style\b.*?</style>`)
	htStaticBreaks     = regexp.MustCompile(`(?i)</(?:p|li|h[1-6]|tr|div|table|ul|ol)>|<br\s*/?>|\n\s*\n`)
	htStaticHeadings   = regexp.MustCompile(`(?is)<h[1-6][^>]*>.*?</h[1-6]>`)
	htStaticDates      = regexp.MustCompile(`<htdate(\d+)>`)
	htStaticCiteGroup  = regexp.MustCompile(`\(\s*<htcite\d+>[^)]*\)`)
	htStaticCite       = regexp.MustCompile(`<htcite\d+>`)
	htStaticTags       = regexp.MustCompile(`<[^>]*>`)
	htStaticMDLink     = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	htStaticMDEmphasis = regexp.MustCompile(`\*([^\s*](?:[^*\n]*[^\s*])?)\*`)
	htStaticMDLineMark = regexp.MustCompile(`(?m)^[ \t]*(?:#{1,6}|[-*])[ \t]+`)
	htStaticEmptyParen = regexp.MustCompile(`[\s\p{Z}]*\([\s\p{Z}]*\)`) // an icon in the original text
	htStaticSpaces     = regexp.MustCompile(`[\s\p{Z}]+`)
	htStaticPunct      = regexp.MustCompile(` +([.,;:)])`)
	htStaticListStart  = regexp.MustCompile(`^[\s\p{Z}]*[-*|#]`)
	htStaticPrereq     = regexp.MustCompile(`(?i)prerequisites`)
	htStaticEnd        = regexp.MustCompile(`[\s\p{Z}.,;:]+$`)
)

type htStaticText struct {
	Text     string          `json:"text"`
	DateTime json.RawMessage `json:"date_time"`
}

type htStaticItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
}

type htStaticContent struct {
	ID        string          `json:"id"`
	Page      string          `json:"page"`
	Text      json.RawMessage `json:"text"`
	Value     json.RawMessage `json:"value"`
	HTMLValue json.RawMessage `json:"html_value"`
	DateTime  json.RawMessage `json:"date_time"`
}

type htStaticDoc struct {
	Title    string            `json:"title"`
	Type     string            `json:"type"`
	Content  []htStaticContent `json:"content"`
	Common   json.RawMessage   `json:"common"`
	Families []struct {
		Name    string          `json:"name"`
		History json.RawMessage `json:"history"`
		People  []struct {
			Name     string          `json:"name"`
			FullName string          `json:"fullname"`
			History  json.RawMessage `json:"history"`
		} `json:"people"`
	} `json:"families"`
}

// htStaticTexts decodes a list of text blocks. Fields that hold another
// structure in some files are ignored.
func htStaticTexts(raw json.RawMessage) []htStaticText {
	var texts []htStaticText
	if json.Unmarshal(raw, &texts) != nil {
		return nil
	}
	return texts
}

// htStaticDate writes a date in the Gregorian calendar, the default calendar
// of the site.
func htStaticDate(date HTDate) string {
	switch date.DateType {
	case "gregory", "":
		year, err := strconv.Atoi(date.Year)
		if err != nil {
			return ""
		}
		text := date.Year
		if year < 0 {
			text = strconv.Itoa(-year) + " BCE"
		}
		month, errMonth := strconv.Atoi(date.Month)
		day, errDay := strconv.Atoi(date.Day)
		if errMonth == nil && errDay == nil && day > 0 && month >= 1 && month <= 12 {
			text = fmt.Sprintf("%s %d, %s", time.Month(month), day, text)
		}
		return text
	}
	return ""
}

// htStaticParagraphs converts a text of the content files (HTML or Markdown)
// into plain paragraphs, without citations and markup.
func htStaticParagraphs(text string, rawDates json.RawMessage) []string {
	var dates []HTDate
	if json.Unmarshal(rawDates, &dates) != nil {
		dates = nil
	}

	text = htStaticIgnored.ReplaceAllString(text, " ")
	text = htStaticDates.ReplaceAllStringFunc(text, func(marker string) string {
		idx, err := strconv.Atoi(htStaticDates.FindStringSubmatch(marker)[1])
		if err != nil || idx >= len(dates) {
			return ""
		}
		return htStaticDate(dates[idx])
	})
	text = htStaticCiteGroup.ReplaceAllString(text, "")
	text = htStaticCite.ReplaceAllString(text, "")

	var paragraphs []string
	for _, part := range htStaticBreaks.Split(text, -1) {
		part = htStaticTags.ReplaceAllString(part, " ")
		part = htStaticEmptyParen.ReplaceAllString(part, "")
		part = htStaticMDLink.ReplaceAllString(part, "$1")
		part = htStaticMDLineMark.ReplaceAllString(part, "")
		part = strings.NewReplacer("**", "", "`", "").Replace(part)
		part = htStaticMDEmphasis.ReplaceAllString(part, "$1")
		part = htStaticClean(stdhtml.UnescapeString(part))
		if len(part) > 1 {
			paragraphs = append(paragraphs, part)
		}
	}
	return paragraphs
}

func htStaticClean(text string) string {
	text = htStaticSpaces.ReplaceAllString(text, " ")
	return strings.TrimSpace(htStaticPunct.ReplaceAllString(text, "$1"))
}

// htStaticDescription follows htFirstParagraph and htUpdateMetaDescription of
// src/js/ht_common.js, so the description does not change when the page is
// rendered. Keep them in sync.
func htStaticDescription(doc *htStaticDoc) string {
	var groups, prerequisites [][]htStaticText
	for _, content := range doc.Content {
		if htStaticPrereq.MatchString(content.ID) {
			prerequisites = append(prerequisites, htStaticTexts(content.Text))
		} else {
			groups = append(groups, htStaticTexts(content.Text))
		}
	}
	groups = append(groups, htStaticTexts(doc.Common))
	if len(doc.Families) > 0 {
		groups = append(groups, htStaticTexts(doc.Families[0].History))
	}
	groups = append(groups, prerequisites...)

	title := htStaticClean(stdhtml.UnescapeString(htStaticTags.ReplaceAllString(doc.Title, "")))
	desc := htStaticFirstParagraph(groups)
	if desc == "" {
		return title + " - History Tracers"
	}
	desc = title + ": " + desc

	// JavaScript counts UTF-16 units.
	if units := utf16.Encode([]rune(desc)); len(units) > 160 {
		desc = strings.TrimSuffix(string(utf16.Decode(units[:157])), "\uFFFD")
		if cut := strings.LastIndex(desc, " "); cut >= 0 && len(utf16.Encode([]rune(desc[:cut]))) > 100 {
			desc = desc[:cut]
		}
		desc = htStaticEnd.ReplaceAllString(desc, "") + "..."
	}
	return desc
}

func htStaticFirstParagraph(groups [][]htStaticText) string {
	split := regexp.MustCompile(`(?i)\n\s*\n|</p>|<br\s*/?>`)
	for _, group := range groups {
		for _, block := range group {
			for _, text := range split.Split(block.Text, -1) {
				if htStaticDates.MatchString(text) || htStaticListStart.MatchString(text) {
					continue
				}
				text = htStaticHeadings.ReplaceAllString(text, " ")
				text = htStaticCiteGroup.ReplaceAllString(text, "")
				text = htStaticCite.ReplaceAllString(text, "")
				text = htStaticTags.ReplaceAllString(text, " ")
				text = strings.NewReplacer("*", "", "_", "", "`", "", "<", "", ">", "").Replace(text)
				text = htStaticClean(stdhtml.UnescapeString(text))
				if len(utf16.Encode([]rune(text))) >= 60 {
					return text
				}
			}
		}
	}
	return ""
}

// htStaticBody accumulates the escaped text of a page up to
// htStaticTextLimit.
type htStaticBody struct {
	strings.Builder
}

func (b *htStaticBody) add(tag string, text string) {
	if text != "" && b.Len() < htStaticTextLimit {
		b.WriteString("<" + tag + ">" + stdhtml.EscapeString(text) + "</" + tag + ">\n")
	}
}

func (b *htStaticBody) addTexts(texts []htStaticText) {
	for _, text := range texts {
		for _, paragraph := range htStaticParagraphs(text.Text, text.DateTime) {
			b.add("p", paragraph)
		}
	}
}

func (b *htStaticBody) addContent(content *htStaticContent) {
	b.addTexts(htStaticTexts(content.Text))
	b.addTexts(htStaticTexts(content.HTMLValue))

	var value string
	if json.Unmarshal(content.Value, &value) == nil {
		for _, paragraph := range htStaticParagraphs(value, content.DateTime) {
			b.add("p", paragraph)
		}
		return
	}

	var items []htStaticItem
	if json.Unmarshal(content.Value, &items) != nil {
		return
	}
	for _, item := range items {
		name := strings.Join(htStaticParagraphs(item.Name, content.DateTime), " ")
		if name == "" || b.Len() >= htStaticTextLimit {
			continue
		}
		name = stdhtml.EscapeString(name)
		_, err := uuid.Parse(item.ID)
		if err == nil && (content.Page == "class_content" || content.Page == "tree") {
			name = `<a href="?page=` + content.Page + `&amp;arg=` + item.ID + `">` + name + `</a>`
		}
		desc := strings.Join(htStaticParagraphs(item.Desc, nil), " ")
		if desc != "" {
			name += ": " + stdhtml.EscapeString(desc)
		}
		b.WriteString("<p>" + name + "</p>\n")
	}
}

func htStaticDocBody(doc *htStaticDoc) string {
	var body htStaticBody
	body.add("h2", strings.Join(htStaticParagraphs(doc.Title, nil), " "))

	// The prerequisites and the common texts repeat on many pages, so they
	// come after the text that belongs only to this page.
	for i := range doc.Content {
		if !htStaticPrereq.MatchString(doc.Content[i].ID) {
			body.addContent(&doc.Content[i])
		}
	}
	for _, family := range doc.Families {
		body.add("h3", strings.Join(htStaticParagraphs(family.Name, nil), " "))
		body.addTexts(htStaticTexts(family.History))
		for _, person := range family.People {
			name := person.FullName
			if name == "" {
				name = person.Name
			}
			body.add("h4", strings.Join(htStaticParagraphs(name, nil), " "))
			body.addTexts(htStaticTexts(person.History))
		}
	}
	body.addTexts(htStaticTexts(doc.Common))
	for i := range doc.Content {
		if htStaticPrereq.MatchString(doc.Content[i].ID) {
			body.addContent(&doc.Content[i])
		}
	}
	return body.String()
}

// htStaticJSONLDWithoutHome removes the node that describes the homepage.
func htStaticJSONLDWithoutHome(data string) (string, error) {
	var ld map[string]any
	if err := json.Unmarshal([]byte(data), &ld); err != nil {
		return "", err
	}
	graph, _ := ld["@graph"].([]any)
	nodes := []any{}
	for _, node := range graph {
		if values, ok := node.(map[string]any); ok && values["@id"] == "https://www.historytracers.org/#webpage" {
			continue
		}
		nodes = append(nodes, node)
	}
	ld["@graph"] = nodes
	out, err := json.Marshal(ld)
	return string(out), err
}

// htStaticPageHTML builds the page from index.html. It fails when index.html
// no longer has one of the expected tags, instead of publishing pages that are
// silently equal to each other.
func htStaticPageHTML(index string, title string, desc string, canonical string, body string) (string, error) {
	home := htStaticDescriptionTag.FindStringSubmatch(index)
	ld := htStaticJSONLD.FindStringSubmatch(index)
	if home == nil || ld == nil || strings.Count(index, htStaticTitleTag) != 1 || strings.Count(index, htStaticContainerTag) != 1 {
		return "", fmt.Errorf("index.html does not have the title, description, JSON-LD or page_data tags used to create the static pages")
	}
	jsonLD, err := htStaticJSONLDWithoutHome(ld[2])
	if err != nil {
		return "", fmt.Errorf("invalid JSON-LD in index.html: %w", err)
	}

	head := "<title>" + stdhtml.EscapeString(title) + "</title>\n" +
		`  <link rel="canonical" id="htCanonical" href="` + stdhtml.EscapeString(canonical) + `">`
	meta := `<meta name="description" content="` + stdhtml.EscapeString(desc) + `" data-home-description="` + home[1] + `">`

	// The application writes the page in the language of the reader. The
	// static text is removed before the first paint, so the reader does not
	// see it flash.
	container := `<div class="main-data" id="page_data"><div id="htStaticContent">` + "\n" + body +
		`</div><script>document.getElementById("htStaticContent").remove();</script></div>`

	index = htStaticAlternateTag.ReplaceAllString(index, "")
	index = strings.Replace(index, home[0], meta, 1)
	index = strings.Replace(index, ld[0], ld[1]+jsonLD+ld[3], 1)
	index = strings.Replace(index, htStaticTitleTag, head, 1)
	return strings.Replace(index, htStaticContainerTag, container, 1), nil
}

// htStaticPagePath converts a sitemap path into the file that serves it. The
// homepage, also available as arg=main, is index.html itself.
func htStaticPagePath(path string) (string, bool) {
	query, err := url.ParseQuery(strings.TrimPrefix(path, "?"))
	if err != nil {
		return "", false
	}
	page, arg := query.Get("page"), query.Get("arg")
	if !htStaticName.MatchString(page) || arg == "main" {
		return "", false
	}
	if arg == "" {
		return htStaticPagesDir + "/" + page + ".html", true
	}
	if !htStaticName.MatchString(arg) {
		return "", false
	}
	return htStaticPagesDir + "/" + page + "/" + arg + ".html", true
}

func htWriteStaticPage(m *minify.M, index string, path string, title string, desc string, body string) error {
	name, ok := htStaticPagePath(path)
	if !ok {
		return nil
	}
	page, err := htStaticPageHTML(index, title, desc, htSitemapAbsolute(path), body)
	if err != nil {
		return err
	}
	page, err = m.String("text/html", page)
	if err != nil {
		return fmt.Errorf("minifying %s: %w", name, err)
	}
	outFile := CFG.ContentPath + name
	if err := os.MkdirAll(filepath.Dir(outFile), 0755); err != nil {
		return err
	}
	return os.WriteFile(outFile, []byte(page), 0644)
}

// htGenerateStaticPage writes the static copy of one content file. Files
// without a public page are ignored.
func htGenerateStaticPage(m *minify.M, index string, id string) error {
	data, err := os.ReadFile(fmt.Sprintf("%slang/en-US/%s.json", CFG.SrcPath, id))
	if err != nil {
		return err
	}
	var kind struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(data, &kind) != nil {
		return nil
	}
	path, ok := htSitemapPathForFile(id, strings.TrimSpace(kind.Type))
	if !ok || path == "/" {
		return nil
	}

	var doc htStaticDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("static page of %s: %w", id, err)
	}
	title := strings.Join(htStaticParagraphs(doc.Title, nil), " ")
	if title == "" {
		return fmt.Errorf("static page of %s: the file has no title", id)
	}
	return htWriteStaticPage(m, index, path, title, htStaticDescription(&doc), htStaticDocBody(&doc))
}

// htGenerateLicensePage handles the only public page without a content file.
func htGenerateLicensePage(m *minify.M, index string) error {
	data, err := os.ReadFile(CFG.SrcPath + "bodies/license.html")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var body htStaticBody
	body.add("h2", "License")
	body.addTexts([]htStaticText{{Text: string(data)}})
	return htWriteStaticPage(m, index, "?page=license", "License",
		"License - History Tracers: text of the license of the History Tracers software.", body.String())
}

func htStaticMinifier() *minify.M {
	m := minify.New()
	htRegisterMinifier(m, "text/html")
	return m
}

// htGenerateStaticPages writes the static copies of every public page.
func htGenerateStaticPages() error {
	index, err := os.ReadFile(CFG.SrcPath + "index.html")
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(CFG.SrcPath + "lang/en-US/")
	if err != nil {
		return err
	}

	ids := make(chan string)
	errs := make(chan error, len(entries))
	var wg sync.WaitGroup
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m := htStaticMinifier()
			for id := range ids {
				if err := htGenerateStaticPage(m, string(index), id); err != nil {
					errs <- err
				}
			}
		}()
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			ids <- strings.TrimSuffix(entry.Name(), ".json")
		}
	}
	close(ids)
	wg.Wait()
	close(errs)
	for err := range errs {
		return err
	}
	return htGenerateLicensePage(htStaticMinifier(), string(index))
}
