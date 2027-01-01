// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	. "github.com/historytracers/common"
	"golang.org/x/net/html"
)

var htLangPaths []string = []string{"en-US", "es-ES", "pt-BR"}

var indexFiles []string = []string{"gallery", "first_steps_menu", "first_steps", "first_steps_volume2", "sun_tzu_chess", "shapes", "literature", "texts", "text_game", "historical_game", "words", "indigenous_who", "myths_believes", "math_games", "online_games", "board_game", "historical_events", "physics", "chemistry", "biology", "history", "philosophy", "atlas", "documentation"}

var commonKeywords []string
var mathKeywords []string

var htMonthCalendarPT []string = []string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
var htMonthCalendarES []string = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
var htMonthCalendarEN []string = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var htAbbrMonthCalendarEN []string = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

var sourceMap map[string]HTSourceElement
var allSourceMap map[string]HTSourceElement

func htCountLines(filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineCount := 0
	for scanner.Scan() {
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return lineCount, nil
}

func htReportErrLineCounter(localPath string, fileName string, lang string) {
	// Files expected to have different content across languages
	exception := "052e06b9-f10c-4e76-896d-9f0e68f07506"
	if fileName == exception {
		return
	}

	lines, errL := htCountLines(localPath)
	if errL == nil {
		if cmp, ok := linesMap[fileName]; !ok {
			linesMap[fileName] = lines
		} else if cmp != lines {
			fmt.Fprintf(os.Stderr, "MISMATCHING LINES: %s (%s): %d: first stored: %d\n", fileName, lang, lines, cmp)
		}
	}
}

func htOpenFileReadClose(fileName string) ([]byte, error) {
	return os.ReadFile(fileName)
}

func HTCopyFilesWithoutChanges(dstFile string, srcFile string) error {
	srcStat, err := os.Stat(srcFile)
	if err != nil {
		return err
	}

	if !srcStat.Mode().IsRegular() {
		return nil
	}

	sfp, err := os.Open(srcFile)
	if err != nil {
		return err
	}
	defer sfp.Close()

	dfp, err := os.Create(dstFile)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dfp, sfp); err != nil {
		dfp.Close()
		return err
	}
	// Report a failed close: a write error may only surface here, and the
	// caller must not believe a truncated copy was written successfully.
	if err := dfp.Close(); err != nil {
		return err
	}

	if verboseFlag {
		fmt.Println("Copying file", srcFile, " to ", dstFile)
	}
	return nil
}

func htCommonJSONError(byteValue []byte, err error) {
	switch t := err.(type) {
	case *json.SyntaxError:
		begin := t.Offset
		if begin > 256 {
			begin -= 256
		} else if begin > 30 {
			begin -= 30
		}
		jsn := string(byteValue[begin:t.Offset])
		jsn += "<--(Invalid Character)"
		fmt.Fprintf(os.Stderr, "Invalid character at offset %v\n %s", t.Offset, jsn)
	case *json.UnmarshalTypeError:
		begin := t.Offset
		if begin > 256 {
			begin -= 256
		} else if begin > 30 {
			begin -= 30
		}
		jsn := string(byteValue[begin:t.Offset])
		jsn += "<--(Invalid Type)"
		fmt.Fprintf(os.Stderr, "Invalid type at offset %v\n %s", t.Offset, jsn)
	default:
		fmt.Printf("Invalid character at offset\n %s", err.Error())
	}
}

func htDateToString(dt *HTDate, lang string, dateAbbreviation bool) string {
	if dt == nil || dt.DateType != "gregory" {
		return ""
	}

	year, _ := strconv.Atoi(dt.Year)
	suffix := ""
	if year < 0 {
		year = -year
		if lang == "en-US" {
			suffix = " B.E.C."
		} else {
			suffix = " A.E.C."
		}
	} else if dt.Year == "now" {
		year, _, _ = time.Now().Date()
	}

	if dt.Month == "-1" || dt.Day == "-1" || dt.Month == "" || dt.Day == "" {
		ret := fmt.Sprintf("%d%s", year, suffix)
		return ret
	}

	var months []string
	if dateAbbreviation == true {
		months = htAbbrMonthCalendarEN
	} else if lang == "pt-BR" {
		months = htMonthCalendarPT
	} else if lang == "es-ES" {
		months = htMonthCalendarES
	} else {
		months = htMonthCalendarEN
	}

	// Months and days are stored both with and without a leading zero
	// ("9" and "09"), so parse them as numbers instead of matching strings.
	monthNumber, err := strconv.Atoi(dt.Month)
	if err != nil || monthNumber < 1 || monthNumber > 12 {
		return fmt.Sprintf("%d%s", year, suffix)
	}
	month := months[monthNumber-1]

	day := dt.Day
	if dayNumber, err := strconv.Atoi(dt.Day); err == nil {
		day = strconv.Itoa(dayNumber)
	}

	var ret string
	if lang == "pt-BR" || lang == "es-ES" {
		ret = fmt.Sprintf("%s de %s de %d%s", day, month, year, suffix)
	} else {
		ret = fmt.Sprintf("%s %s, %d%s", month, day, year, suffix)
	}

	return ret
}

// Sources
func htCompareSources(first *HTSourceElement, second *HTSourceElement) bool {
	if first.ID == second.ID &&
		first.Citation == second.Citation &&
		// Date can be changed to confirm data is still available
		// first.Date == second.Date &&
		first.PublishDate == second.PublishDate &&
		first.URL == second.URL {
		return true
	}

	return false
}

func htFillSourceMap(src []HTSourceElement, fileID string) {
	for _, element := range src {
		if _, ok := sourceMap[element.ID]; !ok {
			sourceMap[element.ID] = element
		}

		if stored, ok := allSourceMap[element.ID]; !ok {
			allSourceMap[element.ID] = element
		} else if ok {
			if !htCompareSources(&stored, &element) {
				fmt.Fprintf(os.Stderr, "Duplicate UUID %s: MISSING fields in one entry (source file: %s).\n", element.ID, fileID)
			}
		}
	}
}

func htFillSourcesMap(src *HTSourceFile, fileID string) {
	if src.PrimarySources != nil {
		htFillSourceMap(src.PrimarySources, fileID)
	}

	if src.ReferencesSources != nil {
		htFillSourceMap(src.ReferencesSources, fileID)
	}

	if src.ReligiousSources != nil {
		htFillSourceMap(src.ReligiousSources, fileID)
	}

	if src.SocialMediaSources != nil {
		htFillSourceMap(src.SocialMediaSources, fileID)
	}
}

func htLoadSourceFromFile(srcs []string) {
	htLoadSourceFromDB(srcs)
}

func htUpdateSourceFile(src *HTSourceFile, filename string) {
	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%slang/sources/%s.tmp", CFG.SrcPath, strID)

	fp, err := os.Create(tmpFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return
	}

	if err := htEncodeJSONAndClose(fp, src); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		os.Remove(tmpFile)
		return
	}

	if err := HTCopyFilesWithoutChanges(filename, tmpFile); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
	}
	err = os.Remove(tmpFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
	}

}

func htRewriteSource(fileName string) {
	srcPath := fmt.Sprintf("%slang/sources/%s", CFG.SrcPath, fileName)

	jsonFile, err := os.Open(srcPath)
	if err != nil {
		return
	}

	byteValue, err := io.ReadAll(jsonFile)
	if err != nil {
		jsonFile.Close()
		return
	}

	var src HTSourceFile
	err = json.Unmarshal(byteValue, &src)
	if err != nil {
		jsonFile.Close()
		return
	}

	htFillSourcesMap(&src, fileName)
	jsonFile.Close()

	htUpdateSourceFile(&src, srcPath)
}

func htRewriteSources() {
	htRewriteSourcesFromDB()
}

func htRewriteSourceFileTemplate() {
	fileName := fmt.Sprintf("%ssrc/json/sources_template.json", CFG.SrcPath)
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		panic(err)
	}

	var src HTSourceFile
	err = json.Unmarshal(byteValue, &src)
	if err != nil {
		htCommonJSONError(byteValue, err)
		panic(err)
	}

	newFile, err := htWriteTmpFile(htLangPaths[0], &src)
	if err != nil {
		panic(err)
	}
	HTCopyFilesWithoutChanges(fileName, newFile)
	err = os.Remove(newFile)
	if err != nil {
		panic(err)
	}
}

func htConvertDateStringToHTDate(dtStr string) HTDate {
	var year string = ""
	var month string = ""
	var day string = ""

	length := len(dtStr)
	if length == 4 {
		year = dtStr
	} else {
		values := strings.Split(dtStr, "-")
		year = values[0]
		if len(values) > 1 {
			month = values[1]
		}
		if len(values) > 2 {
			day = values[2]
		}
	}

	if len(year) == 0 {
		return HTDate{DateType: "", Year: year, Month: month, Day: day}
	}

	return HTDate{DateType: "gregory", Year: year, Month: month, Day: day}
}

func htUpdateSourceData(src *HTSource) {
	if element, ok := sourceMap[src.UUID]; ok {
		src.Date = htConvertDateStringToHTDate(element.PublishDate)
	}
}

func htUpdateSourcesData(src []HTSource) {
	if len(src) == 0 {
		return
	}

	for i := 0; i < len(src); i++ {
		s := &src[i]
		if s == nil {
			continue
		}
		htUpdateSourceData(s)
	}
}

// Family
func htWriteFamilyIndexFile(lang string, index *IdxFamily) (string, error) {
	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%slang/%s/%s.tmp", CFG.SrcPath, lang, strID)

	fp, err := os.Create(tmpFile)
	if err != nil {
		return "", err
	}

	if err := htEncodeJSONAndClose(fp, index); err != nil {
		os.Remove(tmpFile)
		return "", err
	}

	return tmpFile, nil
}

// Audio
func htGetLastChar(line string) (rune, bool) {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) == 0 {
		return 0, false
	}
	return []rune(trimmed)[len([]rune(trimmed))-1], true
}

var romanCache map[string]int = make(map[string]int)

var romanValues map[rune]int = map[rune]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

func htRomanToInt(roman string) int {
	if val, ok := romanCache[roman]; ok {
		return val
	}

	result := 0
	lastValue := 0
	for _, r := range roman {
		value := romanValues[r]
		if value > lastValue {
			result += value - 2*lastValue
		} else {
			result += value
		}
		lastValue = value
	}

	romanCache[roman] = result
	return result
}

func htReplaceRoman(text string) string {
	re := regexp.MustCompile(`\((Part|Parte) (I|II|III|IV|V|VI|VII|VIII|IX|X|XI|XII|XIII|XIV|XV|XVI|XVII|XVIII|XIX|XX)\)`)

	return re.ReplaceAllStringFunc(text, func(s string) string {
		submatches := re.FindStringSubmatch(s)
		if len(submatches) == 3 {
			part := submatches[1]
			roman := submatches[2]
			decimal := htRomanToInt(roman)
			return fmt.Sprintf("(%s %d)", part, decimal)
		}
		return s
	})
}

func htAdjustAudioStringBeforeWrite(str string, lang string) string {
	tableLineRegex := regexp.MustCompile(`(?m)^\+\-+(?:\+\-+)+\+$`)
	dashLineRegex := regexp.MustCompile(`^\s*-+\s*$`)
	patternLinksRegex := regexp.MustCompile(`\(\s*(?:;+\s*)+\)`)

	lines := strings.Split(str, "\n")
	final := ""
	for _, line := range lines {
		if tableLineRegex.MatchString(line) {
			continue
		}

		if dashLineRegex.MatchString(line) {
			continue
		}

		if patternLinksRegex.MatchString(line) {
			line = patternLinksRegex.ReplaceAllString(line, "")
		}

		if len(line) > 1 {
			if lastChar, ok := htGetLastChar(line); ok {
				if lastChar != '.' && lastChar != '?' && lastChar != ':' {
					line += "."
				} else if lastChar == ':' {
					line = line[0:len(line)-1] + "."
				}
			}
		}

		final += line + "\n"
	}

	ret := final

	ret = htReplaceRoman(ret)
	ret = strings.ReplaceAll(ret, "|", ".")
	ret = strings.ReplaceAll(ret, "*", "")
	ret = strings.ReplaceAll(ret, "( )", "")
	ret = htReplaceAllExceptions(ret, lang)
	// A symbol-only gloss after its spoken name ("plus (+)", "greater (>)")
	// is a visual aid. Remove it so the audio does not say the idea twice.
	// Run this before htReplaceMath turns the symbols into words, otherwise the
	// gloss no longer looks symbol-only and is spoken twice.
	ret = htRemoveParentheticalSymbolGlosses(ret)
	ret = htReplaceMath(ret, lang)
	ret = htConvertSuperscript(ret, lang)
	ret = htConvertFunctionAbbreviation(ret, lang)
	ret = htConvertTemperatures(ret, lang)
	ret = htRemoveHTMLTags(ret)
	ret = htReplaceSocialMediaUrls(ret)
	ret = htRemoveParentheticalGreekSymbols(ret, lang)
	ret = htConvertDegrees(ret, lang)
	// A spelled-out number followed by its numeric gloss ("one (1)") is a
	// visual aid, not something to read twice. Strip the gloss before the
	// remaining numerals are converted to words.
	ret = htRemoveRedundantNumberParentheses(ret, lang)
	// Convert numerals to words before dropping lines without letters so an
	// ASCII-only numeric line is spoken instead of being discarded. This
	// function also handles Arabic-Indic digits.
	ret = htConvertArabicNumbersToWords(ret, lang)
	ret = htRemoveLinesWithoutAlphabet(ret)

	return ret
}

func htReplaceSocialMediaUrls(text string) string {
	socialPatterns := []struct {
		re   *regexp.Regexp
		name string
	}{
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?(?:bsky\.app|bluesky\.social)/\S*`), "Blue Sky"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?patreon\.com/\S*`), "Patreon"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?paypal\.com/\S*`), "PayPal"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?(?:creators\.)?spotify\.com/\S*`), "Spotify"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?facebook\.com/\S*`), "Facebook"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?twitter\.com/\S*`), "Twitter"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?x\.com/\S*`), "X"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?instagram\.com/\S*`), "Instagram"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?youtube\.com/\S*`), "You Tube"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?threads\.net/\S*`), "Threads"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?github\.com/\S*`), "GitHub"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?linkedin\.com/\S*`), "LinkedIn"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?tiktok\.com/\S*`), "TikTok"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?pinterest\.com/\S*`), "Pinterest"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?t\.me/\S*`), "Telegram"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?whatsapp\.com/\S*`), "WhatsApp"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?reddit\.com/\S*`), "Reddit"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?discord\.(?:com|gg)/\S*`), "Discord"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?telegram\.(?:me|org)/\S*`), "Telegram"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?signal\.org/\S*`), "Signal"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?mastodon\.\w+/\S*`), "Mastodon"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?snapchat\.com/\S*`), "Snapchat"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?tumblr\.com/\S*`), "Tumblr"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?medium\.com/\S*`), "Medium"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?bitbucket\.org/\S*`), "Bitbucket"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?gitlab\.com/\S*`), "GitLab"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?wikipedia\.org/\S*`), "Wikipedia"},
		{regexp.MustCompile(`\(?https?://(?:[a-z]+\.)?archive\.org/\S*`), "Archive"},
	}
	for _, sp := range socialPatterns {
		text = sp.re.ReplaceAllString(text, sp.name)
	}
	return text
}

func htWriteAudioFile(fileName string, lang string, content string) error {
	dirPath := fmt.Sprintf("%saudios", CFG.SrcPath)
	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		return err
	}

	localPath := fmt.Sprintf("%saudios/%s_%s.txt", CFG.SrcPath, fileName, lang)

	fp, err := os.Create(localPath)
	if err != nil {
		return err
	}

	content = htRemoveLinesWithoutAlphabet(content)
	content = htAdjustTrailingDots(content)

	if _, err := fp.WriteString(content); err != nil {
		fp.Close()
		return err
	}

	return fp.Close()
}

type indexContentItem struct {
	ID        string `json:"id"`
	Value     string `json:"value,omitempty"`
	HTMLValue string `json:"html_value,omitempty"`
}

type indexFile struct {
	Title   string             `json:"title"`
	Header  string             `json:"header"`
	Content []indexContentItem `json:"content"`
}

func htUpdateFeedInAllLangs(pageType string, arg string, displayName string) {
	link := fmt.Sprintf(`<a href="?page=%s&arg=%s" onclick="htLoadPage('%s','html', '%s', false); return false;">%s</a>`, pageType, arg, pageType, arg, displayName)
	for _, dir := range htLangPaths {
		idxPath := fmt.Sprintf("%slang/%s/index.json", CFG.SrcPath, dir)
		byteValue, err := htOpenFileReadClose(idxPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR reading %s: %v\n", idxPath, err)
			continue
		}
		var idx indexFile
		err = json.Unmarshal(byteValue, &idx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR parsing %s: %v\n", idxPath, err)
			continue
		}
		found := false
		for i := range idx.Content {
			if idx.Content[i].ID == "sbFeed" {
				idx.Content[i].HTMLValue = link
				found = true
				break
			}
		}
		if !found {
			fmt.Fprintf(os.Stderr, "WARNING: sbFeed not found in %s\n", idxPath)
			continue
		}
		tmpFile, err := htWriteTmpFile(dir, &idx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR writing tmp %s: %v\n", idxPath, err)
			continue
		}
		err = HTCopyFilesWithoutChanges(idxPath, tmpFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR copying %s: %v\n", idxPath, err)
		}
		err = os.Remove(tmpFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR removing tmp %s: %v\n", tmpFile, err)
		}
	}
}

// htEncodeJSONAndClose writes data with the formatting used by every source
// JSON file (no HTML escaping, three-space indentation) and closes fp. Encode
// and close errors are returned so a partially written temporary file is never
// copied over a source file.
func htEncodeJSONAndClose(fp *os.File, data interface{}) error {
	e := json.NewEncoder(fp)
	e.SetEscapeHTML(false)
	e.SetIndent("", "   ")
	if err := e.Encode(data); err != nil {
		fp.Close()
		return err
	}
	return fp.Close()
}

// htStampLastUpdate refreshes the first last_update entry, creating it when
// the file has none, and returns the new timestamp.
func htStampLastUpdate(lastUpdate *[]string) string {
	ts := HTUpdateTimestamp()
	if len(*lastUpdate) == 0 {
		*lastUpdate = []string{ts}
	} else {
		(*lastUpdate)[0] = ts
	}
	return ts
}

func htWriteTmpFile(lang string, data interface{}) (string, error) {
	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%slang/%s/%s.tmp", CFG.SrcPath, lang, strID)

	fp, err := os.Create(tmpFile)
	if err != nil {
		return "", err
	}

	if err := htEncodeJSONAndClose(fp, data); err != nil {
		os.Remove(tmpFile)
		return "", err
	}

	return tmpFile, nil
}

func htLoadOldFileFormat(cf *HTOldFileFormat, name string, lang string) (string, error) {
	fileName := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		return "", err
	}

	err = json.Unmarshal(byteValue, cf)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return "", err
	}

	return fileName, nil
}

func htUpdateClassSources(localTemplateFile *ClassTemplateFile) {
	for _, classData := range localTemplateFile.Content {
		for _, textData := range classData.Text {
			if textData.Format != "markdown" && textData.Format != "html" {
				log.Fatalf("Invalid format '%s' for text: %s", textData.Format, textData.Text)
			}

			if textData.Source == nil {
				continue
			}

			for i := 0; i < len(textData.Source); i++ {
				src := &textData.Source[i]
				element, ok := sourceMap[src.UUID]
				if ok {
					dt := &src.Date
					if len(dt.DateType) > 0 {
						continue
					}

					length := len(element.PublishDate)
					if length == 0 {
						continue
					}

					dt.DateType = "gregory"
					if length == 4 {
						dt.Year = element.PublishDate
					} else {
						fields := strings.Split(element.PublishDate, "-")
						length = len(fields)

						dt.Year = fields[0]
						if length > 1 {
							dt.Month = fields[1]
						}

						if length == 3 {
							dt.Day = fields[2]
						}
					}
				}
			}
		}
	}
}

func htLoadClassFileFormat(cf *ClassTemplateFile, name string, lang string) (string, error) {
	fileName := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		return "", err
	}

	err = json.Unmarshal(byteValue, cf)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return "", err
	}

	htLoadSourceFromFile(cf.Sources)
	htUpdateClassSources(cf)

	_, fileWasModified := htGitModifiedMap[fileName]
	if fileWasModified {
		if err := htUpdateSitemapLastmod(name, htStampLastUpdate(&cf.LastUpdate)); err != nil {
			return "", err
		}
	}

	return fileName, nil
}

func htLoadKeywordFile(name string, lang string) error {
	var localKeywords []string
	fileName := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)
	if verboseFlag {
		fmt.Println("Loading Keyword", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Keyword file", fileName)
		return err
	}

	if name == "common_keywords" {
		var kf HTKeywordsFormat
		err = json.Unmarshal(byteValue, &kf)
		if err != nil {
			htCommonJSONError(byteValue, err)
			return err
		}

		for _, element := range kf.Keywords {
			localKeywords = append(localKeywords, element)
		}
	} else {
		var kf HTMathKeywordsFormat
		err = json.Unmarshal(byteValue, &kf)
		if err != nil {
			htCommonJSONError(byteValue, err)
			return err
		}

		for _, element := range kf.Keywords {
			localKeywords = append(localKeywords, element)
		}
	}

	if name == "common_keywords" {
		commonKeywords = localKeywords
	} else if name == "math_keywords" {
		mathKeywords = localKeywords
	}
	return nil
}

func htExerciseTextToAudio(htmlText string, lang string) string {
	text, err := htHTML2Text("<p>"+htmlText+"</p>", lang)
	if err != nil {
		return htmlText
	}
	return strings.TrimSpace(text)
}

func htPrepareQuestions(questions []HTExercise, lang string) string {
	strQuestions := commonKeywords[50] + ".\n\n"
	// Write Questions
	i := 1
	for _, quest := range questions {
		strQuestions += strconv.Itoa(i) + ". "
		strQuestions += htExerciseTextToAudio(quest.Question, lang) + "\n\n"
		i++
	}

	i = 1
	strQuestions += commonKeywords[134] + "s.\n\n"
	for _, ans := range questions {
		strQuestions += commonKeywords[134] + " " + strconv.Itoa(i) + ". "
		strQuestions += htExerciseTextToAudio(ans.AdditionalInfo, lang) + "\n\n"
		i++
	}

	return strQuestions
}

func htChangeTag2Keywords(text string) string {
	ret := strings.ReplaceAll(text, "<span id=\"htZoomImageMsg\"></span>", commonKeywords[84])
	ret = strings.ReplaceAll(ret, "<span id=\"htAmericaAbyaYalaMsg\"></span>", commonKeywords[85])
	// keywords[52] ends with "or PIX using the QR code:" — place the same
	// content-area QR (htPixQRCode) right after that note, outside the
	// enclosing <p><b>…</b></p> so the markup stays valid.
	const pixQR = `<p><center><div id="htPixQRCode"></div></center></p>`
	if strings.Contains(ret, `<span id="family_common_sn"></span></b></p>`) {
		ret = strings.ReplaceAll(ret, "<span id=\"family_common_sn\"></span></b></p>",
			commonKeywords[52]+"</b></p>"+pixQR)
	}
	ret = strings.ReplaceAll(ret, "<span id=\"family_common_sn\"></span>",
		commonKeywords[52]+pixQR)
	ret = strings.ReplaceAll(ret, "<span id=\"htChartMsg\"></span>", commonKeywords[112])
	ret = strings.ReplaceAll(ret, "<span id=\"htAgeMsg\"></span>", commonKeywords[131])
	ret = strings.ReplaceAll(ret, "<p id=\"htChinaZhongguo\"></p>", commonKeywords[137])
	ret = strings.ReplaceAll(ret, "<p style=\"font-style: italic;\" id=\"htChinaZhongguo\"></p>", commonKeywords[137])
	ret = strings.ReplaceAll(ret, "<p id=\"htJapanNipponNihonKoku\"></p>", commonKeywords[139])
	ret = strings.ReplaceAll(ret, "<p style=\"font-style: italic;\" id=\"htJapanNipponNihonKoku\"></p>", commonKeywords[139])
	ret = strings.ReplaceAll(ret, "<div class=\"first_steps_reflection\" id=\"htReligiousReflection\"></div>", "<div class=\"first_steps_reflection\" id=\"htReligiousReflection\">"+commonKeywords[69]+"</div>")

	ret = strings.ReplaceAll(ret, "<a href=\"https://whc.unesco.org/en/licenses/6\" target=\"_blank\">Creative Commons Attribution-ShareAlike 3.0 IGO</a>", "Creative Commons Attribution-ShareAlike 3.0 IGO")
	ret = strings.ReplaceAll(ret, "<a href=\"https://creativecommons.org/licenses/by-nc/4.0/\" target=\"_blank\">Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0)</a>", "Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0)")

	return ret
}

func htReplaceMultiplication(text string, timesStr string) string {
	operand := `(?:` +
		`\b\d+(?:[.,/]\d+)*(?:[¹²³⁴⁵⁶⁷⁸⁹⁰]+)?%?` +
		`|\b[A-Za-z]\b` +
		`|\b[A-Za-z]+[ \t]*\([^()\n]*\)` +
		`|\([^()\n]*\)` +
		`)`

	// The letter x is only a multiplication signal when it is surrounded by
	// mathematical operands. This prevents ordinary words such as "xadrez"
	// or "aux" from being changed.
	xPattern := regexp.MustCompile(`(` + operand + `)[ \t]*\bx\b[ \t]*(` + operand + `)`)
	for {
		replaced := xPattern.ReplaceAllStringFunc(text, func(match string) string {
			parts := xPattern.FindStringSubmatch(match)
			return parts[1] + timesStr + parts[2]
		})
		if replaced == text {
			break
		}
		text = replaced
	}

	// The multiplication sign is unambiguous, so it only needs operands
	// touching it on both sides. Prose mentions such as "the sign ×, which"
	// are left untouched because punctuation does not count as an operand.
	crossPattern := regexp.MustCompile(`([\p{L}\p{N})])[ \t]*×[ \t]*([\p{L}\p{N}(])`)
	for {
		replaced := crossPattern.ReplaceAllStringFunc(text, func(match string) string {
			parts := crossPattern.FindStringSubmatch(match)
			return parts[1] + timesStr + parts[2]
		})
		if replaced == text {
			break
		}
		text = replaced
	}

	return text
}

var mathOnlyLinePattern = regexp.MustCompile(`^[0-9\s.,+\-−×÷=/().\[\]%:²³⁴⁵⁶⁷⁸⁹⁰]+$`)

func htIsMathOnlyLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}

	return mathOnlyLinePattern.MatchString(trimmed) && strings.ContainsAny(trimmed, "0123456789")
}

func htReplaceSubtraction(text string, lang string) string {
	minusStr := " minus "
	if lang == "pt-BR" || lang == "es-ES" {
		minusStr = " menos "
	}

	operand := `(?:` +
		`\b\d+(?:[.,/]\d+)*(?:[¹²³⁴⁵⁶⁷⁸⁹⁰]+)?%?` +
		`|\b[A-Za-z]\b` +
		`|\b[A-Za-z]+[ \t]*\([^()\n]*\)` +
		`|\([^()\n]*\)` +
		`)`

	// An ASCII hyphen is also used for ranges and hyphenated words, so it is
	// only converted when the line is an equation (or a standalone math line
	// next to one). The Unicode minus sign is unambiguous and only needs
	// mathematical operands on both sides.
	hyphenPattern := regexp.MustCompile(`(` + operand + `)[ \t\x{00A0}]+-[ \t\x{00A0}]+(` + operand + `)`)
	minusPattern := regexp.MustCompile(`(` + operand + `)[ \t\x{00A0}]*−[ \t\x{00A0}]*` + `(` + operand + `)`)
	// In an equation, the Unicode minus can also separate word operands.
	equationMinusPattern := regexp.MustCompile(`([\p{L}\p{N})])[ \t\x{00A0}]*−[ \t\x{00A0}]*([\p{L}\p{N}(])`)

	lines := strings.Split(text, "\n")
	equationLine := make([]bool, len(lines))
	mathLine := make([]bool, len(lines))
	for i, line := range lines {
		equationLine[i] = strings.Contains(line, "=") ||
			strings.Contains(line, "+") ||
			strings.ContainsAny(line, "×÷")
		mathLine[i] = htIsMathOnlyLine(line)
	}

	neighborIsEquation := func(index int) bool {
		for i := index - 1; i >= 0; i-- {
			if strings.TrimSpace(lines[i]) == "" {
				continue
			}
			return equationLine[i]
		}
		return false
	}
	nextNeighborIsEquation := func(index int) bool {
		for i := index + 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "" {
				continue
			}
			return equationLine[i]
		}
		return false
	}

	replaceWith := func(line string, pattern *regexp.Regexp) string {
		for {
			replaced := pattern.ReplaceAllStringFunc(line, func(match string) string {
				parts := pattern.FindStringSubmatch(match)
				return parts[1] + minusStr + parts[2]
			})
			if replaced == line {
				return line
			}
			line = replaced
		}
	}

	for i := range lines {
		allowHyphen := equationLine[i] || (mathLine[i] && (neighborIsEquation(i) || nextNeighborIsEquation(i)))
		if allowHyphen {
			lines[i] = replaceWith(lines[i], hyphenPattern)
		}
		lines[i] = replaceWith(lines[i], minusPattern)
		if equationLine[i] {
			lines[i] = replaceWith(lines[i], equationMinusPattern)
		}
	}

	return strings.Join(lines, "\n")
}

type htAudioTerm struct {
	en string
	es string
	pt string
}

func (t htAudioTerm) text(lang string) string {
	switch lang {
	case "es-ES":
		if t.es != "" {
			return t.es
		}
	case "pt-BR":
		if t.pt != "" {
			return t.pt
		}
	}
	return t.en
}

var htMathSymbolTerms = map[rune]htAudioTerm{
	// Arithmetic and relations.
	'+': {"plus", "más", "mais"},
	'=': {"equals", "igual", "igual"},
	'×': {"times", "veces", "vezes"},
	'÷': {"divided by", "dividido por", "dividido por"},
	'−': {"minus", "menos", "menos"},
	'±': {"plus or minus", "más o menos", "mais ou menos"},
	'∓': {"minus or plus", "menos o más", "menos ou mais"},
	'∔': {"plus", "más", "mais"},
	'∸': {"minus", "menos", "menos"},
	'∷': {"proportion", "proporción", "proporção"},
	'·': {"times", "veces", "vezes"},
	'⋅': {"times", "veces", "vezes"},
	'∙': {"times", "veces", "vezes"},
	'∘': {"composed with", "compuesto con", "composto com"},
	'∕': {"divided by", "dividido por", "dividido por"},
	'⁄': {"divided by", "dividido por", "dividido por"},
	'∣': {"divides", "divide", "divide"},
	'∤': {"does not divide", "no divide", "não divide"},
	'∥': {"parallel to", "paralelo a", "paralelo a"},
	'∦': {"not parallel to", "no paralelo a", "não paralelo a"},
	'<': {"less than", "menor que", "menor que"},
	'>': {"greater than", "mayor que", "maior que"},
	'≤': {"less than or equal to", "menor o igual que", "menor ou igual a"},
	'≦': {"less than or equal to", "menor o igual que", "menor ou igual a"},
	'≥': {"greater than or equal to", "mayor o igual que", "maior ou igual a"},
	'≧': {"greater than or equal to", "mayor o igual que", "maior ou igual a"},
	'≪': {"much less than", "mucho menor que", "muito menor que"},
	'⋘': {"much less than", "mucho menor que", "muito menor que"},
	'≫': {"much greater than", "mucho mayor que", "muito maior que"},
	'⋙': {"much greater than", "mucho mayor que", "muito maior que"},
	'⋚': {"less than, greater than, or equal to", "menor que, mayor que o igual a", "menor que, maior que ou igual a"},
	'⋛': {"greater than, less than, or equal to", "mayor que, menor que o igual a", "maior que, menor que ou igual a"},
	'≠': {"not equal to", "no es igual a", "não é igual a"},
	'≈': {"approximately equal to", "aproximadamente igual a", "aproximadamente igual a"},
	'≉': {"not approximately equal to", "no es aproximadamente igual a", "não é aproximadamente igual a"},
	'≅': {"congruent to", "congruente con", "congruente com"},
	'≃': {"approximately equal to", "aproximadamente igual a", "aproximadamente igual a"},
	'≡': {"equivalent to", "equivalente a", "equivalente a"},
	'≢': {"not equivalent to", "no equivalente a", "não equivalente a"},
	'∼': {"approximately equal to", "aproximadamente igual a", "aproximadamente igual a"},
	'~': {"approximately", "aproximadamente", "aproximadamente"},
	'≔': {"defined as", "definido como", "definido como"},
	'≕': {"defined as", "definido como", "definido como"},
	'≜': {"defined as", "definido como", "definido como"},
	'≝': {"defined as", "definido como", "definido como"},
	'≮': {"not less than", "no es menor que", "não é menor que"},
	'≯': {"not greater than", "no es mayor que", "não é maior que"},
	'≰': {"neither less than nor equal to", "no es menor ni igual que", "não é menor nem igual a"},
	'≱': {"neither greater than nor equal to", "no es mayor ni igual que", "não é maior nem igual a"},
	'≺': {"precedes", "precede a", "precede"},
	'≻': {"succeeds", "sucede a", "sucede"},
	'≼': {"precedes or equal to", "precede o es igual a", "precede ou é igual a"},
	'≽': {"succeeds or equal to", "sucede o es igual a", "sucede ou é igual a"},
	'∝': {"proportional to", "proporcional a", "proporcional a"},

	// Set theory and logic.
	'∪': {"union", "unión", "união"},
	'⋃': {"union", "unión", "união"},
	'∩': {"intersection", "intersección", "interseção"},
	'⋂': {"intersection", "intersección", "interseção"},
	'⋀': {"and", "y", "e"},
	'⋁': {"or", "o", "ou"},
	'∈': {"belongs to", "pertenece a", "pertence a"},
	'∉': {"does not belong to", "no pertenece a", "não pertence a"},
	'∋': {"contains", "contiene", "contém"},
	'∌': {"does not contain", "no contiene", "não contém"},
	'⊂': {"subset of", "subconjunto de", "subconjunto de"},
	'⊆': {"subset of or equal to", "subconjunto de o igual a", "subconjunto de ou igual a"},
	'⊃': {"superset of", "superconjunto de", "superconjunto de"},
	'⊇': {"superset of or equal to", "superconjunto de o igual a", "superconjunto de ou igual a"},
	'⊄': {"not a subset of", "no es subconjunto de", "não é subconjunto de"},
	'⊅': {"not a superset of", "no es superconjunto de", "não é superconjunto de"},
	'⊈': {"not a subset of or equal to", "no es subconjunto ni igual a", "não é subconjunto nem igual a"},
	'⊉': {"not a superset of or equal to", "no es superconjunto ni igual a", "não é superconjunto nem igual a"},
	'∅': {"empty set", "conjunto vacío", "conjunto vazio"},
	'∖': {"set difference", "diferencia de conjuntos", "diferença de conjuntos"},
	'⊎': {"multiset union", "unión de multiconjuntos", "união de multiconjuntos"},
	'∀': {"for all", "para todo", "para todo"},
	'∃': {"there exists", "existe", "existe"},
	'∄': {"there does not exist", "no existe", "não existe"},
	'∧': {"and", "y", "e"},
	'∨': {"or", "o", "ou"},
	'¬': {"not", "no", "não"},
	'⊢': {"proves", "demuestra", "demonstra"},
	'⊣': {"does not prove", "no demuestra", "não demonstra"},
	'⊨': {"entails", "implica", "implica"},
	'⊤': {"top", "verdadero", "verdadeiro"},
	'⊥': {"perpendicular", "perpendicular", "perpendicular"},

	// Calculus and miscellaneous math.
	'√': {"square root of", "raíz cuadrada de", "raiz quadrada de"},
	'∛': {"cube root of", "raíz cúbica de", "raiz cúbica de"},
	'∜': {"fourth root of", "raíz cuarta de", "raiz quarta de"},
	'∞': {"infinity", "infinito", "infinito"},
	'∑': {"summation", "sumatoria", "somatório"},
	'∏': {"product", "producto", "produtório"},
	'∐': {"coproduct", "coproducto", "coproduto"},
	'∫': {"integral", "integral", "integral"},
	'∬': {"double integral", "integral doble", "integral dupla"},
	'∭': {"triple integral", "integral triple", "integral tripla"},
	'∮': {"contour integral", "integral de contorno", "integral de contorno"},
	'∂': {"partial derivative", "derivada parcial", "derivada parcial"},
	'∇': {"gradient", "gradiente", "gradiente"},
	'∠': {"angle", "ángulo", "ângulo"},
	'∡': {"measured angle", "ángulo medido", "ângulo medido"},
	'∟': {"right angle", "ángulo recto", "ângulo reto"},
	'∴': {"therefore", "por lo tanto", "portanto"},
	'∵': {"because", "porque", "porque"},
	'∎': {"end of proof", "fin de la demostración", "fim da demonstração"},
	'⊕': {"circled plus", "más en círculo", "mais em círculo"},
	'⊖': {"circled minus", "menos en círculo", "menos em círculo"},
	'⊗': {"circled times", "por en círculo", "vezes em círculo"},
	'⊙': {"circled dot", "punto en círculo", "ponto em círculo"},
	'⊞': {"boxed plus", "más en cuadro", "mais em caixa"},
	'⊟': {"boxed minus", "menos en cuadro", "menos em caixa"},
	'∆': {"increment", "incremento", "incremento"},
	'′': {"prime", "prima", "linha"},
	'″': {"double prime", "doble prima", "dupla linha"},
	'‴': {"triple prime", "triple prima", "tripla linha"},
	'^': {"to the power of", "a la potencia de", "à potência de"},

	// Arrows.
	'←': {"left arrow", "flecha izquierda", "seta para a esquerda"},
	'→': {"right arrow", "flecha derecha", "seta para a direita"},
	'↑': {"up arrow", "flecha hacia arriba", "seta para cima"},
	'↓': {"down arrow", "flecha hacia abajo", "seta para baixo"},
	'↔': {"left right arrow", "flecha bidireccional", "seta bidirecional"},
	'↕': {"up down arrow", "flecha vertical", "seta vertical"},
	'↦': {"maps to", "corresponde a", "corresponde a"},
	'⇐': {"is implied by", "es implicado por", "é implicado por"},
	'⇒': {"implies", "implica", "implica"},
	'⇔': {"if and only if", "si y solo si", "se e somente se"},
	'⇍': {"is not implied by", "no es implicado por", "não é implicado por"},
	'⇏': {"does not imply", "no implica", "não implica"},
	'⟵': {"left arrow", "flecha izquierda", "seta para a esquerda"},
	'⟶': {"right arrow", "flecha derecha", "seta para a direita"},
	'⟷': {"left right arrow", "flecha bidireccional", "seta bidirecional"},
	'⟹': {"implies", "implica", "implica"},
	'⟸': {"is implied by", "es implicado por", "é implicado por"},
	'⟺': {"if and only if", "si y solo si", "se e somente se"},
	'⟼': {"maps to", "corresponde a", "corresponde a"},
}

type htMathSymbolSequence struct {
	text string
	term htAudioTerm
}

var htMathSymbolSequences = []htMathSymbolSequence{
	{"<=>", htAudioTerm{"if and only if", "si y solo si", "se e somente se"}},
	{"<->", htAudioTerm{"left right arrow", "flecha bidireccional", "seta bidirecional"}},
	{"<=", htAudioTerm{"less than or equal to", "menor o igual que", "menor ou igual a"}},
	{">=", htAudioTerm{"greater than or equal to", "mayor o igual que", "maior ou igual a"}},
	{"!=", htAudioTerm{"not equal to", "no es igual a", "não é igual a"}},
	{"<>", htAudioTerm{"not equal to", "no es igual a", "não é igual a"}},
	{"=>", htAudioTerm{"implies", "implica", "implica"}},
	{"->", htAudioTerm{"right arrow", "flecha derecha", "seta para a direita"}},
	{"<-", htAudioTerm{"left arrow", "flecha izquierda", "seta para a esquerda"}},
	{":=", htAudioTerm{"defined as", "definido como", "definido como"}},
}

func htIsHorizontalAudioSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\u00A0'
}

// htReplaceMathSymbols converts mathematical symbols that remain after the
// arithmetic conversions into localized words. It handles both Unicode math
// operators (for example "∪", "≈", "≤", "∑", "√") and common ASCII sequences
// ("<=", ">=", "->").
func htReplaceMathSymbols(text string, lang string) string {
	return htReplaceMathSymbolsWithOptions(text, lang, true, true)
}

func htReplaceMathSymbolSequences(text string, lang string) string {
	return htReplaceMathSymbolsWithOptions(text, lang, false, true)
}

func htReplaceMathSymbolsWithOptions(text string, lang string, includeSymbols bool, includeSequences bool) string {
	runes := []rune(text)
	out := make([]rune, 0, len(runes)+16)
	sequenceRunes := make([][]rune, len(htMathSymbolSequences))
	for i := range htMathSymbolSequences {
		sequenceRunes[i] = []rune(htMathSymbolSequences[i].text)
	}
	genericSymbolTerm := htAudioTerm{"mathematical symbol", "símbolo matemático", "símbolo matemático"}
	genericArrowTerm := htAudioTerm{"arrow", "flecha", "seta"}

	trimTrailingSpaces := func() {
		for len(out) > 0 && htIsHorizontalAudioSpace(out[len(out)-1]) {
			out = out[:len(out)-1]
		}
	}
	addWord := func(word string, hasNext bool, next rune) {
		trimTrailingSpaces()
		if len(out) > 0 {
			last := out[len(out)-1]
			if last != '\n' && last != '\r' && last != '(' && last != '[' && last != '{' {
				out = append(out, ' ')
			}
		}
		out = append(out, []rune(word)...)
		if hasNext && next != '\n' && next != '\r' &&
			!strings.ContainsRune(".,;:!?)]}", next) {
			out = append(out, ' ')
		}
	}

	for i := 0; i < len(runes); {
		// Keep HTML tags untouched; they are removed later by htRemoveHTMLTags.
		if runes[i] == '<' {
			j := i + 1
			if j < len(runes) && runes[j] == '/' {
				j++
			}
			if j < len(runes) && ((runes[j] >= 'a' && runes[j] <= 'z') || (runes[j] >= 'A' && runes[j] <= 'Z')) {
				k := j
				for k < len(runes) && runes[k] != '>' && runes[k] != '\n' && runes[k] != '\r' {
					k++
				}
				if k < len(runes) && runes[k] == '>' {
					out = append(out, runes[i:k+1]...)
					i = k + 1
					continue
				}
			}
		}

		matched := false
		for si := 0; includeSequences && si < len(htMathSymbolSequences); si++ {
			seq := sequenceRunes[si]
			if i+len(seq) > len(runes) {
				continue
			}
			equal := true
			for j := range seq {
				if runes[i+j] != seq[j] {
					equal = false
					break
				}
			}
			if !equal {
				continue
			}
			next := i + len(seq)
			for next < len(runes) && htIsHorizontalAudioSpace(runes[next]) {
				next++
			}
			var nextRune rune
			if next < len(runes) {
				nextRune = runes[next]
			}
			addWord(htMathSymbolSequences[si].term.text(lang), next < len(runes), nextRune)
			i = next
			matched = true
			break
		}
		if matched {
			continue
		}

		r := runes[i]
		if !includeSymbols {
			out = append(out, r)
			i++
			continue
		}
		term, ok := htMathSymbolTerms[r]
		if !ok && unicode.Is(unicode.Sm, r) {
			if r >= 0x2190 && r <= 0x21FF {
				term = genericArrowTerm
			} else if r >= 0x27F0 && r <= 0x27FF {
				term = genericArrowTerm
			} else if r >= 0x2900 && r <= 0x297F {
				term = genericArrowTerm
			} else {
				term = genericSymbolTerm
			}
			ok = true
		}
		if !ok {
			out = append(out, r)
			i++
			continue
		}

		next := i + 1
		if next < len(runes) && runes[next] == '\uFE0F' {
			next++
		}
		for next < len(runes) && htIsHorizontalAudioSpace(runes[next]) {
			next++
		}
		var nextRune rune
		if next < len(runes) {
			nextRune = runes[next]
		}
		addWord(term.text(lang), next < len(runes), nextRune)
		i = next
	}
	return string(out)
}

func htReplaceMath(text string, lang string) string {
	timesStr := " times "
	plusStr := " plus "
	equalsStr := " equals "
	divisionStr := " divided by "

	localKeywords, err := htLoadKeywordsDirect(lang, "math_keywords")
	if err == nil && len(localKeywords) > 34 {
		timesStr = localKeywords[33]
		plusStr = localKeywords[34]
	}
	if err == nil && len(localKeywords) > 35 {
		equalsStr = localKeywords[35]
	}
	if err == nil && len(localKeywords) > 36 {
		divisionStr = " " + strings.TrimSpace(localKeywords[36]) + " "
	}

	ret := htReplaceMathSymbolSequences(text, lang)
	ret = htReplaceSubtraction(ret, lang)
	ret = htReplaceMultiplication(ret, timesStr)
	ret = htReplaceDivision(ret, divisionStr)

	ret = strings.ReplaceAll(ret, " + ", plusStr)
	ret = strings.ReplaceAll(ret, " = ", equalsStr)

	ret = strings.ReplaceAll(ret, "  +  ", " "+plusStr+" ")
	ret = strings.ReplaceAll(ret, "  =  ", " "+equalsStr+" ")

	ret = strings.ReplaceAll(ret, " +", " "+plusStr)
	ret = strings.ReplaceAll(ret, "+ ", plusStr+" ")

	ret = strings.ReplaceAll(ret, " =", " "+equalsStr)
	ret = strings.ReplaceAll(ret, "= ", equalsStr+" ")

	ret = htReplaceMathSymbols(ret, lang)

	return ret
}

// htReplaceDivision converts the division sign between two operands into the
// localized "divided by" wording used by the audio files. Prose mentions of
// the sign where punctuation, not an operand, surrounds it (for example
// "the sign ÷, which") are left untouched, following the same rule used for
// the multiplication sign.
func htReplaceDivision(text string, divisionStr string) string {
	divisionPattern := regexp.MustCompile(`([\p{L}\p{N})])[ \t]*÷[ \t]*([\p{L}\p{N}(])`)
	for {
		replaced := divisionPattern.ReplaceAllStringFunc(text, func(match string) string {
			parts := divisionPattern.FindStringSubmatch(match)
			return parts[1] + divisionStr + parts[2]
		})
		if replaced == text {
			break
		}
		text = replaced
	}

	return text
}

func htLoadKeywordsDirect(lang string, name string) ([]string, error) {
	fileName := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, name)

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		return nil, err
	}

	var keywords []string
	if name == "math_keywords" {
		var kf HTMathKeywordsFormat
		err = json.Unmarshal(byteValue, &kf)
		if err != nil {
			htCommonJSONError(byteValue, err)
			return nil, err
		}
		keywords = kf.Keywords
	} else {
		var kf HTKeywordsFormat
		err = json.Unmarshal(byteValue, &kf)
		if err != nil {
			htCommonJSONError(byteValue, err)
			return nil, err
		}
		keywords = kf.Keywords
	}

	return keywords, nil
}

func htReplaceAllExceptions(text string, lang string) string {
	ret := strings.ReplaceAll(text, "(#)", "")

	for _, letter := range htGreekLetters {
		ret = strings.ReplaceAll(ret, letter, htConvertGreekLetter(letter, lang))
	}

	for _, mathSymbol := range []string{"ℕ", "ℤ", "ℚ", "ℝ", "ℂ", "ℙ", "ℕ₀", "ℕ*", "ℕ⁺"} {
		ret = strings.ReplaceAll(ret, mathSymbol, "")
	}

	ret = htRemoveDuplicateParentheses(ret)

	return ret
}

func htRemoveDuplicateParentheses(text string) string {
	duplicateParenRegex := regexp.MustCompile(`(\w+)\s*\(\s*(\w+)\s*\)`)
	return duplicateParenRegex.ReplaceAllStringFunc(text, func(match string) string {
		matches := duplicateParenRegex.FindStringSubmatch(match)
		if len(matches) == 3 && matches[1] == matches[2] {
			return matches[1]
		}
		return match
	})
}

func htSuperscriptToWord(exp string, lang string) string {
	superscriptMap := map[string]map[string]string{
		"0": {"en-US": " to the zero power", "es-ES": " a la cero potencia", "pt-BR": " à zero potência"},
		"1": {"en-US": " to the first power", "es-ES": " a la primera potencia", "pt-BR": " à primeira potência"},
		"2": {"en-US": " squared", "es-ES": " al cuadrado", "pt-BR": " ao quadrado"},
		"3": {"en-US": " cubed", "es-ES": " al cubo", "pt-BR": " ao cubo"},
		"4": {"en-US": " to the fourth power", "es-ES": " a la cuarta potencia", "pt-BR": " à quarta potência"},
		"5": {"en-US": " to the fifth power", "es-ES": " a la quinta potencia", "pt-BR": " à quinta potência"},
		"6": {"en-US": " to the sixth power", "es-ES": " a la sexta potencia", "pt-BR": " à sexta potência"},
		"7": {"en-US": " to the seventh power", "es-ES": " a la septima potencia", "pt-BR": " à sétima potência"},
		"8": {"en-US": " to the eighth power", "es-ES": " a la octava potencia", "pt-BR": " à oitava potência"},
		"9": {"en-US": " to the ninth power", "es-ES": " a la novena potencia", "pt-BR": " à nona potência"},
	}

	if langMap, ok := superscriptMap[exp]; ok {
		if replacement, ok := langMap[lang]; ok {
			return replacement
		}
	}
	return " to the " + exp + " power"
}

// htIsInternalContentLink reports whether href points to the History Tracers
// index. Those links are navigation aids for the web page and should not be
// read aloud in the generated audio.
func htIsInternalContentLink(href string) bool {
	trimmed := strings.TrimSpace(href)
	if trimmed == "" {
		return false
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return false
	}

	if parsed.Host != "" {
		host := strings.ToLower(parsed.Hostname())
		if host != "historytracers.org" && host != "www.historytracers.org" {
			return false
		}
	}

	path := strings.ToLower(parsed.Path)
	for strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") {
		path = strings.TrimPrefix(path, "./")
		path = strings.TrimPrefix(path, "../")
	}
	path = strings.TrimPrefix(path, "/")

	if path == "index.html" || strings.HasSuffix(path, "/index.html") {
		return true
	}
	// The canonical application URL is "/?page=..." (see .htaccess and
	// sitemap.xml), so relative query-only links are internal too.
	return path == "" && parsed.Query().Has("page")
}

func htIsFullyParenthesized(text string) bool {
	text = strings.TrimSpace(text)
	if len(text) < 2 || text[0] != '(' || text[len(text)-1] != ')' {
		return false
	}

	depth := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(text)-1 {
				return false
			}
		}
	}

	return depth == 0
}

func htMathNodeToText(node *html.Node, lang string) string {
	if node == nil {
		return ""
	}

	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}

	if node.Type == html.ElementNode && node.Data == "mfrac" {
		child := node.FirstChild
		if child == nil {
			return ""
		}
		numerator := htMathNodeToText(child, lang)
		denominator := ""
		if child.NextSibling != nil {
			denominator = htMathNodeToText(child.NextSibling, lang)
		}
		if numerator == "" || denominator == "" {
			return ""
		}
		return htRenderMathFraction(numerator, denominator, lang)
	}

	var parts []string
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if part := htMathNodeToText(child, lang); part != "" {
			parts = append(parts, part)
		}
	}

	return strings.Join(parts, " ")
}

func htRenderMathFraction(numerator string, denominator string, lang string) string {
	dividedByStr := "dividido por"
	if len(mathKeywords) > 36 {
		dividedByStr = strings.TrimSpace(mathKeywords[36])
	}
	if dividedByStr == "" {
		dividedByStr = "dividido por"
	}

	needsParentheses := func(expression string) bool {
		if strings.Contains(expression, dividedByStr) {
			return true
		}
		return strings.ContainsAny(expression, "+−-×÷=")
	}

	if needsParentheses(numerator) && !htIsFullyParenthesized(numerator) {
		numerator = "(" + numerator + ")"
	}
	if needsParentheses(denominator) && !htIsFullyParenthesized(denominator) {
		denominator = "(" + denominator + ")"
	}

	return numerator + " " + dividedByStr + " " + denominator
}

var markdownFractionHTMLPattern = regexp.MustCompile(`(?is)<sup>(.*?)</sup>\s*(?:&frasl;|⁄|&#8260;)\s*<sub>(.*?)</sub>`)

// htIsNonReadableAttributeToken reports whether a class name or id belongs to
// interactive game/application markup. Their text is part of the game
// interface (buttons, prompts, feedback, hidden templates) and must not be
// written to audio files.
func htIsNonReadableAttributeToken(token string) bool {
	lower := strings.ToLower(token)
	// Printable board sheets reuse words such as "abacus" and "bone" in their
	// names, but they are content, not a game.
	if strings.HasPrefix(lower, "htboard") {
		return false
	}
	for _, part := range []string{
		"hidden", "text-store", "tutor", "abacus", "soroban", "bone",
		"schyoty", "chooser", "quipu", "mtdraw", "level-badge", "levelbadge",
		"reset-tutor", "reset-btn", "resetbutton", "resettutorbtn",
		"range-slider", "slider-container", "problem-display", "problemdisplay",
		"step-panel", "exercise-header", "warning-message", "buildingtable",
		"yupana-panel", "game-next-btn", "gamehelp", "gameimage",
		"tblhandscounting", "htlongdivisionformat",
	} {
		if strings.Contains(lower, part) {
			return true
		}
	}
	if strings.HasSuffix(lower, "slider") || strings.HasPrefix(lower, "slider-") {
		return true
	}
	if strings.HasPrefix(lower, "game") || strings.HasSuffix(lower, "game") ||
		strings.Contains(lower, "game-") {
		return true
	}
	for _, prefix := range []string{
		"comp", "order", "htcv", "htsrc", "htadd", "htmultgroup", "htmultfill",
		"htsequence", "htgreatersmaller", "htmeasure", "htrect", "htstrings",
		"htcube", "htcomplement", "htcarry", "htoddeven", "htgroupthrees",
		"htdivisiontyped",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// htIsNonReadableElement reports whether an HTML element is hidden from
// readers or belongs to an interactive game/application interface.
func htIsNonReadableElement(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "script", "style", "noscript", "head", "meta", "link", "svg",
		"input", "select", "option", "button", "textarea", "label":
		return true
	}

	for _, a := range n.Attr {
		switch a.Key {
		case "hidden":
			return true
		case "style":
			compactStyle := strings.ToLower(strings.Join(strings.Fields(a.Val), ""))
			if strings.Contains(compactStyle, "display:none") ||
				strings.Contains(compactStyle, "visibility:hidden") {
				return true
			}
		case "class":
			for _, token := range strings.Fields(a.Val) {
				if htIsNonReadableAttributeToken(token) {
					return true
				}
			}
		case "id":
			id := strings.TrimSpace(a.Val)
			// Markdown generates heading ids by lowercasing the title text
			// (e.g. "The Game" -> "the-game"), so only camelCase/custom ids
			// from interactive markup are checked.
			if id != strings.ToLower(id) && htIsNonReadableAttributeToken(id) {
				return true
			}
			if id == "yupana-panel" {
				return true
			}
		}
	}
	return false
}

// htHasDirectFormControl reports whether a parent has a form control as a
// direct child. HTML5 parsing can move malformed game markup (for example
// "<p><h3>Title</h3>Select: <select>") directly under body, so its labels and
// inline elements are siblings of the form controls rather than children.
func htHasDirectFormControl(parent *html.Node) bool {
	if parent == nil || parent.Type != html.ElementNode {
		return false
	}
	if parent.Data != "body" && parent.Data != "html" {
		return false
	}
	for c := parent.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode &&
			(c.Data == "input" || c.Data == "select" || c.Data == "textarea") {
			return true
		}
	}
	return false
}

// htIsInteractiveTable reports whether a table is part of an interactive
// game board (for example the Yupana movement tables) rather than readable
// content. Those tables use dot markers or tc/tf cells to draw the board.
func htIsInteractiveTable(n *html.Node) bool {
	if n.Type != html.ElementNode || n.Data != "table" {
		return false
	}
	var scan func(*html.Node) bool
	scan = func(node *html.Node) bool {
		if node.Type == html.ElementNode {
			for _, a := range node.Attr {
				if a.Key == "class" {
					for _, token := range strings.Fields(a.Val) {
						if strings.EqualFold(token, "dot") {
							return true
						}
					}
				}
				if a.Key == "id" {
					id := strings.ToLower(a.Val)
					if strings.HasPrefix(id, "tc") || strings.HasPrefix(id, "tf") {
						return true
					}
				}
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if scan(c) {
				return true
			}
		}
		return false
	}
	return scan(n)
}

// htContainsFilteredControl reports whether a node has a form field that
// makes its surrounding block part of an interactive widget interface.
func htContainsFilteredControl(n *html.Node, includeButtons bool) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			if htContainsFilteredControl(c, includeButtons) {
				return true
			}
			continue
		}
		switch c.Data {
		case "input", "select", "textarea":
			return true
		case "button":
			if includeButtons {
				return true
			}
		}
		if htContainsFilteredControl(c, includeButtons) {
			return true
		}
	}
	return false
}

// htNextTableCell returns the cell that follows n in the same table row.
func htNextTableCell(n *html.Node) *html.Node {
	for s := n.NextSibling; s != nil; s = s.NextSibling {
		if s.Type == html.ElementNode && (s.Data == "td" || s.Data == "th") {
			return s
		}
	}
	return nil
}

// htNeedsTableCellDot reports whether the text of a table cell needs a final
// dot. Without it the cells of a row are read as a single sentence ("Yes No").
// The last cell is skipped, because every line receives its own final dot, and
// so are the cells next to a symbol, which form an expression ("2", "+", "2").
func htNeedsTableCellDot(n *html.Node, cellText string) bool {
	if n.Data != "td" && n.Data != "th" {
		return false
	}
	next := htNextTableCell(n)
	if next == nil || strings.HasSuffix(cellText, "\n") {
		return false
	}

	isReadable := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	if !strings.ContainsFunc(cellText, isReadable) {
		return false
	}
	var nextText strings.Builder
	var collect func(*html.Node)
	collect = func(node *html.Node) {
		if node.Type == html.TextNode {
			nextText.WriteString(node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			collect(c)
		}
	}
	collect(next)
	following := strings.TrimSpace(nextText.String())
	if following != "" && following != "?" && !strings.ContainsFunc(following, isReadable) {
		return false
	}

	return !strings.ContainsAny(cellText[len(cellText)-1:], ".?!:;,")
}

func htHTML2Text(htmlStr string, lang string) (string, error) {
	// Markdown renders plain fractions such as "1/2" as
	// <sup>1</sup>&frasl;<sub>2</sub>. Turn them back into MathML fractions
	// so they become "1 divided by 2" instead of "⁄ 2".
	htmlStr = markdownFractionHTMLPattern.ReplaceAllString(htmlStr, `<mfrac><mrow>$1</mrow><mrow>$2</mrow></mfrac>`)

	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s", err)
		return "", err
	}
	var b strings.Builder

	blockTags := map[string]bool{
		"p": true, "div": true, "br": true,
		"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
		"li": true, "ul": true, "ol": true, "table": true, "tr": true,
	}

	// helper to collect text from a node (used for links)
	var collectAnchorText func(*html.Node, *strings.Builder)
	collectAnchorText = func(node *html.Node, ab *strings.Builder) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			ab.WriteString(strings.TrimSpace(node.Data))
			ab.WriteByte(' ')
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			collectAnchorText(c, ab)
		}
	}

	// helper to collect text from a node for MathML
	var collectMathMLText func(*html.Node, *strings.Builder, bool)
	collectMathMLText = func(node *html.Node, ab *strings.Builder, addSpace bool) {
		if node == nil {
			return
		}
		if node.Type == html.TextNode {
			ab.WriteString(strings.TrimSpace(node.Data))
			if addSpace {
				ab.WriteByte(' ')
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			collectMathMLText(c, ab, addSpace)
		}
	}

	// main recursive traversal
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if n.Type == html.ElementNode {
			if htIsNonReadableElement(n) || htIsInteractiveTable(n) {
				return
			}
			if n.Data != "html" && n.Data != "body" &&
				htContainsFilteredControl(n, n.Data == "table") {
				return
			}
			if n.Parent != nil && htHasDirectFormControl(n.Parent) && !blockTags[n.Data] {
				return
			}
		}
		if n.Type == html.TextNode && htHasDirectFormControl(n.Parent) {
			return
		}

		switch n.Type {
		case html.TextNode:
			text := strings.TrimSpace(n.Data)
			if text != "" {
				if b.Len() > 0 {
					last := b.String()[b.Len()-1]
					if last != ' ' && last != '\n' {
						b.WriteByte(' ')
					}
				}
				b.WriteString(text)
			}

		case html.ElementNode:
			if blockTags[n.Data] {
				if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
					b.WriteByte('\n')
				}
			}

			if n.Data == "a" {
				var ab strings.Builder
				collectAnchorText(n, &ab)
				anchorText := strings.TrimSpace(ab.String())
				href := ""
				for _, a := range n.Attr {
					if a.Key == "href" {
						href = a.Val
						break
					}
				}
				if anchorText != "" {
					if b.Len() > 0 {
						last := b.String()[b.Len()-1]
						if last != ' ' && last != '\n' {
							b.WriteByte(' ')
						}
					}
					b.WriteString(anchorText)
				}
				if href != "" && !htIsInternalContentLink(href) {
					b.WriteString(" (")
					b.WriteString(href)
					b.WriteString(")")
				}
			} else if n.Data == "mfrac" {
				previousIsFraction := n.PrevSibling != nil && n.PrevSibling.Type == html.ElementNode && n.PrevSibling.Data == "mfrac"
				nextIsFraction := n.NextSibling != nil && n.NextSibling.Type == html.ElementNode && n.NextSibling.Data == "mfrac"
				if previousIsFraction {
					// Adjacent fractions in MathML represent implicit multiplication.
					b.WriteString(" × ")
				}
				child := n.FirstChild
				if child != nil {
					numText := htMathNodeToText(child, lang)
					denText := ""
					if child.NextSibling != nil {
						denText = htMathNodeToText(child.NextSibling, lang)
					}
					if numText != "" && denText != "" {
						if b.Len() > 0 {
							last := b.String()[b.Len()-1]
							if last != ' ' && last != '\n' {
								b.WriteByte(' ')
							}
						}
						fractionText := htRenderMathFraction(numText, denText, lang)
						if previousIsFraction || nextIsFraction {
							fractionText = "(" + fractionText + ")"
						}
						b.WriteString(fractionText)
					}
				}
			} else if n.Data == "msup" || n.Data == "sup" {
				var base, exponent strings.Builder
				child := n.FirstChild
				if n.Data == "sup" && child != nil && child.NextSibling == nil {
					// Ordinary HTML <sup>2</sup>: keep the superscript text.
					collectMathMLText(child, &exponent, false)
				} else if child != nil {
					collectMathMLText(child, &base, false)
					child = child.NextSibling
					if child != nil {
						collectMathMLText(child, &exponent, false)
					}
				}
				baseText := strings.TrimSpace(base.String())
				expText := strings.TrimSpace(exponent.String())
				if baseText == "" && expText != "" {
					if b.Len() > 0 {
						last := b.String()[b.Len()-1]
						if last != ' ' && last != '\n' {
							b.WriteByte(' ')
						}
					}
					b.WriteString(expText)
				} else if baseText != "" && expText != "" {
					if b.Len() > 0 {
						last := b.String()[b.Len()-1]
						if last != ' ' && last != '\n' {
							b.WriteByte(' ')
						}
					}
					expWord := htSuperscriptToWord(expText, lang)
					b.WriteString(baseText)
					b.WriteString(expWord)
				}
			} else {
				start := b.Len()
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c)
				}
				if htNeedsTableCellDot(n, b.String()[start:]) {
					b.WriteByte('.')
				}
			}

			if blockTags[n.Data] {
				if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
					b.WriteByte('\n')
				}
			}

		default:
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
	}

	walk(doc)

	// Normalize whitespace and remove empty lines
	result := strings.ReplaceAll(b.String(), "\r", "")
	lines := strings.Split(result, "\n")
	finalLines := make([]string, 0, len(lines))
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		if trim != "" {
			finalLines = append(finalLines, trim)
		}
	}

	ret := strings.Join(finalLines, "\n\n")
	return ret, nil
}

// htIsInteractiveApp reports whether an HTML text element contains an
// interactive application (e.g. the abacus or the yupana), which should not be
// read aloud by the audio generator.
func htIsInteractiveApp(text string) bool {
	return strings.Contains(text, "sorobanCanvas") || strings.Contains(text, "yupana-panel")
}

func htTextToHumanText(txt *HTText, lang string, dateAbbreviation bool) string {
	var finalText string = ""

	if txt.Format == "html" && htIsInteractiveApp(txt.Text) {
		return finalText
	}

	var htmlText string
	var err error

	text := txt.Text
	htciteGroupRegex := regexp.MustCompile(`\s*\(<htcite\d+>(?:\s*;\s*<htcite\d+>)*\)`)
	text = htciteGroupRegex.ReplaceAllString(text, "")
	htciteRegex := regexp.MustCompile(`\s*<htcite\d+>`)
	text = htciteRegex.ReplaceAllString(text, "")

	if txt.Format == "html" {
		ret := htChangeTag2Keywords(text)

		htmlText = htOverwriteDates(ret, txt.FillDates, "", lang, dateAbbreviation) + "<br />"
	} else if txt.Format == "markdown" {
		work := htOverwriteDates(text, txt.FillDates, txt.PostMention, lang, dateAbbreviation)
		htmlText = htMarkdownToHTML(work) + "<br />"
	} else {
		htFormatNotExpected(txt.Format)
	}

	if txt.PostMention == " " {
		txt.PostMention = ""
	}

	finalText, err = htHTML2Text(htmlText, lang)
	if err != nil {
		panic(err)
	}

	if len(txt.ImgDesc) > 0 {
		finalText += "\n" + txt.ImgDesc
	}

	finalText = htReplaceAllExceptions(finalText, lang)

	return finalText
}

func htOverwriteDates(text string, dates []HTDate, PostMention string, lang string, dateAbbreviation bool) string {
	for i := 0; i < len(dates); i++ {
		dt := htDateToString(&dates[i], lang, dateAbbreviation)
		overwrite := "<htdate" + strconv.Itoa(i) + ">"
		text = strings.Replace(text, overwrite, dt, 1)
	}
	return text + PostMention
}

func htTextCommonContent(idx *HTCommonContent, lang string) string {
	var finalText string = ""
	var htmlText string = ""
	var err error

	if len(idx.HTMLValue) > 0 {
		for i := range idx.HTMLValue {
			htmlText += htTextToHumanText(&idx.HTMLValue[i], lang, false)
		}
	} else if len(idx.Value) > 0 {
		for i := 0; i < len(idx.Value); i++ {
			fv := &idx.Value[i]

			work := fmt.Sprintf("%s : %s\n", fv.Name, fv.Desc)

			htmlText += htOverwriteDates(work, idx.FillDates, ".", lang, false)
		}
		htmlText = htMarkdownToHTML(htmlText)
	} else {
		return finalText
	}

	finalText, err = htHTML2Text(htmlText, lang)
	if err != nil {
		panic(err)
	}

	return finalText + "\n"
}

func htLoopThroughContentFiles(Title string, Content []ClassTemplateContent, lang string) string {
	var ret string = ""
	if len(Title) > 0 {
		ret = Title + ".\n\n"
	}
	for _, content := range Content {
		for j := 0; j < len(content.Text); j++ {
			text := &content.Text[j]
			ret += htTextToHumanText(text, lang, false)
			ret += text.PostMention + "\n\n"
		}
		ret += ".\n\n"
	}

	return ret
}

func htWriteClassIndexFile(lang string, index *ClassIdx) (string, error) {
	id := uuid.New()
	strID := id.String()

	tmpFile := fmt.Sprintf("%slang/%s/%s.tmp", CFG.SrcPath, lang, strID)

	fp, err := os.Create(tmpFile)
	if err != nil {
		return "", err
	}

	if err := htEncodeJSONAndClose(fp, index); err != nil {
		os.Remove(tmpFile)
		return "", err
	}

	return tmpFile, nil
}

func htAddNewSourceToDirectory(newFile string) {
	htAddNewSourceEntryToDB(newFile)
}

func htAddNewJSToDirectory(newFile string) {
	srcPath := fmt.Sprintf("%ssrc/js/ht_classes.js", CFG.SrcPath)
	dstPath := fmt.Sprintf("%sjs/%s.js", CFG.SrcPath, newFile)

	if verboseFlag {
		fmt.Println("Copying ", srcPath, " to ", dstPath)
	}

	if err := HTCopyFilesWithoutChanges(dstPath, srcPath); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR copying", srcPath, "to", dstPath, ":", err)
	}
}

func htFormatNotExpected(format string) {
	text := fmt.Sprintf("Format '%s' not expected", format)
	panic(text)
}

func htDirectoryExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func htRemoveFilesWithoutextension(path string, ext string) {
	if !htDirectoryExists(path) {
		return
	}

	files, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}

	// Process each file
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if filepath.Ext(file.Name()) == ext {
			continue
		}

		filePath := filepath.Join(path, file.Name())
		err := os.Remove(filePath)
		if err != nil {
			panic(err)
		}
	}
}
