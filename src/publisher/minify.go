// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	mjson "github.com/tdewolff/minify/v2/json"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type HTFileChanged struct {
	FileName string
	Equal    bool
}

// COMMON
const (
	HTCSSCommon = iota
	HTCSSMath
	HTJSCommon
	HTJSMath
	HTJSYupana
	HTJSChart

	HTLastFile
)

var htFiles [HTLastFile]string = [HTLastFile]string{"ht_common.css", "ht_math.css", "ht_common.js",
	"ht_math.js", "ht_yupana.js", "ht_chart.js"}

const (
	HTDirBodies = iota
	HTDirCSS
	HTDirCSV
	HTDirGEDCOM
	HTDirImages
	HTDirJS
	HTDirLang
	HTDirLangSources
	HTDirLangEnUS
	HTDirLangEnUSGames
	HTDirLangEnUSSmartphone
	HTDirLangEsES
	HTDirLangEsESGames
	HTDirLangEsESSmartphone
	HTDirLangPtBR
	HTDirLangPtBRGames
	HTDirLangPtBRSmartphone
	HTDirWebFonts
)

var htDirectories []string = []string{"bodies", "css", "csv", "gedcom", "images", "js", "lang",
	"lang/sources", "lang/en-US", "lang/en-US/smGame", "lang/en-US/smartphone",
	"lang/es-ES", "lang/es-ES/smGame", "lang/es-ES/smartphone", "lang/pt-BR",
	"lang/pt-BR/smGame", "lang/pt-BR/smartphone", "webfonts"}

var readmePattern = regexp.MustCompile("^README")
var htPattern = regexp.MustCompile("^ht_")
var faPattern = regexp.MustCompile("^fa_")
var chartPattern = regexp.MustCompile("^chart_")
var jqueryPattern = regexp.MustCompile("^jquery-")
var showdownPattern = regexp.MustCompile("^showdown.")
var rewriteHTML bool = false

// htMinifyJob is a single, self-contained file minification task. Each job
// references a distinct pair of input/output files, so the same file can
// never be processed by more than one worker at a time.
type htMinifyJob struct {
	MinifyType string
	InFile     string
	OutFile    string
}

// htRegisterMinifier registers the minifier matching the given mediatype on
// an minify.M instance. Only the relevant minifier is registered so that
// other minifiers never touch content of a different type (e.g. inline JS
// inside HTML must not be run through the JS minifier).
func htRegisterMinifier(m *minify.M, minifyType string) {
	switch minifyType {
	case "application/json":
		m.AddFunc("application/json", mjson.Minify)
	case "application/javascript":
		m.AddFunc("application/javascript", js.Minify)
	case "text/css":
		m.AddFunc("text/css", css.Minify)
	case "text/html":
		m.AddFunc("text/html", html.Minify)
	}
}

// htRunMinifyParallel runs the given jobs concurrently, one worker per
// available processor. Each worker owns its own minify.M instance (the
// minify library is not safe for concurrent use of a single instance), and
// the caller blocks until every job has finished. The first error (if any)
// is returned.
func htRunMinifyParallel(jobs []htMinifyJob) error {
	if len(jobs) == 0 {
		return nil
	}

	numWorkers := runtime.NumCPU()
	if numWorkers > len(jobs) {
		numWorkers = len(jobs)
	}

	jobCh := make(chan htMinifyJob)
	errCh := make(chan error, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ms := make(map[string]*minify.M)
			for job := range jobCh {
				m := ms[job.MinifyType]
				if m == nil {
					m = minify.New()
					htRegisterMinifier(m, job.MinifyType)
					ms[job.MinifyType] = m
				}
				if err := htMinifyCommonFile(m, job.MinifyType, job.InFile, job.OutFile); err != nil {
					errCh <- err
				}
			}
		}()
	}

	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)
	wg.Wait()
	close(errCh)

	for err := range errCh {
		return err
	}
	return nil
}

func htMinifyCreateDirectories() {
	htCreateDirectory(CFG.ContentPath)
	var localPath string

	for _, dir := range htDirectories {
		localPath = CFG.ContentPath + dir
		if verboseFlag {
			fmt.Println("Creating directory", localPath)
		}
		htCreateDirectory(localPath)
	}
}

func htMinifyRemoveOldContent() {
	err := os.RemoveAll(CFG.ContentPath)
	if err != nil {
		panic(err)
	}
}

func htMinifyCommonFile(m *minify.M, minifyType string, inFile string, outFile string) error {
	r, err1 := os.Open(inFile)
	if err1 != nil {
		return err1
	}
	defer r.Close()

	w, err2 := os.Create(outFile)
	if err2 != nil {
		return err2
	}
	defer w.Close()

	if err3 := m.Minify(minifyType, w, r); err3 != nil {
		return err3
	}

	return w.Close()
}

func htUpdateHTCSS() error {
	var finalFile string
	var outFile string
	var inFile string

	m := minify.New()
	m.AddFunc("text/css", css.Minify)

	srcBodies := fmt.Sprintf("%ssrc/css/", CFG.SrcPath)
	entries, err := os.ReadDir(srcBodies)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	inBodies := fmt.Sprintf("%scss/", CFG.SrcPath)
	outBodies := fmt.Sprintf("%scss/", CFG.ContentPath)

	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%s%s", srcBodies, strID)
	defer os.Remove(tmpFile)
	var cssErr error
	for _, fileName := range entries {
		if fileName.IsDir() {
			continue
		}
		inFile = fmt.Sprintf("%s%s", srcBodies, fileName.Name())

		// Never publish the temporary file when minification failed: it
		// would hold a partial (or the previous file's) output. Continue with
		// the remaining stylesheets but keep the failure to return.
		if err := htMinifyCSSFile(m, inFile, tmpFile); err != nil {
			os.Remove(tmpFile)
			fmt.Fprintln(os.Stderr, "ERROR minifying", inFile, ":", err)
			if cssErr == nil {
				cssErr = err
			}
			continue
		}

		outFile = fmt.Sprintf("%s%s", inBodies, fileName.Name())
		finalFile = fmt.Sprintf("%s%s", outBodies, fileName.Name())

		equal, err := HTAreFilesEqual(tmpFile, outFile)
		if !equal && err == nil {
			rewriteHTML = true
		}

		if err := HTCopyFilesWithoutChanges(finalFile, tmpFile); err != nil {
			return err
		}
		if err := HTCopyFilesWithoutChanges(outFile, finalFile); err != nil {
			return err
		}
	}

	return cssErr
}

// CSS
func htParseCSS(fileName string) bool {
	if faPattern.MatchString(fileName) {
		return true
	}
	return false
}

func htMinifyCSSFile(m *minify.M, inFile string, outFile string) error {
	if verboseFlag {
		fmt.Println("Minifying CSS", outFile)
	}
	return htMinifyCommonFile(m, "text/css", inFile, outFile)
}

func htMinifyCSS() {
	var outFile string
	var inFile string

	m := minify.New()
	m.AddFunc("text/css", css.Minify)

	// Copy only Font Awesome
	outBodies := fmt.Sprintf("%scss/", CFG.ContentPath)
	inBodies := fmt.Sprintf("%scss/", CFG.SrcPath)
	entries, err := os.ReadDir(inBodies)
	if err != nil {
		panic(err)
	}

	for _, fileName := range entries {
		if htParseCSS(fileName.Name()) == false {
			continue
		}

		outFile = fmt.Sprintf("%s%s", outBodies, fileName.Name())
		inFile = fmt.Sprintf("%s%s", inBodies, fileName.Name())
		HTCopyFilesWithoutChanges(outFile, inFile)
	}
}

// JSON
func htParseJSON(fileName string) bool {
	if readmePattern.MatchString(fileName) {
		return false
	}
	if fileName == "smGame" {
		return false
	}
	if !strings.HasSuffix(fileName, ".json") {
		return false
	}
	return true
}

func htRewriteAndMinifySMSubDir(lang string, srcDir string, outDir string, rewriteSource bool) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return
	}

	// Rewrites mutate global source maps, so they must run sequentially.
	var jobs []htMinifyJob
	var tmpFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		smGameFile := srcDir + entry.Name()
		inFile := smGameFile

		if rewriteSource {
			err = htRewriteSMGame(lang, smGameFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, "ERROR rewriting SMGame:", err)
			}
		} else {
			// Content lives in another repository (common). Transform it
			// into a temporary file without modifying the source, and use that
			// temporary file as the minification input.
			tmpFile, err := htTransformSMGame(lang, smGameFile)
			if err != nil {
				fmt.Fprintln(os.Stderr, "ERROR transforming SMGame:", err)
				continue
			}
			inFile = tmpFile
			tmpFiles = append(tmpFiles, tmpFile)
		}

		jobs = append(jobs, htMinifyJob{
			MinifyType: "application/json",
			InFile:     inFile,
			OutFile:    outDir + entry.Name(),
		})
	}

	err = htRunMinifyParallel(jobs)
	if err != nil {
		panic(err)
	}

	for _, tmpFile := range tmpFiles {
		err = os.Remove(tmpFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR removing tmp %s: %v\n", tmpFile, err)
		}
	}
}

func htRewriteAndMinifySMGame(lang string) {
	// smGame content stays in lang/<lang>/smGame/
	htRewriteAndMinifySMSubDir(lang,
		fmt.Sprintf("%slang/%s/smGame/", CFG.SrcPath, lang),
		fmt.Sprintf("%slang/%s/smGame/", CFG.ContentPath, lang), true)
	// smartphone content moved to common/src/smartphone/<lang>/ but the
	// published output keeps the historical lang/<lang>/smartphone/ location.
	// The source lives in another repository, so it must never be rewritten.
	htRewriteAndMinifySMSubDir(lang,
		fmt.Sprintf("%scommon/src/smartphone/%s/", CFG.SrcPath, lang),
		fmt.Sprintf("%slang/%s/smartphone/", CFG.ContentPath, lang), false)
}

func htMinifyJSON() {
	var jobs []htMinifyJob

	for i := HTDirLangSources; i < HTDirWebFonts; i++ {
		if i == HTDirLangSources {
			continue
		}
		if i == HTDirLangEnUSSmartphone || i == HTDirLangEsESSmartphone || i == HTDirLangPtBRSmartphone {
			// Smartphone content now lives in common/src/smartphone/ and
			// is handled by htRewriteAndMinifySMGame.
			continue
		}

		outBodies := fmt.Sprintf("%s%s/", CFG.ContentPath, htDirectories[i])
		inBodies := fmt.Sprintf("%s%s/", CFG.SrcPath, htDirectories[i])
		entries, err1 := os.ReadDir(inBodies)
		if err1 != nil {
			panic(err1)
		}

		for _, fileName := range entries {
			if fileName.IsDir() {
				continue
			}
			if htParseJSON(fileName.Name()) == false {
				continue
			}

			jobs = append(jobs, htMinifyJob{
				MinifyType: "application/json",
				InFile:     fmt.Sprintf("%s%s", inBodies, fileName.Name()),
				OutFile:    fmt.Sprintf("%s%s", outBodies, fileName.Name()),
			})
		}
	}

	err := htRunMinifyParallel(jobs)
	if err != nil {
		panic(err)
	}
}

func htMinifySourcesFromDB() {
	dbPath := fmt.Sprintf("%slang/sources/history_tracers.db", CFG.SrcPath)
	outDir := fmt.Sprintf("%slang/sources/", CFG.ContentPath)

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		panic(fmt.Errorf("database file not found: %s", dbPath))
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		panic(fmt.Errorf("failed to open database: %w", err))
	}
	defer db.Close()

	rows, err := db.Query("SELECT fil_id FROM files ORDER BY fil_id")
	if err != nil {
		panic(fmt.Errorf("failed to query files: %w", err))
	}
	defer rows.Close()

	var jobs []htMinifyJob
	for rows.Next() {
		var fileID string
		if err := rows.Scan(&fileID); err != nil {
			panic(fmt.Errorf("failed to scan file ID: %w", err))
		}

		job, ok, err := htSourceFileMinifyJob(db, fileID, outDir)
		if err != nil {
			panic(err)
		}
		if !ok {
			continue
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		panic(fmt.Errorf("failed to iterate files: %w", err))
	}

	if err := htRunSourceFileJobs(jobs); err != nil {
		panic(err)
	}
}

// htSourceFileMinifyJob writes the sources of one file, read from the
// database, to a temporary JSON file in outDir and returns the job that
// minifies it into outDir/<fileID>.json. ok is false when the database has no
// source file for fileID.
func htSourceFileMinifyJob(db *sql.DB, fileID string, outDir string) (htMinifyJob, bool, error) {
	sf, err := htLoadHTSourceFileFromDB(db, fileID)
	if err != nil {
		return htMinifyJob{}, false, fmt.Errorf("failed to load source file %s: %w", fileID, err)
	}
	if sf == nil {
		return htMinifyJob{}, false, nil
	}

	id := uuid.New()
	tmpFile := fmt.Sprintf("%s%s.tmp", outDir, id.String())

	fp, err := os.Create(tmpFile)
	if err != nil {
		return htMinifyJob{}, false, fmt.Errorf("failed to create tmp file %s: %w", tmpFile, err)
	}
	e := json.NewEncoder(fp)
	e.SetEscapeHTML(false)
	if err := e.Encode(sf); err != nil {
		fp.Close()
		os.Remove(tmpFile)
		return htMinifyJob{}, false, fmt.Errorf("failed to write tmp file %s: %w", tmpFile, err)
	}
	if err := fp.Close(); err != nil {
		os.Remove(tmpFile)
		return htMinifyJob{}, false, fmt.Errorf("failed to close tmp file %s: %w", tmpFile, err)
	}

	return htMinifyJob{
		MinifyType: "application/json",
		InFile:     tmpFile,
		OutFile:    outDir + fileID + ".json",
	}, true, nil
}

// htRunSourceFileJobs minifies the temporary source files created by
// htSourceFileMinifyJob and removes them afterwards, also when minification
// fails.
func htRunSourceFileJobs(jobs []htMinifyJob) error {
	defer func() {
		for _, job := range jobs {
			if err := os.Remove(job.InFile); err != nil {
				fmt.Fprintf(os.Stderr, "ERROR removing tmp %s: %v\n", job.InFile, err)
			}
		}
	}()

	if err := htRunMinifyParallel(jobs); err != nil {
		return fmt.Errorf("failed to minify source files: %w", err)
	}
	return nil
}

func htCopyJSONWithoutChanges() {
	dstFile := fmt.Sprintf("%slang/lang_list.json", CFG.ContentPath)
	srcFile := fmt.Sprintf("%slang/lang_list.json", CFG.SrcPath)
	err := HTCopyFilesWithoutChanges(dstFile, srcFile)
	if err != nil {
		panic(err)
	}
}

// JS
func htMinifyJSFile(m *minify.M, inFile string, outFile string) error {
	if verboseFlag {
		fmt.Println("Minifying JS", outFile)
	}
	return htMinifyCommonFile(m, "application/javascript", inFile, outFile)
}

func htParseJS(fileName string, dstFile string, srcFile string) bool {
	if readmePattern.MatchString(fileName) {
		return false
	}

	if chartPattern.MatchString(fileName) ||
		jqueryPattern.MatchString(fileName) ||
		showdownPattern.MatchString(fileName) {
		err := HTCopyFilesWithoutChanges(dstFile, srcFile)
		if err != nil {
			panic(err)
		}
		return false
	}
	return true
}

func htMinifyJS() {
	var jobs []htMinifyJob

	outBodies := fmt.Sprintf("%sjs/", CFG.ContentPath)
	inBodies := fmt.Sprintf("%sjs/", CFG.SrcPath)
	entries, err1 := os.ReadDir(inBodies)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		outFile := fmt.Sprintf("%s%s", outBodies, fileName.Name())
		inFile := fmt.Sprintf("%s%s", inBodies, fileName.Name())
		if htParseJS(fileName.Name(), outFile, inFile) == false {
			continue
		}

		jobs = append(jobs, htMinifyJob{
			MinifyType: "application/javascript",
			InFile:     inFile,
			OutFile:    outFile,
		})
	}

	err := htRunMinifyParallel(jobs)
	if err != nil {
		panic(err)
	}
}

func htUpdateHTJS() {
	var finalFile string
	var outFile string
	var inFile string

	m := minify.New()
	m.AddFunc("application/javascript", js.Minify)

	srcBodies := fmt.Sprintf("%ssrc/js/", CFG.SrcPath)
	entries, err := os.ReadDir(srcBodies)
	if err != nil {
		panic(err)
	}

	inBodies := fmt.Sprintf("%sjs/", CFG.SrcPath)
	outBodies := fmt.Sprintf("%sjs/", CFG.ContentPath)

	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%s%s", srcBodies, strID)
	defer os.Remove(tmpFile)
	for _, fileName := range entries {
		if htPattern.MatchString(fileName.Name()) == false {
			continue
		}
		inFile = fmt.Sprintf("%s%s", srcBodies, fileName.Name())

		if err := htMinifyJSFile(m, inFile, tmpFile); err != nil {
			os.Remove(tmpFile)
			panic(fmt.Errorf("minifying %s: %w", inFile, err))
		}

		outFile = fmt.Sprintf("%s%s", inBodies, fileName.Name())
		finalFile = fmt.Sprintf("%s%s", outBodies, fileName.Name())

		equal, err := HTAreFilesEqual(tmpFile, outFile)
		if !equal && err == nil {
			rewriteHTML = true
		}

		if err := HTCopyFilesWithoutChanges(finalFile, tmpFile); err != nil {
			panic(err)
		}
		if err := HTCopyFilesWithoutChanges(outFile, finalFile); err != nil {
			panic(err)
		}
	}
}

// HTML
func htUpdateIndex() {
	indexFile := fmt.Sprintf("%sindex.html", CFG.SrcPath)
	index, err := os.ReadFile(indexFile)
	if err != nil {
		panic(err)
	}

	now := fmt.Sprintf("%d", time.Now().Unix())

	// Replace ALL numeric version timestamps (?v=digits) in the file.
	// UUID-based values (?v=hex-...) are left untouched.
	re := regexp.MustCompile(`\?v=\d+`)
	str := re.ReplaceAllString(string(index), "?v="+now)

	err = os.WriteFile(indexFile, []byte(str), 0644)
	if err != nil {
		panic(err)
	}
}

func htMinifyHTML() {
	var jobs []htMinifyJob

	jobs = append(jobs, htMinifyJob{
		MinifyType: "text/html",
		InFile:     fmt.Sprintf("%sindex.html", CFG.SrcPath),
		OutFile:    fmt.Sprintf("%sindex.html", CFG.ContentPath),
	})

	outBodies := fmt.Sprintf("%sbodies/", CFG.ContentPath)
	inBodies := fmt.Sprintf("%sbodies/", CFG.SrcPath)
	entries, err1 := os.ReadDir(inBodies)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		jobs = append(jobs, htMinifyJob{
			MinifyType: "text/html",
			InFile:     fmt.Sprintf("%s%s", inBodies, fileName.Name()),
			OutFile:    fmt.Sprintf("%s%s", outBodies, fileName.Name()),
		})
	}

	err := htRunMinifyParallel(jobs)
	if err != nil {
		panic(err)
	}
}

func htCopyWebFonts() {
	var outFile string
	var inFile string
	var err error

	outWebFonts := fmt.Sprintf("%swebfonts/", CFG.ContentPath)
	inWebFonts := fmt.Sprintf("%swebfonts/", CFG.SrcPath)

	entries, err1 := os.ReadDir(inWebFonts)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		outFile = fmt.Sprintf("%s%s", outWebFonts, fileName.Name())
		inFile = fmt.Sprintf("%s%s", inWebFonts, fileName.Name())
		err = HTCopyFilesWithoutChanges(outFile, inFile)
		if err != nil {
			panic(err)
		}
	}
}

func htCopyCSV() {
	var outFile string
	var inFile string
	var err error

	outCSV := fmt.Sprintf("%scsv/", CFG.ContentPath)
	inCSV := fmt.Sprintf("%scsv/", CFG.SrcPath)

	entries, err1 := os.ReadDir(inCSV)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		outFile = fmt.Sprintf("%s%s", outCSV, fileName.Name())
		inFile = fmt.Sprintf("%s%s", inCSV, fileName.Name())
		err = HTCopyFilesWithoutChanges(outFile, inFile)
		if err != nil {
			panic(err)
		}
	}
}

func htCopyGEDCOM() {
	var outFile string
	var inFile string
	var err error

	outGEDCOM := fmt.Sprintf("%sgedcom/", CFG.ContentPath)
	inGEDCOM := fmt.Sprintf("%sgedcom/", CFG.SrcPath)

	entries, err1 := os.ReadDir(inGEDCOM)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		outFile = fmt.Sprintf("%s%s", outGEDCOM, fileName.Name())
		inFile = fmt.Sprintf("%s%s", inGEDCOM, fileName.Name())
		err = HTCopyFilesWithoutChanges(outFile, inFile)
		if err != nil {
			panic(err)
		}
	}
}

func htCopyImagesSpecificDir(outImages string, inImages string) {
	var outFile string
	var inFile string
	var err error

	entries, err1 := os.ReadDir(inImages)
	if err1 != nil {
		panic(err1)
	}

	for _, fileName := range entries {
		if fileName.IsDir() {
			// Build the child path from the current directory so nested
			// directories (images/A/B/) keep their full path.
			subInImages := fmt.Sprintf("%s%s/", inImages, fileName.Name())
			subOutImages := fmt.Sprintf("%s%s/", outImages, fileName.Name())

			htCreateDirectory(subOutImages)

			htCopyImagesSpecificDir(subOutImages, subInImages)
		} else {
			outFile = fmt.Sprintf("%s%s", outImages, fileName.Name())
			inFile = fmt.Sprintf("%s%s", inImages, fileName.Name())
			err = HTCopyFilesWithoutChanges(outFile, inFile)
			if err != nil {
				panic(err)
			}
		}
	}
}

func htCopyImages() {
	outImages := fmt.Sprintf("%simages/", CFG.ContentPath)
	inImages := fmt.Sprintf("%simages/", CFG.SrcPath)

	htCopyImagesSpecificDir(outImages, inImages)
}

// Agent-facing files published at the site root. They are kept as plain
// source files so they can also be served when the source tree itself is
// the document root.
var htAgentFiles = []string{
	"robots.txt",
	"llms.txt",
	"index.md",
	"privacy.html",
	".htaccess",
	".well-known/mcp/server-card.json",
}

// Pages that exist only to support the application and must not be listed
// in the sitemap.
var htSitemapInternalPages = map[string]bool{
	"calendars":          true,
	"common_keywords":    true,
	"gallery_copy":       true,
	"language":           true,
	"math_keywords":      true,
	"theme":              true,
	"under_construction": true,
}

// Non-UUID pages whose public URL is not simply "page=<name>".
var htSitemapNonUUIDPages = map[string]string{
	"acknowledgement":          "?page=class_content&arg=acknowledgement",
	"contact":                  "?page=contact",
	"genealogical_faq":         "?page=class_content&arg=genealogical_faq",
	"genealogical_first_steps": "?page=class_content&arg=genealogical_first_steps",
	"main":                     "/", // the homepage shows this content
	"partnership":              "?page=class_content&arg=partnership",
	"release":                  "?page=release",
	"sources":                  "?page=class_content&arg=sources",
}

func htSitemapPathForFile(id string, docType string) (string, bool) {
	if id == "index" {
		return "/", true
	}
	if page, ok := htSitemapNonUUIDPages[id]; ok {
		return page, true
	}
	if id == "families" || id == "history" {
		return "?page=" + id, true
	}

	switch docType {
	case "index":
		if htSitemapInternalPages[id] {
			return "", false
		}
		return "?page=" + id, true
	case "class":
		if _, err := uuid.Parse(id); err == nil {
			return "?page=class_content&arg=" + id, true
		}
	case "family_tree", "genealogy":
		if _, err := uuid.Parse(id); err == nil {
			return "?page=tree&arg=" + id, true
		}
	}
	return "", false
}

func htSitemapAbsolute(path string) string {
	if path == "/" {
		return "https://www.historytracers.org/"
	}
	return "https://www.historytracers.org/" + path
}

// htSitemapPathForName resolves the public sitemap path of a non-UUID page or
// index. UUID content files are matched through their arg query instead, so
// they are not resolved here.
func htSitemapPathForName(name string) (string, bool) {
	if page, ok := htSitemapNonUUIDPages[name]; ok {
		return page, true
	}
	// "families" is not an index file but does have a sitemap entry; resolve it
	// through the explicit route in htSitemapPathForFile.
	if name == "families" || name == "history" {
		return htSitemapPathForFile(name, "index")
	}
	if htIsIndexName(name) {
		return htSitemapPathForFile(name, "index")
	}
	return "", false
}

func htIsIndexName(name string) bool {
	for _, index := range indexFiles {
		if index == name {
			return true
		}
	}
	return false
}

// htIndexFileWasModified reports whether any language copy of an index was
// modified in the working tree for this run.
func htIndexFileWasModified(name string) bool {
	if htGitModifiedMap == nil {
		return false
	}
	for _, lang := range htLangPaths {
		path := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)
		if htGitModifiedMap[path] {
			return true
		}
	}
	return false
}

// htSitemapTimestamp converts a last_update value (Unix seconds as text) into
// the RFC3339 UTC format used by the sitemap.
func htSitemapTimestamp(timestamp string) (string, bool) {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return "", false
	}
	return time.Unix(seconds, 0).UTC().Format(time.RFC3339), true
}

var sitemapURLLastmod = regexp.MustCompile(`<url><loc>([^<]+)</loc><lastmod>([^<]+)</lastmod></url>`)

// htUpdateSitemapLastmod keeps the sitemap in sync with a file's last_update
// field. Whenever the last_update of a UUID file (lang/??-??/<uuid>.json) or a
// non-UUID index (lang/??-??/<index>.json) is refreshed, the <lastmod> of the
// matching sitemap <url> is replaced with the same instant, formatted as
// RFC3339 UTC. UUID files match through arg=<uuid>; indexes and non-UUID pages
// match their own <loc> exactly. Files that have no sitemap entry, or sitemaps
// that have not been generated yet, are left untouched. A failed write is
// returned to the caller so the run is not reported as successful while the
// source and published sitemap copies are out of sync.
func htUpdateSitemapLastmod(name string, timestamp string) error {
	lastmod, ok := htSitemapTimestamp(timestamp)
	if !ok {
		return nil
	}

	var pattern *regexp.Regexp
	if _, err := uuid.Parse(name); err == nil {
		pattern = regexp.MustCompile(`(<url><loc>[^<]*arg=` + regexp.QuoteMeta(name) + `[^<]*</loc><lastmod>)([^<]*)(</lastmod></url>)`)
	} else {
		page, ok := htSitemapPathForName(name)
		if !ok {
			return nil
		}
		loc := strings.ReplaceAll(htSitemapAbsolute(page), "&", "&amp;")
		pattern = regexp.MustCompile(`(<url><loc>` + regexp.QuoteMeta(loc) + `</loc><lastmod>)([^<]*)(</lastmod></url>)`)
	}

	replacement := []byte("${1}" + lastmod + "${3}")

	var writeErr error
	for _, path := range []string{CFG.SrcPath + "sitemap.xml", CFG.ContentPath + "sitemap.xml"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		updated := pattern.ReplaceAll(data, replacement)
		if bytes.Equal(data, updated) {
			continue
		}

		if err := os.WriteFile(path, updated, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR updating sitemap lastmod in %s: %v\n", path, err)
			if writeErr == nil {
				writeErr = err
			}
		}
	}
	return writeErr
}

// htGenerateSitemap lists every page that should be available to search
// engines and agents. It is regenerated during every minify run so new
// content is picked up automatically; <lastmod> is only refreshed when a new
// entry is added or an index file was modified in this run, existing entries
// keep their last known date unless the -timestamp flag is also set.
func htGenerateSitemap() {
	urlSet := map[string]bool{
		"/":             true,
		"?page=license": true,
	}

	modifiedIndexes := map[string]bool{}

	langPath := fmt.Sprintf("%slang/en-US/", CFG.SrcPath)
	entries, err := os.ReadDir(langPath)
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		id := strings.TrimSuffix(entry.Name(), ".json")
		data, err := os.ReadFile(langPath + entry.Name())
		if err != nil {
			panic(err)
		}

		var doc struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			continue
		}

		if page, ok := htSitemapPathForFile(id, strings.TrimSpace(doc.Type)); ok {
			urlSet[page] = true

			// Only touch an index <lastmod> when one of its language files
			// was modified in this run. Otherwise the published date stays.
			if htIsIndexName(id) && htIndexFileWasModified(id) {
				modifiedIndexes[htSitemapAbsolute(page)] = true
			}
		}
	}

	urls := make([]string, 0, len(urlSet))
	for page := range urlSet {
		urls = append(urls, htSitemapAbsolute(page))
	}
	sort.Strings(urls)

	now := time.Now().UTC()
	existing := map[string]string{}
	// Read the published copy first so that the source copy, read last, wins
	// for URLs present in both; generated-only URLs still fall back to www.
	// With -timestamp, ignore the previous dates and stamp every URL with now.
	if !updateDateFlag {
		for _, path := range []string{CFG.ContentPath + "sitemap.xml", CFG.SrcPath + "sitemap.xml"} {
			if data, err := os.ReadFile(path); err == nil {
				for _, m := range sitemapURLLastmod.FindAllStringSubmatch(string(data), -1) {
					existing[m[1]] = m[2]
				}
			}
		}
	}

	var sitemap strings.Builder
	sitemap.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	sitemap.WriteString("<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, page := range urls {
		loc := strings.ReplaceAll(page, "&", "&amp;")
		lastmod := now.Format(time.RFC3339)
		if existingLastmod, ok := existing[loc]; ok {
			lastmod = existingLastmod
		}
		if modifiedIndexes[page] {
			lastmod = now.Format(time.RFC3339)
		}
		sitemap.WriteString("  <url><loc>" + loc + "</loc><lastmod>" + lastmod + "</lastmod></url>\n")
	}
	sitemap.WriteString("</urlset>\n")

	for _, path := range []string{CFG.SrcPath + "sitemap.xml", CFG.ContentPath + "sitemap.xml"} {
		if err := os.WriteFile(path, []byte(sitemap.String()), 0644); err != nil {
			panic(err)
		}
	}
}

func htCopyAgentFiles() {
	for _, name := range htAgentFiles {
		inFile := CFG.SrcPath + name
		if _, err := os.Stat(inFile); err != nil {
			continue
		}

		outFile := CFG.ContentPath + name
		if err := os.MkdirAll(filepath.Dir(outFile), 0755); err != nil {
			panic(err)
		}
		if err := HTCopyFilesWithoutChanges(outFile, inFile); err != nil {
			panic(err)
		}
	}
}

// MAIN FUNCTION

func HTMinifyAllFiles() error {
	// Remove Previous Content
	htMinifyRemoveOldContent()

	// Create directories
	htMinifyCreateDirectories()

	// Publish the agent-facing sitemap and static discovery files.
	htGenerateSitemap()

	// Rewrite Sources from DB
	htRewriteSourcesFromDB()

	htMinifyJS()

	htUpdateHTJS()

	htMinifyJSON()

	htMinifySourcesFromDB()

	for _, lang := range htLangPaths {
		htRewriteAndMinifySMGame(lang)
	}

	htCopyJSONWithoutChanges()

	htMinifyCSS()

	if err := htUpdateHTCSS(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR updating CSS:", err)
		return err
	}

	if rewriteHTML {
		htUpdateIndex()
	}

	htMinifyHTML()

	if err := htGenerateStaticPages(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR creating the static pages:", err)
		return err
	}

	htCopyWebFonts()
	htCopyCSV()
	htCopyGEDCOM()
	htCopyImages()
	htCopyAgentFiles()

	if err := htWriteFolderPages(); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR creating the folder pages:", err)
		return err
	}
	if verboseFlag {
		fmt.Println("Completed successfully!")
	}
	return nil
}

// htCopyIfExists copies srcFile to dstFile when srcFile exists. It reports
// whether the file was copied.
func htCopyIfExists(dstFile string, srcFile string) (bool, error) {
	if _, err := os.Stat(srcFile); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if verboseFlag {
		fmt.Println("Copying", srcFile, "to", dstFile)
	}
	return true, HTCopyFilesWithoutChanges(dstFile, srcFile)
}

// htFileExists reports whether path exists and is a regular file.
func htFileExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && !stat.IsDir()
}

// htSitemapHasUUID reports whether both the source and the published sitemaps
// already list the page of the given UUID.
func htSitemapHasUUID(id string) bool {
	for _, path := range []string{CFG.SrcPath + "sitemap.xml", CFG.ContentPath + "sitemap.xml"} {
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "arg="+id+"</loc>") {
			return false
		}
	}
	return true
}

// HTMinifyUUIDGroup publishes only the group of files identified by one UUID,
// instead of rebuilding the whole content directory as HTMinifyAllFiles does.
// The existing published content is kept, so a complete -minify run must have
// been done before. The group is made of:
//
//   - lang/<lang>/<uuid>.json for every language;
//   - lang/<lang>/smGame/<uuid>.json and common/src/smartphone/<lang>/<uuid>.json;
//   - js/<uuid>.js;
//   - lang/sources/<uuid>.json, generated from lang/sources/history_tracers.db;
//   - csv/<uuid>_<lang>.csv and gedcom/<uuid>_<lang>.ged;
//   - pages/<page>/<uuid>.html, the static copy of the page (see pages.go).
//
// The sitemap is regenerated only when it does not list the UUID yet (new
// content). Shared files (index.html, ht_*.js, CSS, images, indexes) are not
// touched: run a complete -minify after changing them.
func HTMinifyUUIDGroup(id string) error {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid UUID %q: %w", id, err)
	}
	id = parsed.String()

	if !htFileExists(CFG.ContentPath + "index.html") {
		return fmt.Errorf("published content not found in %s: run a complete -minify before publishing a single UUID", CFG.ContentPath)
	}

	dbPath := fmt.Sprintf("%slang/sources/history_tracers.db", CFG.SrcPath)
	if !htFileExists(dbPath) {
		return fmt.Errorf("database file not found: %s", dbPath)
	}

	// Never removes the previous content: only missing directories are created.
	htMinifyCreateDirectories()

	var jobs []htMinifyJob
	var tmpFiles []string
	defer func() {
		for _, tmpFile := range tmpFiles {
			if err := os.Remove(tmpFile); err != nil && !os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "ERROR removing tmp %s: %v\n", tmpFile, err)
			}
		}
	}()

	found := 0
	addJSON := func(inFile string, outFile string) {
		jobs = append(jobs, htMinifyJob{MinifyType: "application/json", InFile: inFile, OutFile: outFile})
		found++
	}

	// Sources of the group, used by the smGame/smartphone transformations.
	htLoadSourceFromDB([]string{id})

	for _, lang := range htLangPaths {
		inFile := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, id)
		if htFileExists(inFile) {
			addJSON(inFile, fmt.Sprintf("%slang/%s/%s.json", CFG.ContentPath, lang, id))
		}

		smGameFile := fmt.Sprintf("%slang/%s/smGame/%s.json", CFG.SrcPath, lang, id)
		if htFileExists(smGameFile) {
			if err := htRewriteSMGame(lang, smGameFile); err != nil {
				return fmt.Errorf("rewriting SMGame %s: %w", smGameFile, err)
			}
			addJSON(smGameFile, fmt.Sprintf("%slang/%s/smGame/%s.json", CFG.ContentPath, lang, id))
		}

		// Smartphone content lives in another repository (common), so it is
		// transformed into a temporary file and never rewritten.
		smartphoneFile := fmt.Sprintf("%scommon/src/smartphone/%s/%s.json", CFG.SrcPath, lang, id)
		if htFileExists(smartphoneFile) {
			tmpFile, err := htTransformSMGame(lang, smartphoneFile)
			if err != nil {
				return fmt.Errorf("transforming smartphone file %s: %w", smartphoneFile, err)
			}
			tmpFiles = append(tmpFiles, tmpFile)
			addJSON(tmpFile, fmt.Sprintf("%slang/%s/smartphone/%s.json", CFG.ContentPath, lang, id))
		}
	}

	jsFile := fmt.Sprintf("%sjs/%s.js", CFG.SrcPath, id)
	if htFileExists(jsFile) {
		jobs = append(jobs, htMinifyJob{
			MinifyType: "application/javascript",
			InFile:     jsFile,
			OutFile:    fmt.Sprintf("%sjs/%s.js", CFG.ContentPath, id),
		})
		found++
	}

	if err := htRunMinifyParallel(jobs); err != nil {
		return err
	}

	// Source file generated from the database.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	var inFiles int
	if err := db.QueryRow("SELECT COUNT(*) FROM files WHERE fil_id = ?", id).Scan(&inFiles); err != nil {
		return fmt.Errorf("failed to query files: %w", err)
	}
	if inFiles > 0 {
		job, ok, err := htSourceFileMinifyJob(db, id, fmt.Sprintf("%slang/sources/", CFG.ContentPath))
		if err != nil {
			return err
		}
		if ok {
			if err := htRunSourceFileJobs([]htMinifyJob{job}); err != nil {
				return err
			}
			found++
		}
	} else {
		fmt.Fprintf(os.Stderr, "WARNING: %s is not registered in the files table of %s\n", id, dbPath)
	}

	// Genealogical exports, generated by -gedcom.
	for _, lang := range htLangPaths {
		for _, pair := range [][2]string{{"csv", "csv"}, {"gedcom", "ged"}} {
			name := fmt.Sprintf("%s/%s_%s.%s", pair[0], id, lang, pair[1])
			copied, err := htCopyIfExists(CFG.ContentPath+name, CFG.SrcPath+name)
			if err != nil {
				return err
			}
			if copied {
				found++
			}
		}
	}

	if found == 0 {
		return fmt.Errorf("no files found for UUID %s", id)
	}

	// Static copy of the page, served to the first request of its URL.
	if htFileExists(fmt.Sprintf("%slang/en-US/%s.json", CFG.SrcPath, id)) {
		index, err := os.ReadFile(CFG.SrcPath + "index.html")
		if err != nil {
			return err
		}
		if err := htGenerateStaticPage(htStaticMinifier(), string(index), id); err != nil {
			return err
		}
	}

	if !htSitemapHasUUID(id) {
		htGenerateSitemap()
	}

	if verboseFlag {
		fmt.Printf("Published %d files for UUID %s.\n", found, id)
	}
	return nil
}
