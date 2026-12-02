// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	. "github.com/historytracers/common"
)

var localClassIDXUpdate bool
var additionalIndexes []string

func htWriteTemplateFile(lang string, newFile string, template *ClassTemplateFile) error {
	pathFile := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, newFile)

	fp, err := os.Create(pathFile)
	if err != nil {
		return err
	}

	e := json.NewEncoder(fp)
	e.SetEscapeHTML(false)
	e.SetIndent("", "   ")
	e.Encode(template)

	fp.Close()

	return nil
}

func htAddNewClassTemplateToDirectory(newFile string, lang string) error {
	templatePath := fmt.Sprintf("%ssrc/json/class_template.json", CFG.SrcPath)

	byteValue, err := htOpenFileReadClose(templatePath)
	if err != nil {
		return err
	}

	var localTemplateFile ClassTemplateFile
	err = json.Unmarshal(byteValue, &localTemplateFile)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	HTSetDefaultClassTemplateValues(&localTemplateFile, newFile, classTemplate)

	if len(additionalIndexes) > 0 {
		localTemplateFile.Index = append(localTemplateFile.Index, additionalIndexes...)
	}

	err = htWriteTemplateFile(lang, newFile, &localTemplateFile)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	return nil
}

func htAddNewFileToIdx(fileName string, newFile string, lang string) error {
	localClassIDXUpdate = len(newFile) > 0
	if verboseFlag && localClassIDXUpdate {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		return err
	}

	var index ClassIdx
	err = json.Unmarshal(byteValue, &index)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	if localClassIDXUpdate {
		HTAddNewClassToIdxAfter(&index, newFile, insertAfterID)
	}

	_, fileWasModified := htGitModifiedMap[fileName]
	if fileWasModified {
		index.LastUpdate[0] = HTUpdateTimestamp()
		idxName := strings.TrimSuffix(filepath.Base(fileName), ".json")
		if err := htUpdateSitemapLastmod(idxName, index.LastUpdate[0]); err != nil {
			return err
		}
	}

	tmpName, err1 := htWriteClassIndexFile(lang, &index)
	if err1 != nil {
		return err1
	}

	HTCopyFilesWithoutChanges(fileName, tmpName)
	err = os.Remove(tmpName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	return nil
}

func htOpenClassIdx(fileName string, newFile string, lang string) error {
	err := htAddNewFileToIdx(fileName, newFile, lang)
	if err != nil {
		return err
	}

	err = htAddNewClassTemplateToDirectory(newFile, lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	return nil
}

func htCreateOrTestClass(fileName string) {
	for _, dir := range htLangPaths {
		localClassIDXUpdate = false
		idxPath := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, dir, classTemplate)
		fmt.Println("Working with", idxPath)
		err := htOpenClassIdx(idxPath, fileName, dir)
		if err != nil {
			panic(err)
		}
	}
	htAddToAdditionalIndexes(fileName)
	htAddNewJSToDirectory(fileName)
	htAddNewSourceToDirectory(fileName)
}

func htAddToAdditionalIndexes(fileName string) {
	for _, idxName := range additionalIndexes {
		for _, dir := range htLangPaths {
			localClassIDXUpdate = false
			idxPath := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, dir, idxName)
			fmt.Println("Working with", idxPath)
			err := htAddNewFileToIdx(idxPath, fileName, dir)
			if err != nil {
				panic(err)
			}
		}
	}
}

func htRewriteClassFileTemplate() {
	var cf ClassTemplateFile
	fileName := fmt.Sprintf("%ssrc/json/class_template.json", CFG.SrcPath)
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		panic(err)
	}

	err = json.Unmarshal(byteValue, &cf)
	if err != nil {
		htCommonJSONError(byteValue, err)
		panic(err)
	}

	newFile, err := htWriteTmpFile(htLangPaths[0], &cf)
	if err != nil {
		panic(err)
	}
	HTCopyFilesWithoutChanges(fileName, newFile)
	err = os.Remove(newFile)
	if err != nil {
		panic(err)
	}
}

func htCreateNewClass() {
	id := uuid.New()
	strID := id.String()

	htRewriteClassFileTemplate()
	htRewriteSourceFileTemplate()

	htCreateOrTestClass(strID)
	htUpdateFeedInAllLangs("class_content", strID, classTemplate)
	fmt.Printf("Class %s created for %s classTemplate\n", strID, classTemplate)
}

func htValidateClassFormats() {
	for i := 0; i < len(indexFiles); i++ {
		classTemplate = indexFiles[i]
	}
}
