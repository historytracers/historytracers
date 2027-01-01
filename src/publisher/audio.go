// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	. "github.com/historytracers/common"
)

var familyMarriagesMap map[string]string
var linesMap map[string]int
var defaultFamilyTop string = ""

// COMMON
func htMarkdownToHTML(str string) string {
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs | parser.NoEmptyLineBeforeBlock
	p := parser.NewWithExtensions(extensions)
	md := []byte(str)
	doc := p.Parse(md)

	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)

	out := markdown.Render(doc, renderer)
	ret := string(out)
	return ret
}

// Families
func htTextFamilyIndex(idx *IdxFamilyContent, lang string) string {
	var finalText string = ""
	var htmlText string = ""
	var err error

	if len(idx.HTMLValue) > 0 {
		for i := range idx.HTMLValue {
			htmlText += htTextToHumanText(&idx.HTMLValue[i], lang, false) + "\n\n"
		}
	} else if len(idx.Value) > 0 {
		for i := 0; i < len(idx.Value); i++ {
			fv := &idx.Value[i]

			work := fmt.Sprintf("%s : %s\n", fv.Name, fv.Desc)

			htmlText += htOverwriteDates(work, idx.FillDates, "", lang, false)
		}
		htmlText = htMarkdownToHTML(htmlText)
	} else {
		return finalText
	}

	finalText, err = htHTML2Text(htRemoveSVGBlocks(htmlText), lang)
	if err != nil {
		panic(err)
	}

	return finalText + "\n"
}

// LOAD TREE AS DEFAULT VALUE
func htTextHTMLMarriageIntroduction(name string, marrType string) string {
	var idx int = 17
	if marrType != "theory" {
		idx = 18
	}
	return "<h4>" + commonKeywords[idx] + " " + name + ".</h4>"
}

func htTextChildIntroduction(lang string, parent1 string, parent2 string, child string, childType string) string {
	var ret string = "<p>"

	if lang == "pt-BR" {
		if childType == "hypothesis" {
			ret += "Hipoteticamente "
		}

		ret += parent1 + " e " + parent2 + " são os pais de " + child + " "
	} else if lang == "es-ES" {
		if childType == "hypothesis" {
			ret += "Hipotéticamente "
		}
		ret += parent1 + " y " + parent2 + " son los padres de " + child + " "
	} else {
		if childType == "hypothesis" {
			ret += "Hypothetically "
		}
		ret += parent1 + " and " + parent2 + " are the parents of " + child + " "
	}

	return ret
}

func htTextFamilyIntroduction(name string) string {
	return "\n" + commonKeywords[8] + ": " + name + ".\n\n"
}

func htTextPersonIntroduction(name string) string {
	return commonKeywords[9] + ": " + name + ".\n"
}

func htTextParentsIntroduction(lang string, sex string, parent1 string, parent2 string) string {
	var intro string = ""
	if sex != "male" && sex != "masculino" && sex != "feminino" && sex != "femenino" && sex != "female" {
		text := fmt.Sprintf("%s is an Invalid value: 'male', 'masculino', 'feminino' and 'female'.", sex)
		panic(text)
	}

	if lang == "pt-BR" {
		if sex == "masculino" {
			intro = "Filho de "
		} else {
			intro = "Filha de "
		}
		return intro + parent1 + " e " + parent2 + ".\n"
	} else if lang == "es-ES" {
		if sex == "masculino" {
			intro = "Hijo de "
		} else {
			intro = "Hija de "
		}
		return intro + parent1 + " y " + parent2 + ".\n"
	}

	if sex == "male" {
		intro = "Son of "
	} else {
		intro = "Daughter of "
	}
	return intro + parent1 + " and " + parent2 + ".\n"
}

func htLocalHTML2Text(htmlText string, lang string) string {
	var finalText string = ""
	if len(htmlText) > 0 {
		ret := strings.ReplaceAll(htmlText, "<div class=\"first_steps_reflection\" id=\"myFirstReflection\">", commonKeywords[55])

		partial, err := htHTML2Text(htRemoveSVGBlocks(ret), lang)
		if err != nil {
			panic(err)
		}
		finalText += partial + ".\n\n"
	}
	finalText = htReplaceAllExceptions(finalText, lang)
	return finalText
}

func htTextFamily(families *Family, lang string) string {
	var finalText string = families.Title + ".\n\n" + defaultFamilyTop
	var htmlText string = ""

	if families.Prerequisites != nil {
		for _, pre := range families.Prerequisites {
			ht := HTText(pre)
			finalText += htTextToHumanText(&ht, lang, false)
		}
	}

	if families.Maps != nil {
		finalText += commonKeywords[79] + ".\n\n" + commonKeywords[80] + "\n"
		for _, maps := range families.Maps {
			finalText += fmt.Sprintf("%s %d: ", commonKeywords[81], maps.Order)
			htmlText = htOverwriteDates(maps.Text, maps.DateTime, ".", lang, false)
			finalText += htLocalHTML2Text(htmlText, lang)
		}
	}

	if families.Common != nil {
		for _, comm := range families.Common {
			if comm.Format == "html" {
				comm_text := htChangeTag2Keywords(comm.Text)
				htmlText += htOverwriteDates(comm_text, comm.FillDates, "", lang, false)
			} else if comm.Format == "markdown" {
				tmp := htOverwriteDates(comm.Text, comm.FillDates, comm.PostMention, lang, false)
				htmlText += htMarkdownToHTML(tmp)
			} else {
				htFormatNotExpected(comm.Format)
			}
		}

		finalText += htLocalHTML2Text(htmlText, lang)
	}

	for _, family := range families.Families {
		finalText += htTextFamilyIntroduction(family.Name)

		if family.History != nil {
			htmlText = ""
			for j := 0; j < len(family.History); j++ {
				hist := &family.History[j]

				if hist.Format == "html" {
					htmlText += htOverwriteDates(hist.Text, hist.FillDates, "", lang, false)
				} else if hist.Format == "markdown" {
					tmp := htOverwriteDates(hist.Text, hist.FillDates, hist.PostMention, lang, false)
					htmlText += htMarkdownToHTML(tmp)
				} else {
					htFormatNotExpected(hist.Format)
				}

				if len(hist.ImgDesc) > 0 {
					htmlText += "<p>" + hist.ImgDesc + "</p>"
				}
			}

			finalText += htLocalHTML2Text(htmlText, lang)
		}

		if family.People == nil {
			continue
		}

		for j := 0; j < len(family.People); j++ {
			person := &family.People[j]
			finalText += "\n\n" + htTextPersonIntroduction(person.Name)

			if person.Sex == "feminine" {
				person.Sex = "female"
			} else if person.Sex == "masculine" {
				person.Sex = "male"
			}

			if person.History != nil {
				htmlText = ""
				for k := 0; k < len(person.History); k++ {
					hist := &person.History[k]

					if hist.Format == "html" {
						htmlText += htOverwriteDates(hist.Text, hist.FillDates, "", lang, false)
					} else if hist.Format == "markdown" {
						tmp := htOverwriteDates(hist.Text, hist.FillDates, hist.PostMention, lang, false)
						htmlText += htMarkdownToHTML(tmp)
					} else {
						htFormatNotExpected(hist.Format)
					}

					if len(hist.ImgDesc) > 0 {
						htmlText += "<p>" + hist.ImgDesc + "</p>"
					}
				}

				finalText += htLocalHTML2Text(htmlText, lang)
			}

			if person.Parents != nil {
				for k := 0; k < len(person.Parents); k++ {
					parents := &person.Parents[k]
					finalText += htTextParentsIntroduction(lang, person.Sex, parents.FatherName, parents.MotherName)
				}
			}

			if person.Marriages != nil {
				for k := 0; k < len(person.Marriages); k++ {
					marr := &person.Marriages[k]
					if _, ok := familyMarriagesMap[marr.ID]; !ok {
						familyMarriagesMap[marr.ID] = marr.Name
					}

					htmlText = ""
					htmlText += htTextHTMLMarriageIntroduction(marr.Name, marr.Type)
					for m := 0; m < len(marr.History); m++ {
						hist := &marr.History[m]

						if hist.Format == "html" {
							htmlText += htOverwriteDates(hist.Text, hist.FillDates, "", lang, false)
						} else if hist.Format == "markdown" {
							tmp := htOverwriteDates(hist.Text, hist.FillDates, hist.PostMention, lang, false)
							htmlText += htMarkdownToHTML(tmp)
						} else {
							htFormatNotExpected(hist.Format)
						}

						if len(hist.ImgDesc) > 0 {
							htmlText += "<p>" + hist.ImgDesc + "</p>"
						}
					}

					finalText += htLocalHTML2Text(htmlText, lang)
				}
			}

			if person.Children != nil {
				for k := 0; k < len(person.Children); k++ {
					var parent2 string = ""
					child := &person.Children[k]
					if data, ok := familyMarriagesMap[child.MarriageID]; ok {
						parent2 = data
					}
					htmlText = ""
					htmlText += htTextChildIntroduction(lang, person.FullName, parent2, child.Name, child.Type)
					for m := 0; m < len(child.History); m++ {
						hist := &child.History[m]
						if hist.Format == "html" {
							htmlText += htOverwriteDates(hist.Text, hist.FillDates, "", lang, false)
						} else if hist.Format == "markdown" {
							tmp := htOverwriteDates(hist.Text, hist.FillDates, hist.PostMention, lang, false)
							htmlText += htMarkdownToHTML(tmp)
						} else {
							htFormatNotExpected(hist.Format)
						}

						if len(hist.ImgDesc) > 0 {
							htmlText += "<p>" + hist.ImgDesc + "</p>"
						}
					}

					finalText += htLocalHTML2Text(htmlText, lang)
				}
			}
		}
	}

	if families.Exercises != nil {
		finalText += htPrepareQuestions(families.Exercises, lang)
	}

	return finalText + "\n"
}

func htFamilyAudio(fileName string, lang string) error {
	familyMarriagesMap = make(map[string]string)
	localPath := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, fileName)
	if verboseFlag {
		fmt.Println("Parsing Family File", localPath)
	}

	byteValue, err := htOpenFileReadClose(localPath)
	if err != nil {
		return err
	}

	var family Family
	err = json.Unmarshal(byteValue, &family)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	htLoadSourceFromFile(family.Sources)

	audioTxt := htTextFamily(&family, lang)
	audioTxt = htAdjustAudioStringBeforeWrite(audioTxt, lang)
	audioTxt = htRemoveAsiaticCharacters(audioTxt)
	err = htWriteAudioFile(fileName, lang, audioTxt)
	if err != nil {
		return err
	}

	newFile, err := htWriteTmpFile(lang, &family)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}
	HTCopyFilesWithoutChanges(localPath, newFile)
	err = os.Remove(newFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	if verboseFlag {
		htReportErrLineCounter(localPath, fileName, lang)
	}

	return nil
}

// htPlaceholderTagRegex matches the empty tags that htChangeTag2Keywords
// replaces with localized messages (and the citation that may follow the
// America/Abya Yala message).
var htPlaceholderTagRegex = regexp.MustCompile(`<span id="ht(?:ZoomImage|AmericaAbyaYala|Chart|Age)Msg"></span>(?:\s*\(<htcite\d+>\)\.?)?|<p(?: style="font-style: italic;")? id="ht(?:ChinaZhongguo|JapanNipponNihonKoku)"></p>`)

// htContentWithoutPlaceholderTags returns a copy of content without the
// placeholder tags, so their messages are not inserted in the audio text.
// content itself is not modified, because it is written back to its file.
func htContentWithoutPlaceholderTags(content []ClassTemplateContent) []ClassTemplateContent {
	ret := make([]ClassTemplateContent, len(content))
	for i, c := range content {
		ret[i] = ClassTemplateContent{ID: c.ID, Text: make([]HTText, len(c.Text))}
		for j, t := range c.Text {
			t.Text = htPlaceholderTagRegex.ReplaceAllString(t.Text, "")
			ret[i].Text[j] = t
		}
	}
	return ret
}

func htLoadTreeData(lang string) {
	var ctf ClassTemplateFile
	localPath, err := htLoadClassFileFormat(&ctf, "tree", lang)
	if err != nil {
		panic(err)
	}

	// The placeholders of the tree page (e.g. htZoomImageMsg) describe that
	// page; they must not add their messages to the audio of every family.
	defaultFamilyTop = htLoopThroughContentFiles(ctf.Title, htContentWithoutPlaceholderTags(ctf.Content), lang)
	defaultFamilyTop = htAdjustAudioStringBeforeWrite(defaultFamilyTop, lang)
	defaultFamilyTop = htRemoveAsiaticCharacters(defaultFamilyTop)

	newFile, err := htWriteTmpFile(lang, &ctf)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		panic(err)
	}
	HTCopyFilesWithoutChanges(localPath, newFile)
	err = os.Remove(newFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		panic(err)
	}

	if verboseFlag {
		htReportErrLineCounter(localPath, "tree", lang)
	}
}

func htLoadFamilyIndex(fileName string, lang string) error {
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		return err
	}

	var index IdxFamily
	err = json.Unmarshal(byteValue, &index)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	var indexTxt string = ""
	for _, content := range index.Contents {
		if verboseFlag {
			fmt.Println("Making audio for", content.ID)
		}
		indexTxt += htTextFamilyIndex(&content, lang)

		value := content.Value
		for j := 0; j < len(value); j++ {
			err := htFamilyAudio(value[j].ID, lang)
			if err != nil {
				return err
			}
		}
	}

	newFile, err := htWriteFamilyIndexFile(lang, &index)
	if err != nil {
		return err
	}

	HTCopyFilesWithoutChanges(fileName, newFile)
	err = os.Remove(newFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	indexTxt = htAdjustAudioStringBeforeWrite(indexTxt, lang)
	indexTxt = htRemoveAsiaticCharacters(indexTxt)
	err = htWriteAudioFile("families", lang, indexTxt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	return nil
}

func htFamiliesToAudio() {
	for _, dir := range htLangPaths {
		htLoadKeywordFile("common_keywords", dir)
		htLoadKeywordFile("math_keywords", dir)
		htLoadTreeData(dir)

		localPath := fmt.Sprintf("%slang/%s/families.json", CFG.SrcPath, dir)
		err := htLoadFamilyIndex(localPath, dir)
		if err != nil {
			panic(err)
		}
	}
}

// Index Files
func htParseIndexText(index *ClassIdx, lang string) string {
	var ret string = index.Title + ".\n\n"
	txt := HTText{Source: nil, IsTable: false, ImgDesc: "", PostMention: "", Format: "markdown"}
	for _, content := range index.Content {
		var htmlText = ""

		if len(content.HTMLValue) > 0 && len(content.Value) > 0 {
			panic("You cannot have both HTMLValue and Value filled.")
		}

		if len(content.HTMLValue) > 0 {
			for j := range content.HTMLValue {
				htmlText += htTextToHumanText(&content.HTMLValue[j], lang, false) + "\n\n"
			}
		} else {
			if len(content.Value) > 0 {
				for j := 0; j < len(content.Value); j++ {
					value := &content.Value[j]
					txt.Text = value.Desc
					txt.FillDates = content.DateTime
					htmlText += "<p>" + value.Name + ": " + htTextToHumanText(&txt, lang, false) + "</p>"
				}
			}
		}

		finalText, err := htHTML2Text(htRemoveSVGBlocks(htmlText), lang)
		if err != nil {
			panic(err)
		}

		ret += finalText + "\n"
	}

	return ret
}

func htClassIdxAudio(localPath string, indexName string, lang string) error {
	byteValue, err := htOpenFileReadClose(localPath)
	if err != nil {
		return err
	}

	var index ClassIdx
	err = json.Unmarshal(byteValue, &index)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	newFile, err := htWriteTmpFile(lang, &index)
	if err != nil {
		panic(err)
	}
	HTCopyFilesWithoutChanges(localPath, newFile)
	err = os.Remove(newFile)
	if err != nil {
		panic(err)
	}

	if verboseFlag {
		htReportErrLineCounter(localPath, localPath, lang)
	}
	return nil
}

// Overall Files
func htConvertClassesToAudio(pages []string, lang string) {
	for _, page := range pages {
		var ctf ClassTemplateFile
		if len(page) == 0 {
			continue
		}

		localPath, err := htLoadClassFileFormat(&ctf, page, lang)
		if err != nil {
			panic(err)
		}

		audioTxt := htLoopThroughContentFiles(ctf.Title, ctf.Content, lang)
		if ctf.Exercises != nil {
			audioTxt += htPrepareQuestions(ctf.Exercises, lang)
		}
		audioTxt = htAdjustAudioStringBeforeWrite(audioTxt, lang)
		audioTxt = htRemoveAsiaticCharacters(audioTxt)

		err = htWriteAudioFile(page, lang, audioTxt)
		if err != nil {
			panic(err)
		}

		newFile, err := htWriteTmpFile(lang, &ctf)
		if err != nil {
			panic(err)
		}
		equal, err := HTAreFilesEqual(newFile, localPath)
		if !equal && err == nil || updateDateFlag == true {
			if err := htUpdateSitemapLastmod(page, htStampLastUpdate(&ctf.LastUpdate)); err != nil {
				panic(err)
			}
			err = os.Remove(newFile)
			if err != nil {
				panic(err)
			}
			newFile, err = htWriteTmpFile(lang, &ctf)
			if err != nil {
				panic(err)
			}
		}

		HTCopyFilesWithoutChanges(localPath, newFile)
		err = os.Remove(newFile)
		if err != nil {
			panic(err)
		}
		if verboseFlag {
			htReportErrLineCounter(localPath, page, lang)
		}
	}
}

func htConvertOverallTextToAudio() {
	pages := []string{"main", "contact", "acknowledgement", "release", "2a2cbd69-7f09-4a58-aff1-6fbff8c5bda5", "a86f373e-c908-4796-8a96-427ba5d4c889", "sources", "genealogical_first_steps", "genealogical_faq", "0ac0098b-cae0-4df2-a3aa-f0aaf2cde5e0", "partnership", "tree"}
	for _, dir := range htLangPaths {
		htLoadKeywordFile("common_keywords", dir)
		htLoadKeywordFile("math_keywords", dir)

		htConvertClassesToAudio(pages, dir)
	}
}

func htConvertIndexTextToAudio(idxName string, localPath string, lang string) {
	var pages []string
	byteValue, err := htOpenFileReadClose(localPath)
	if err != nil {
		panic(err)
	}

	var index ClassIdx
	err = json.Unmarshal(byteValue, &index)
	if err != nil {
		htCommonJSONError(byteValue, err)
		panic(err)
	}

	for _, ptr := range index.Content {
		if ptr.Value == nil {
			continue
		}

		for _, values := range ptr.Value {
			pages = append(pages, values.ID)
		}
	}

	htConvertClassesToAudio(pages, lang)

	audioTxt := htParseIndexText(&index, lang)
	audioTxt = htAdjustAudioStringBeforeWrite(audioTxt, lang)
	audioTxt = htRemoveAsiaticCharacters(audioTxt)
	err = htWriteAudioFile(idxName, lang, audioTxt)
	if err != nil {
		panic(err)
	}

	indexUpdated := false
	_, fileWasModified := htGitModifiedMap[localPath]
	if fileWasModified {
		htStampLastUpdate(&index.LastUpdate)
		indexUpdated = true
	}

	newFile, err := htWriteTmpFile(lang, &index)
	if err != nil {
		panic(err)
	}
	equal, err := HTAreFilesEqual(newFile, localPath)
	if !equal && err == nil || updateDateFlag == true {
		htStampLastUpdate(&index.LastUpdate)
		indexUpdated = true
		err = os.Remove(newFile)
		if err != nil {
			panic(err)
		}
		newFile, err = htWriteTmpFile(lang, &index)
		if err != nil {
			panic(err)
		}
	}

	if indexUpdated {
		if err := htUpdateSitemapLastmod(idxName, index.LastUpdate[0]); err != nil {
			panic(err)
		}
	}

	HTCopyFilesWithoutChanges(localPath, newFile)
	err = os.Remove(newFile)
	if err != nil {
		panic(err)
	}

	if verboseFlag {
		htReportErrLineCounter(localPath, idxName, lang)
	}
}

func htIndexesToAudio() {
	for _, dir := range htLangPaths {
		htLoadKeywordFile("common_keywords", dir)
		htLoadKeywordFile("math_keywords", dir)

		for _, idx := range indexFiles {
			fileName := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, dir, idx)
			htConvertIndexTextToAudio(idx, fileName, dir)
		}
	}
}

func htConvertFunctionAbbreviation(text string, lang string) string {
	preposition := "de"
	if lang == "en-US" {
		preposition = "of"
	}

	powerMap := map[string]map[string]string{
		"ao quadrado": {"en-US": "squared", "es-ES": "al cuadrado", "pt-BR": "ao quadrado"},
		"ao cubo":     {"en-US": "cubed", "es-ES": "al cubo", "pt-BR": "ao cubo"},
		"al cuadrado": {"en-US": "squared", "es-ES": "al cuadrado", "pt-BR": "ao quadrado"},
		"al cubo":     {"en-US": "cubed", "es-ES": "al cubo", "pt-BR": "ao cubo"},
		"squared":     {"en-US": "squared", "es-ES": "al cuadrado", "pt-BR": "ao quadrado"},
		"cubed":       {"en-US": "cubed", "es-ES": "al cubo", "pt-BR": "ao cubo"},
	}

	funcMap := map[string]map[string]string{
		"cos":    {"en-US": "cosine", "es-ES": "coseno", "pt-BR": "cosseno"},
		"sin":    {"en-US": "sine", "es-ES": "seno", "pt-BR": "seno"},
		"sen":    {"en-US": "sine", "es-ES": "seno", "pt-BR": "seno"},
		"tan":    {"en-US": "tangent", "es-ES": "tangente", "pt-BR": "tangente"},
		"sec":    {"en-US": "secant", "es-ES": "secante", "pt-BR": "secante"},
		"csc":    {"en-US": "cosecant", "es-ES": "cosecante", "pt-BR": "cossecante"},
		"cot":    {"en-US": "cotangent", "es-ES": "cotangente", "pt-BR": "cotangente"},
		"arccos": {"en-US": "arc cosine", "es-ES": "arcocoseno", "pt-BR": "arcocosseno"},
		"arcsin": {"en-US": "arc sine", "es-ES": "arcoseno", "pt-BR": "arcosseno"},
		"arctan": {"en-US": "arc tangent", "es-ES": "arcotangente", "pt-BR": "arcotangente"},
		"log":    {"en-US": "logarithm", "es-ES": "logaritmo", "pt-BR": "logaritmo"},
		"ln":     {"en-US": "natural logarithm", "es-ES": "logaritmo natural", "pt-BR": "logaritmo natural"},
		"exp":    {"en-US": "exponential", "es-ES": "exponencial", "pt-BR": "exponencial"},
		"sqrt":   {"en-US": "square root", "es-ES": "raíz cuadrada", "pt-BR": "raiz quadrada"},
		"abs":    {"en-US": "absolute value", "es-ES": "valor absoluto", "pt-BR": "valor absoluto"},
		"max":    {"en-US": "maximum", "es-ES": "máximo", "pt-BR": "máximo"},
		"min":    {"en-US": "minimum", "es-ES": "mínimo", "pt-BR": "mínimo"},
		"mod":    {"en-US": "modulo", "es-ES": "módulo", "pt-BR": "módulo"},
	}

	for abbr, langMap := range funcMap {
		if full, ok := langMap[lang]; ok {
			pattern := regexp.MustCompile(`\b` + abbr + `\s*\(\s*([^)]+)\s*\)`)
			text = pattern.ReplaceAllString(text, full+" "+preposition+" $1")

			superscriptPattern := regexp.MustCompile(`\b` + abbr + `([¹²³⁴⁵⁶⁷⁸⁹⁰])\s*\(\s*([^)]+)\s*\)`)
			text = superscriptPattern.ReplaceAllString(text, full+"$1 "+preposition+" $2")
		}
	}

	for power, powerLangMap := range powerMap {
		if powerWord, ok := powerLangMap[lang]; ok {
			powerPattern := regexp.MustCompile(`(\w+)\s+` + power + `\s*\(\s*([^)]+)\s*\)`)
			text = powerPattern.ReplaceAllString(text, "$1 "+powerWord+" "+preposition+" $2")
		}
	}

	return text
}

func htConvertSuperscript(text string, lang string) string {
	superscriptMap := map[string]map[string]string{
		"¹":      {"en-US": " to the first power", "es-ES": " a la primera potencia", "pt-BR": " à primeira potência"},
		"²":      {"en-US": " squared", "es-ES": " al cuadrado", "pt-BR": " ao quadrado"},
		"³":      {"en-US": " cubed", "es-ES": " al cubo", "pt-BR": " ao cubo"},
		"⁴":      {"en-US": " to the fourth power", "es-ES": " a la cuarta potencia", "pt-BR": " à quarta potência"},
		"⁵":      {"en-US": " to the fifth power", "es-ES": " a la quinta potencia", "pt-BR": " à quinta potência"},
		"⁶":      {"en-US": " to the sixth power", "es-ES": " a la sexta potencia", "pt-BR": " à sexta potência"},
		"⁷":      {"en-US": " to the seventh power", "es-ES": " a la séptima potencia", "pt-BR": " à sétima potência"},
		"⁸":      {"en-US": " to the eighth power", "es-ES": " a la octava potencia", "pt-BR": " à oitava potência"},
		"⁹":      {"en-US": " to the ninth power", "es-ES": " a la novena potencia", "pt-BR": " à nona potência"},
		"⁰":      {"en-US": " to the zero power", "es-ES": " a la cero potencia", "pt-BR": " à zero potência"},
		"&sup1;": {"en-US": " to the first power", "es-ES": " a la primera potencia", "pt-BR": " à primeira potência"},
		"&sup2;": {"en-US": " squared", "es-ES": " al cuadrado", "pt-BR": " ao quadrado"},
		"&sup3;": {"en-US": " cubed", "es-ES": " al cubo", "pt-BR": " ao cubo"},
	}

	// Handle implicit multiplication between variables/functions with superscripts
	// Pattern: variable² function²(argument) or function²(argument) variable²
	implicitMultPattern := regexp.MustCompile(`(\w+)([¹²³⁴⁵⁶⁷⁸⁹⁰])\s+(\w+)([¹²³⁴⁵⁶⁷⁸⁹⁰])\s*\(`)

	timesStr := " vezes "
	if lang == "en-US" {
		timesStr = " times "
	} else if lang == "es-ES" {
		timesStr = " por "
	}

	text = implicitMultPattern.ReplaceAllString(text, "$1$2 "+timesStr+"$3$4(")

	// Handle case where function with superscript comes first
	reversePattern := regexp.MustCompile(`(\w+)([¹²³⁴⁵⁶⁷⁸⁹⁰])\s*\(\s*([^)]+)\s*\)\s+(\w+)([¹²³⁴⁵⁶⁷⁸⁹⁰])`)
	text = reversePattern.ReplaceAllString(text, "$1$2($3) "+timesStr+"$4$5")

	for superscript, langMap := range superscriptMap {
		if replacement, ok := langMap[lang]; ok {
			text = strings.ReplaceAll(text, superscript, replacement)
		}
	}

	return text
}

func htConvertGreekLetter(letter string, lang string) string {
	var greekLetterMap map[string]map[string]string

	greekLetterMap = map[string]map[string]string{
		"α": {"en-US": "alpha", "es-ES": "alfa", "pt-BR": "alfa"},
		"β": {"en-US": "beta", "es-ES": "beta", "pt-BR": "beta"},
		"γ": {"en-US": "gamma", "es-ES": "gama", "pt-BR": "gama"},
		"δ": {"en-US": "delta", "es-ES": "delta", "pt-BR": "delta"},
		"ε": {"en-US": "epsilon", "es-ES": "épsilon", "pt-BR": "epsilon"},
		"ζ": {"en-US": "zeta", "es-ES": "zeta", "pt-BR": "zeta"},
		"η": {"en-US": "eta", "es-ES": "eta", "pt-BR": "eta"},
		"θ": {"en-US": "theta", "es-ES": "theta", "pt-BR": "teta"},
		"ι": {"en-US": "iota", "es-ES": "iota", "pt-BR": "iota"},
		"κ": {"en-US": "kappa", "es-ES": "kappa", "pt-BR": "kappa"},
		"λ": {"en-US": "lambda", "es-ES": "lambda", "pt-BR": "lambda"},
		"μ": {"en-US": "mu", "es-ES": "mu", "pt-BR": "mi"},
		"ν": {"en-US": "nu", "es-ES": "nu", "pt-BR": "ni"},
		"ξ": {"en-US": "xi", "es-ES": "xi", "pt-BR": "xi"},
		"π": {"en-US": "pi", "es-ES": "pi", "pt-BR": "pi"},
		"ρ": {"en-US": "rho", "es-ES": "rho", "pt-BR": "ro"},
		"σ": {"en-US": "sigma", "es-ES": "sigma", "pt-BR": "sigma"},
		"τ": {"en-US": "tau", "es-ES": "tau", "pt-BR": "tau"},
		"υ": {"en-US": "upsilon", "es-ES": "ípsilon", "pt-BR": "ípsilon"},
		"φ": {"en-US": "phi", "es-ES": "fi", "pt-BR": "fi"},
		"ϕ": {"en-US": "phi", "es-ES": "fi", "pt-BR": "fi"},
		"χ": {"en-US": "chi", "es-ES": "ji", "pt-BR": "qui"},
		"ψ": {"en-US": "psi", "es-ES": "psi", "pt-BR": "psi"},
		"ω": {"en-US": "omega", "es-ES": "omega", "pt-BR": "omega"},
	}

	if langMap, ok := greekLetterMap[letter]; ok {
		if name, ok := langMap[lang]; ok {
			return name
		}
	}
	return letter
}

var htGreekLetters = []string{
	"α", "β", "γ", "δ", "ε", "ζ", "η", "θ", "ι", "κ", "λ", "μ",
	"ν", "ξ", "π", "ρ", "σ", "τ", "υ", "φ", "ϕ", "χ", "ψ", "ω",
}

// htRemoveParentheticalSymbolGlosses drops symbol-only glosses such as "plus
// (+)" or "greater (>)" from generated audio. The preceding word already names
// the idea, so reading the symbol repeats it. Parentheses containing letters or
// numbers, such as "(a + b)" and "(-1)", are deliberately kept.
func htRemoveParentheticalSymbolGlosses(text string) string {
	symbolGlossRegex := regexp.MustCompile(`[^\S\r\n]*\([^\S\r\n]*([^()\r\n]*?)[^\S\r\n]*\)`)
	matches := symbolGlossRegex.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}

	var builder strings.Builder
	builder.Grow(len(text))
	last := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		innerStart, innerEnd := match[2], match[3]
		if !htIsSymbolOnlyGloss(text[innerStart:innerEnd]) {
			continue
		}
		// The leading horizontal space is part of the match, so removing the
		// gloss does not leave a double space. Newlines are never consumed.
		builder.WriteString(text[last:start])
		last = end
	}
	builder.WriteString(text[last:])

	return builder.String()
}

func htIsSymbolOnlyGloss(inner string) bool {
	if inner == "" {
		return false
	}
	for _, r := range inner {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return false
		}
	}
	return true
}

// htRemoveParentheticalGreekSymbols drops the visual parentheses around a
// single Greek-letter name, and removes the name entirely when the same word
// already appears immediately before the parentheses. For example,
// "phi (ϕ)" becomes "phi" and "the angle (ϕ)" becomes "the angle phi".
func htRemoveParentheticalGreekSymbols(text string, lang string) string {
	names := make(map[string]bool)
	for _, letter := range htGreekLetters {
		names[strings.ToLower(htConvertGreekLetter(letter, lang))] = true
	}

	duplicateParenRegex := regexp.MustCompile(`(\p{L}+)\s*\(\s*(\p{L}+)\s*\)`)
	text = duplicateParenRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := duplicateParenRegex.FindStringSubmatch(match)
		if len(parts) == 3 && names[strings.ToLower(parts[2])] && strings.EqualFold(parts[1], parts[2]) {
			return parts[1]
		}
		return match
	})

	singleParenRegex := regexp.MustCompile(`\(\s*(\p{L}+)\s*\)`)
	return singleParenRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := singleParenRegex.FindStringSubmatch(match)
		if len(parts) == 2 && names[strings.ToLower(parts[1])] {
			return parts[1]
		}
		return match
	})
}

// htConvertDegrees turns a numeric degree mark into the local word for
// "degrees" (and handles Celsius/Fahrenheit suffixes). It intentionally only
// targets the degree sign (U+00B0), not the masculine ordinal (U+00BA), so
// Portuguese ordinals such as "1º" are left alone.
func htConvertDegrees(text string, lang string) string {
	lang = htArabicNumberLang(lang)
	degreeWord := "degrees"
	temperatureWords := map[string]string{
		"C": "degrees celsius",
		"F": "degrees fahrenheit",
	}
	if lang == "es-ES" {
		degreeWord = "grados"
		temperatureWords["C"] = "grados celsius"
		temperatureWords["F"] = "grados fahrenheit"
	} else if lang == "pt-BR" {
		degreeWord = "graus"
		temperatureWords["C"] = "graus celsius"
		temperatureWords["F"] = "graus fahrenheit"
	}

	temperatureRegex := regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*[°º]\s*([CcFf])\b`)
	text = temperatureRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := temperatureRegex.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		return parts[1] + " " + temperatureWords[strings.ToUpper(parts[2])]
	})

	degreeLetterRegex := regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*°\s*(\p{L})`)
	text = degreeLetterRegex.ReplaceAllString(text, "$1 "+degreeWord+" $2")

	degreeRegex := regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*°`)
	return degreeRegex.ReplaceAllString(text, "$1 "+degreeWord)
}

func htRemoveAsiaticCharacters(text string) string {
	text = strings.ReplaceAll(text, "Schyoty (счёты)", "Schyoty")
	text = strings.ReplaceAll(text, "(матрёшка)", "")

	chineseRegex := regexp.MustCompile(`[\p{Han}]+`)
	cleaned := chineseRegex.ReplaceAllString(text, "")

	emojiSymbolRegex := regexp.MustCompile(`[\x{1F000}-\x{1FAFF}\x{2600}-\x{27BF}\x{2B00}-\x{2BFF}\x{FE0F}\x{200D}]`)
	cleaned = emojiSymbolRegex.ReplaceAllString(cleaned, "")

	// Arabic script (e.g. "Banu Qasi (بنو قسي)") cannot be read by the TTS
	// voices. A parenthesized Arabic gloss is removed with the space before
	// it; other Arabic text and the bidirectional marks that accompany it
	// are removed afterwards. The Arabic blocks are listed explicitly because
	// the vowel marks (e.g. U+064E fatha) belong to the Inherited script, not
	// to \p{Arabic}.
	const arabicChars = `\p{Arabic}\x{0600}-\x{06FF}\x{0750}-\x{077F}\x{0870}-\x{08FF}\x{FB50}-\x{FDFF}\x{FE70}-\x{FEFC}\x{200E}\x{200F}\x{202A}-\x{202E}\x{2066}-\x{2069}`
	arabicGlossRegex := regexp.MustCompile(`\s*\(\s*[` + arabicChars + `\s]*[` + arabicChars + `][` + arabicChars + `\s]*\)`)
	cleaned = arabicGlossRegex.ReplaceAllString(cleaned, "")
	arabicRegex := regexp.MustCompile(`[` + arabicChars + `]+(?:[ \t]+[` + arabicChars + `]+)*`)
	cleaned = arabicRegex.ReplaceAllString(cleaned, "")

	emptyParenRegex := regexp.MustCompile(`\(\s*\)`)
	cleaned = emptyParenRegex.ReplaceAllString(cleaned, "")

	return cleaned
}

func htConvertTemperatures(text string, lang string) string {
	tempRegex := regexp.MustCompile(`(-?\d+(?:\.\d+)?)\s*º?\s*([CF])\s*\(\s*(-?\d+(?:\.\d+)?)\s*º?\s*([CF])\)`)

	tempMap := map[string]map[string]string{
		"celsius": {
			"pt-BR": "graus celsius",
			"es-ES": "grados celsius",
			"en-US": "degrees celsius",
		},
		"fahrenheit": {
			"pt-BR": "graus fahrenheit",
			"es-ES": "grados fahrenheit",
			"en-US": "degrees fahrenheit",
		},
		"negativos": {
			"pt-BR": "negativos",
			"es-ES": "negativos",
			"en-US": "negative",
		},
		"positivos": {
			"pt-BR": "positivos",
			"es-ES": "positivos",
			"en-US": "positive",
		},
		"correspond": {
			"pt-BR": "que correspondem a",
			"es-ES": "que corresponden a",
			"en-US": "which correspond to",
		},
	}

	replacement := tempRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := tempRegex.FindStringSubmatch(match)
		if len(parts) != 5 {
			return match
		}

		temp1Str := parts[1]
		unit1 := strings.ToUpper(parts[2])
		temp2Str := parts[3]

		temp1, _ := strconv.ParseFloat(temp1Str, 64)

		var unit1Name, unit2Name, negPos string
		var corrText string

		if unit1 == "C" {
			unit1Name = tempMap["celsius"][lang]
			unit2Name = tempMap["fahrenheit"][lang]
		} else {
			unit1Name = tempMap["fahrenheit"][lang]
			unit2Name = tempMap["celsius"][lang]
		}

		if temp1 < 0 {
			negPos = tempMap["negativos"][lang]
		} else {
			negPos = tempMap["positivos"][lang]
		}

		corrText = tempMap["correspond"][lang]

		absTemp1 := int(math.Abs(temp1))
		absTemp2, _ := strconv.Atoi(temp2Str)

		if lang == "pt-BR" {
			return fmt.Sprintf("%d %s %s (%s %d %s %s)", absTemp1, unit1Name, negPos, corrText, absTemp2, unit2Name, negPos)
		} else if lang == "es-ES" {
			return fmt.Sprintf("%d %s %s (%s %d %s %s)", absTemp1, unit1Name, negPos, corrText, absTemp2, unit2Name, negPos)
		} else {
			return fmt.Sprintf("%d %s %s (%s %d %s %s)", absTemp1, unit1Name, negPos, corrText, absTemp2, unit2Name, negPos)
		}
	})

	return replacement
}

// htArabicNumberOnes holds the names of the digits and of the numbers below
// thirty. Each language composes larger numbers with its own rules.
var htArabicNumberOnes = map[string][]string{
	"en-US": {"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine",
		"ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"},
	"es-ES": {"cero", "uno", "dos", "tres", "cuatro", "cinco", "seis", "siete", "ocho", "nueve",
		"diez", "once", "doce", "trece", "catorce", "quince", "dieciséis", "diecisiete", "dieciocho", "diecinueve",
		"veinte", "veintiuno", "veintidós", "veintitrés", "veinticuatro", "veinticinco", "veintiséis", "veintisiete", "veintiocho", "veintinueve"},
	"pt-BR": {"zero", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove",
		"dez", "onze", "doze", "treze", "catorze", "quinze", "dezesseis", "dezessete", "dezoito", "dezenove",
		"vinte", "vinte e um", "vinte e dois", "vinte e três", "vinte e quatro", "vinte e cinco", "vinte e seis", "vinte e sete", "vinte e oito", "vinte e nove"},
}

var htArabicNumberTens = map[string][]string{
	"en-US": {"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"},
	"es-ES": {"", "", "", "treinta", "cuarenta", "cincuenta", "sesenta", "setenta", "ochenta", "noventa"},
	"pt-BR": {"", "", "", "trinta", "quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa"},
}

var htArabicNumberHundreds = map[string][]string{
	"es-ES": {"", "ciento", "doscientos", "trescientos", "cuatrocientos", "quinientos", "seiscientos", "setecientos", "ochocientos", "novecientos"},
	"pt-BR": {"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos", "seiscentos", "setecentos", "oitocentos", "novecentos"},
}

// htArabicScale describes how each group of three digits is named. omitOne is
// set for scales that already carry the singular sense of "one" ("mil",
// "mil millones"), so the leading "um"/"uno" is not repeated.
type htArabicScale struct {
	singular string
	plural   string
	omitOne  bool
}

var htArabicScales = map[string][]htArabicScale{
	"en-US": {
		{},
		{singular: "thousand", plural: "thousand"},
		{singular: "million", plural: "million"},
		{singular: "billion", plural: "billion"},
		{singular: "trillion", plural: "trillion"},
		{singular: "quadrillion", plural: "quadrillion"},
		{singular: "quintillion", plural: "quintillion"},
	},
	"es-ES": {
		{},
		{singular: "mil", plural: "mil", omitOne: true},
		{singular: "millón", plural: "millones"},
		{singular: "mil millones", plural: "mil millones", omitOne: true},
		{singular: "billón", plural: "billones"},
		{singular: "mil billones", plural: "mil billones", omitOne: true},
		{singular: "trillón", plural: "trillones"},
	},
	"pt-BR": {
		{},
		{singular: "mil", plural: "mil", omitOne: true},
		{singular: "milhão", plural: "milhões"},
		{singular: "bilhão", plural: "bilhões"},
		{singular: "trilhão", plural: "trilhões"},
		{singular: "quatrilhão", plural: "quatrilhões"},
		{singular: "quintilhão", plural: "quintilhões"},
	},
}

func htArabicNumberLang(lang string) string {
	if lang == "es-ES" || lang == "pt-BR" {
		return lang
	}
	return "en-US"
}

// htArabicNumberDecimalWord returns the word used to read the decimal
// separator aloud.
func htArabicNumberDecimalWord(lang string) string {
	switch htArabicNumberLang(lang) {
	case "es-ES":
		return "coma"
	case "pt-BR":
		return "vírgula"
	default:
		return "point"
	}
}

// htArabicSpanishApocopate shortens the final "uno" when it is followed by a
// scale name ("veintiuno" + " mil" -> "veintiún mil").
func htArabicSpanishApocopate(words string) string {
	if words == "uno" {
		return "un"
	}
	if strings.HasSuffix(words, "veintiuno") {
		return strings.TrimSuffix(words, "veintiuno") + "veintiún"
	}
	if strings.HasSuffix(words, " uno") {
		return strings.TrimSuffix(words, " uno") + " un"
	}
	return words
}

func htArabicTripleToWords(value int, lang string) string {
	ones := htArabicNumberOnes[lang]
	tens := htArabicNumberTens[lang]

	if lang == "en-US" {
		var parts []string
		if value >= 100 {
			parts = append(parts, ones[value/100], "hundred")
			value %= 100
		}
		if value >= 20 {
			word := tens[value/10]
			if value%10 != 0 {
				word += " " + ones[value%10]
			}
			parts = append(parts, word)
		} else if value > 0 {
			parts = append(parts, ones[value])
		}
		return strings.Join(parts, " ")
	}

	if value == 100 {
		if lang == "es-ES" {
			return "cien"
		}
		return "cem"
	}

	var parts []string
	if value > 100 {
		parts = append(parts, htArabicNumberHundreds[lang][value/100])
		value %= 100
	}

	var remainder string
	if value >= 30 {
		remainder = tens[value/10]
		if value%10 != 0 {
			conjunction := " y "
			if lang == "pt-BR" {
				conjunction = " e "
			}
			remainder += conjunction + ones[value%10]
		}
	} else if value > 0 {
		remainder = ones[value]
	}

	if remainder != "" {
		if len(parts) > 0 && lang == "pt-BR" {
			parts = append(parts, "e")
		}
		parts = append(parts, remainder)
	}

	return strings.Join(parts, " ")
}

func htArabicDigitsToWords(digits string, lang string) string {
	ones := htArabicNumberOnes[htArabicNumberLang(lang)]
	var words []string
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			continue
		}
		words = append(words, ones[int(digit-'0')])
	}
	return strings.Join(words, " ")
}

func htArabicIntToWords(value uint64, lang string) string {
	lang = htArabicNumberLang(lang)
	scales := htArabicScales[lang]

	if value == 0 {
		return htArabicNumberOnes[lang][0]
	}

	var groups []int
	for value > 0 {
		groups = append(groups, int(value%1000))
		value /= 1000
	}

	if len(groups) > len(scales) {
		return ""
	}

	var parts []string
	for index := len(groups) - 1; index >= 0; index-- {
		group := groups[index]
		if group == 0 {
			continue
		}

		words := htArabicTripleToWords(group, lang)
		if index > 0 {
			scale := scales[index]
			if group == 1 && scale.omitOne {
				words = scale.singular
			} else {
				if lang == "es-ES" {
					words = htArabicSpanishApocopate(words)
				}
				name := scale.plural
				if group == 1 {
					name = scale.singular
				}
				words += " " + name
			}
		}
		parts = append(parts, words)
	}

	return strings.Join(parts, " ")
}

// htSplitArabicNumber separates the integer and decimal digits of a number.
// The decimal separator is localized: dot in English, comma in Spanish and
// Portuguese. Repeated decimal separators are read as thousands separators.
func htSplitArabicNumber(raw string, lang string) (string, string) {
	decimalSeparator := "."
	if htArabicNumberLang(lang) != "en-US" {
		decimalSeparator = ","
	}

	separators := strings.NewReplacer(".", "", ",", "")
	if strings.Count(raw, decimalSeparator) > 1 {
		return separators.Replace(raw), ""
	}

	index := strings.LastIndex(raw, decimalSeparator)
	if index < 0 {
		return separators.Replace(raw), ""
	}

	return separators.Replace(raw[:index]), raw[index+1:]
}

func htArabicNumberToWords(raw string, lang string) string {
	lang = htArabicNumberLang(lang)

	intPart, fractionPart := htSplitArabicNumber(raw, lang)
	trimmedIntPart := strings.TrimLeft(intPart, "0")

	var words string
	switch {
	case trimmedIntPart == "" && len(intPart) > 1:
		// Multi-digit all-zero identifiers (for example "000") keep every
		// digit instead of collapsing to a single "zero".
		words = htArabicDigitsToWords(intPart, lang)
	case trimmedIntPart == "":
		words = htArabicNumberOnes[lang][0]
	case len(trimmedIntPart) != len(intPart):
		// Numbers with leading zeros are identifiers, not quantities: read
		// every digit separately.
		words = htArabicDigitsToWords(intPart, lang)
	default:
		value, err := strconv.ParseUint(intPart, 10, 64)
		if err != nil {
			words = htArabicDigitsToWords(intPart, lang)
		} else {
			words = htArabicIntToWords(value, lang)
			if words == "" {
				words = htArabicDigitsToWords(intPart, lang)
			}
		}
	}

	if fractionPart != "" {
		words += " " + htArabicNumberDecimalWord(lang) + " " + htArabicDigitsToWords(fractionPart, lang)
	}

	return words
}

// htArabicIndicDigitWords holds the spoken names, transliterated into Latin
// characters, of the Arabic-Indic and Extended Arabic-Indic digits. Those
// glyphs are not readable by text-to-speech engines, so they are replaced by
// their own names instead of being kept or dropped.
var htArabicIndicDigitWords = []string{
	"sifr", "wahid", "ithnan", "thalatha", "arba'a",
	"khamsa", "sitta", "sab'a", "thamaniya", "tis'a",
}

// htConvertArabicIndicDigits replaces every Arabic numeral glyph with the
// Latin transliteration of its Arabic name.
func htConvertArabicIndicDigits(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))

	previousWasDigit := false
	for _, current := range text {
		var index rune
		switch {
		case current >= '\u0660' && current <= '\u0669':
			index = current - '\u0660'
		case current >= '\u06F0' && current <= '\u06F9':
			index = current - '\u06F0'
		default:
			previousWasDigit = false
			builder.WriteRune(current)
			continue
		}

		if previousWasDigit {
			builder.WriteString(" ")
		}
		builder.WriteString(htArabicIndicDigitWords[index])
		previousWasDigit = true
	}

	return builder.String()
}

var htEnglishOrdinalWords = map[string]string{
	"one": "first", "two": "second", "three": "third", "four": "fourth", "five": "fifth",
	"six": "sixth", "seven": "seventh", "eight": "eighth", "nine": "ninth", "ten": "tenth",
	"eleven": "eleventh", "twelve": "twelfth", "thirteen": "thirteenth", "fourteen": "fourteenth",
	"fifteen": "fifteenth", "sixteen": "sixteenth", "seventeen": "seventeenth", "eighteen": "eighteenth",
	"nineteen": "nineteenth", "twenty": "twentieth", "thirty": "thirtieth", "forty": "fortieth",
	"fifty": "fiftieth", "sixty": "sixtieth", "seventy": "seventieth", "eighty": "eightieth",
	"ninety": "ninetieth", "hundred": "hundredth", "thousand": "thousandth", "million": "millionth",
	"billion": "billionth", "trillion": "trillionth", "quadrillion": "quadrillionth", "quintillion": "quintillionth",
}

// htEnglishOrdinalToWords converts the ordinal suffix of an English numeral
// ("21st", "19th") into its spoken form ("twenty first", "nineteenth").
func htEnglishOrdinalToWords(number string) string {
	words := strings.Split(htArabicNumberToWords(number, "en-US"), " ")
	last := words[len(words)-1]
	if ordinal, ok := htEnglishOrdinalWords[last]; ok {
		words[len(words)-1] = ordinal
	}
	return strings.Join(words, " ")
}

// htNormalizeSpokenNumber lowercases a number phrase and unifies the
// separators used in written numbers, so "twenty-one" and "twenty one" compare
// equal.
func htNormalizeSpokenNumber(text string) string {
	text = strings.ToLower(text)
	text = strings.ReplaceAll(text, "-", " ")
	return strings.Join(strings.Fields(text), " ")
}

// htSpokenNumberComparisonText normalizes a written number phrase for
// comparison with the words produced by the number conversion. English
// cardinals may be written with an optional "and" ("one hundred and five")
// that the conversion omits ("one hundred five").
func htSpokenNumberComparisonText(text, lang string) string {
	text = htNormalizeSpokenNumber(text)
	if htArabicNumberLang(lang) == "en-US" {
		text = strings.Join(strings.Fields(strings.ReplaceAll(text, " and ", " ")), " ")
	}
	return text
}

// htSpokenNumberWordSet lists the words that can belong to a written number
// in the given language. It is used to find the complete trailing number
// phrase before a numeric gloss instead of matching a suffix such as "one"
// inside "twenty-one".
func htSpokenNumberWordSet(lang string) map[string]bool {
	lang = htArabicNumberLang(lang)
	words := make(map[string]bool)
	add := func(value string) {
		for _, word := range strings.Fields(value) {
			words[word] = true
		}
	}

	for _, group := range [][]string{
		htArabicNumberOnes[lang],
		htArabicNumberTens[lang],
		htArabicNumberHundreds[lang],
	} {
		for _, value := range group {
			add(value)
		}
	}
	for _, scale := range htArabicScales[lang] {
		add(scale.singular)
		add(scale.plural)
	}
	add(htArabicNumberDecimalWord(lang))
	if lang == "en-US" {
		add("hundred")
	}
	if lang == "es-ES" {
		add("un")
		add("veintiún")
	}

	return words
}

func htSpokenNumberConnector(lang string) string {
	switch htArabicNumberLang(lang) {
	case "es-ES":
		return "y"
	case "pt-BR":
		return "e"
	default:
		return "and"
	}
}

// htTrailingSpokenNumber returns the complete number phrase at the end of
// prefix. A leading connector is dropped so a phrase after an earlier gloss
// ("... (21) and one hundred (100)") still compares against "one hundred",
// while "twenty-one (1)" and "treinta y uno (1)" remain mismatches.
func htTrailingSpokenNumber(prefix, lang string) string {
	tokens := strings.Fields(htNormalizeSpokenNumber(prefix))
	numberWords := htSpokenNumberWordSet(lang)
	connector := htSpokenNumberConnector(lang)

	start := len(tokens)
	for start > 0 {
		token := tokens[start-1]
		if numberWords[token] || token == connector {
			start--
			continue
		}
		break
	}

	trailing := tokens[start:]
	for len(trailing) > 0 && trailing[0] == connector {
		trailing = trailing[1:]
	}

	return htSpokenNumberComparisonText(strings.Join(trailing, " "), lang)
}

// htRemoveRedundantNumberParentheses drops the numeric gloss that follows a
// spelled-out number ("one (1)", "dos (2)", "vinte e um (21)"). The gloss is a
// visual aid only: audio files should say the number once. The written number
// is matched against the spoken form produced for the same language, so an
// unrelated parenthetical such as "Table (1)" is kept.
func htRemoveRedundantNumberParentheses(text string, lang string) string {
	// The horizontal whitespace before "(" is part of the match so removing
	// the gloss does not leave a double space ("one ."). Newlines are kept to
	// avoid joining separate lines of the audio file.
	numberGlossRegex := regexp.MustCompile(`[^\S\r\n]*\(\s*([0-9]+(?:[.,][0-9]+)*)\s*\)`)
	matches := numberGlossRegex.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}

	var builder strings.Builder
	builder.Grow(len(text))
	last := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		tokenStart, tokenEnd := match[2], match[3]
		written := htTrailingSpokenNumber(text[last:start], lang)
		spoken := htNormalizeSpokenNumber(htArabicNumberTokenToWords(text[tokenStart:tokenEnd], lang))

		redundant := written == spoken
		if !redundant && lang == "es-ES" {
			apocopated := htNormalizeSpokenNumber(htArabicSpanishApocopate(spoken))
			redundant = written == apocopated
		}

		if redundant {
			// Write everything before the gloss, skipping the parenthesis.
			builder.WriteString(text[last:start])
		} else {
			builder.WriteString(text[last:end])
		}
		last = end
	}
	builder.WriteString(text[last:])

	return builder.String()
}

// htConvertArabicNumbersToWords rewrites Arabic numerals as their spoken names
// in Latin characters. Text-to-speech engines do not read bare digits reliably,
// so the audio pipeline converts them before writing the text file instead of
// dropping them.
func htConvertArabicNumbersToWords(text string, lang string) string {
	text = htConvertArabicIndicDigits(text)

	if htArabicNumberLang(lang) == "en-US" {
		ordinalRegex := regexp.MustCompile(`(?i)\b(\d+)(st|nd|rd|th)\b`)
		text = ordinalRegex.ReplaceAllStringFunc(text, func(match string) string {
			parts := ordinalRegex.FindStringSubmatch(match)
			return htEnglishOrdinalToWords(parts[1])
		})
	}

	// Match a maximal number token, then validate its separators in
	// htArabicNumberTokenToWords: a separator is a thousands separator only
	// when it forms complete groups of three digits.
	numberRegex := regexp.MustCompile(`\d+(?:[.,]\d+)*`)
	return numberRegex.ReplaceAllStringFunc(text, func(match string) string {
		return htArabicNumberTokenToWords(match, lang)
	})
}

// htArabicNumberTokenToWords converts one numeric token, treating a separator
// as a thousands separator only when it follows valid 3-digit grouping.
// Invalid tokens such as "1,2,3" are read as separate values.
func htArabicNumberTokenToWords(token string, lang string) string {
	lang = htArabicNumberLang(lang)
	decimalSeparator := "."
	thousandsSeparator := ","
	if lang != "en-US" {
		decimalSeparator = ","
		thousandsSeparator = "."
	}

	// More than one decimal separator cannot be one decimal number.
	if strings.Count(token, decimalSeparator) > 1 {
		return htArabicNumberGroupsToWords(token, lang)
	}

	if strings.Contains(token, thousandsSeparator) {
		intPart := token
		if index := strings.LastIndex(token, decimalSeparator); index >= 0 {
			intPart = token[:index]
		}
		groups := strings.Split(intPart, thousandsSeparator)
		validGrouping := len(groups) > 1
		for i, group := range groups {
			if i == 0 {
				if len(group) < 1 || len(group) > 3 {
					validGrouping = false
					break
				}
			} else if len(group) != 3 {
				validGrouping = false
				break
			}
		}
		if !validGrouping {
			return htArabicNumberGroupsToWords(token, lang)
		}
	}

	return htArabicNumberToWords(token, lang)
}

// htArabicNumberGroupsToWords reads each run of digits in an invalid numeric
// token as a separate value, keeping the original separators as punctuation.
func htArabicNumberGroupsToWords(token string, lang string) string {
	groupRegex := regexp.MustCompile(`\d+`)
	return groupRegex.ReplaceAllStringFunc(token, func(group string) string {
		return htArabicNumberToWords(group, lang)
	})
}

func htRemoveSVGBlocks(text string) string {
	svgRegex := regexp.MustCompile(`(?s)<svg[^>]*>.*?</svg>`)
	return svgRegex.ReplaceAllString(text, "")
}

func htRemoveStyleBlocks(text string) string {
	styleRegex := regexp.MustCompile(`(?s)<style[^>]*>.*?</style>`)
	return styleRegex.ReplaceAllString(text, "")
}

func htRemoveHTMLTags(text string) string {
	text = htRemoveSVGBlocks(text)
	text = htRemoveStyleBlocks(text)
	// Only match actual HTML tags (an opening '<' optionally followed by '/',
	// then a tag name starting with a letter). Matching any '<...>' span would
	// swallow literal comparison symbols such as '(<)' or '0 < 1' together with
	// everything up to the next '>' in the surrounding plain text.
	htmlTagRegex := regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	return htmlTagRegex.ReplaceAllString(text, "")
}

// htHasAlphabet reports whether text contains at least one letter. Lines
// without a single letter are visual artifacts (table borders, bare numbers,
// slide counters, stray math symbols) that cannot be understood when read
// aloud on their own.
func htHasAlphabet(text string) bool {
	for _, r := range text {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// htRemoveLinesWithoutAlphabet drops lines that contain no letters. The audio
// files are meant to contain only texts a person can read and understand, so
// values that are just punctuation, digits or symbols are not written to them.
func htRemoveLinesWithoutAlphabet(text string) string {
	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))

	for _, line := range lines {
		if strings.TrimSpace(line) == "" || htHasAlphabet(line) {
			kept = append(kept, line)
		}
	}

	return strings.Join(kept, "\n")
}

func htAdjustTrailingDots(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	var prevWasEmpty bool

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "." {
			continue
		}

		dotRegex := regexp.MustCompile(`\.{2,}$`)
		if dotRegex.MatchString(line) {
			line = dotRegex.ReplaceAllString(line, ".")
		}

		if trimmed == "" {
			if !prevWasEmpty {
				result = append(result, line)
			}
			prevWasEmpty = true
		} else {
			result = append(result, line)
			prevWasEmpty = false
		}
	}

	return strings.Join(result, "\n")
}

func htConvertTextsToAudio() {
	linesMap = make(map[string]int)
	htConvertOverallTextToAudio()
	htFamiliesToAudio()
	htIndexesToAudio()
	htConvertSMGameToAudio()
}

// htRemoveMarkdownHighlightMarkers removes the "==" / "===" delimiters used by
// markdown highlight extensions. They are emphasis markers on the website and
// a text-to-speech engine would otherwise read them as "equals equals".
func htRemoveMarkdownHighlightMarkers(text string) string {
	highlightRegex := regexp.MustCompile(`={2,}`)
	return highlightRegex.ReplaceAllString(text, "")
}

// htBuildSMGameAudioText converts the text entries of a smartphone screen into
// plain text. Smartphone content uses both HTML and Markdown, so each entry is
// converted through the same pipeline used by the class audio generator: the
// markup is rendered and then reduced to its readable text (citations, dates
// and entities included). Only text the reader can understand is written.
func htBuildSMGameAudioText(textBlocks []HTText, lang string) string {
	var audioBuilder strings.Builder

	for i := range textBlocks {
		textBlock := textBlocks[i]
		if textBlock.Text == "" {
			continue
		}

		// Keep the previous smartphone behavior: imgdesc is accessibility
		// metadata that was not part of the generated smartphone audio.
		textBlock.ImgDesc = ""
		if textBlock.Format == "" {
			textBlock.Format = "markdown"
		}

		cleanText := htTextToHumanText(&textBlock, lang, false)
		cleanText = htRemoveMarkdownHighlightMarkers(cleanText)
		cleanText = htRemoveAsiaticCharacters(cleanText)
		cleanText = strings.TrimSpace(cleanText)

		if len(cleanText) > 0 {
			audioBuilder.WriteString(cleanText)
			audioBuilder.WriteString("\n")
		}
	}

	return audioBuilder.String()
}

func htConvertSMGameToAudio() {
	for _, lang := range htLangPaths {
		smGameDirs := []string{
			fmt.Sprintf("%slang/%s/smGame", CFG.SrcPath, lang),
			fmt.Sprintf("%scommon/src/smartphone/%s", CFG.SrcPath, lang),
		}
		for dirIdx, smGameDir := range smGameDirs {
			// Decide by position, not by searching the full path: a source
			// path that itself contains "smartphone" would otherwise make the
			// smGame directory be treated as smartphone content.
			isSmartphone := dirIdx == 1

			files, err := os.ReadDir(smGameDir)
			if err != nil {
				continue
			}

			for _, file := range files {
				if file.IsDir() {
					continue
				}

				fileName := file.Name()
				if !strings.HasSuffix(fileName, ".json") {
					continue
				}

				filePath := smGameDir + "/" + fileName
				byteValue, err := htOpenFileReadClose(filePath)
				if err != nil {
					continue
				}

				var smGame SMGameFile
				err = json.Unmarshal(byteValue, &smGame)
				if err != nil || smGame.Type != "sm_game" {
					continue
				}

				baseName := strings.TrimSuffix(fileName, ".json")
				audioWritten := false

				if isSmartphone {
					for _, block := range smGame.Content {
						audioContent := htBuildSMGameAudioText(block.Text, lang)
						if len(audioContent) == 0 {
							continue
						}

						audioContent = htAdjustAudioStringBeforeWrite(audioContent, lang)
						audioContent = htRemoveAsiaticCharacters(audioContent)

						err = htWriteAudioFile(baseName+"_"+block.ID, lang, audioContent)
						if err != nil {
							continue
						}
					}
				} else {
					var audioBuilder strings.Builder

					for _, block := range smGame.Content {
						audioBuilder.WriteString(htBuildSMGameAudioText(block.Text, lang))
					}

					audioContent := audioBuilder.String()
					if len(audioContent) == 0 {
						continue
					}

					audioContent = htAdjustAudioStringBeforeWrite(audioContent, lang)
					audioContent = htRemoveAsiaticCharacters(audioContent)

					err = htWriteAudioFile(baseName, lang, audioContent)
					if err != nil {
						continue
					}
					audioWritten = true
				}

				if !audioWritten || isSmartphone {
					continue
				}

				fileWasModified := false
				if smGameFilePath, ok := htGitModifiedMap[filePath]; ok {
					fileWasModified = smGameFilePath
				}
				if fileWasModified {
					htStampLastUpdate(&smGame.LastUpdate)
				}

				newFile, err := htWriteTmpFile(lang, &smGame)
				if err != nil {
					continue
				}
				equal, err := HTAreFilesEqual(newFile, filePath)
				if !equal && err == nil || updateDateFlag == true {
					if err := os.Rename(newFile, filePath); err != nil {
						fmt.Fprintln(os.Stderr, "ERROR renaming", newFile, "to", filePath, ":", err)
						os.Remove(newFile)
					}
				} else {
					os.Remove(newFile)
				}
			}
		}
	}
}
