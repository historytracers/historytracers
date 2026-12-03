// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func htNormalizeISOLanguage(language string) (string, error) {
	parts := strings.Split(language, "-")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid language %q: expected the aa-BB format (for example, fr-FR)", language)
	}

	code := strings.ToLower(strings.TrimSpace(parts[0]))
	region := strings.ToUpper(strings.TrimSpace(parts[1]))

	if _, ok := htISOLanguageCodes[code]; !ok {
		return "", fmt.Errorf("invalid ISO 639-1 language code %q in %q", code, language)
	}
	if _, ok := htISORegionCodes[region]; !ok {
		return "", fmt.Errorf("invalid ISO 3166-1 alpha-2 country code %q in %q", region, language)
	}

	return code + "-" + region, nil
}

func htWriteNewLanguageFile(fileName string, message string) error {
	quotedMessage, err := json.Marshal(message)
	if err != nil {
		return err
	}

	payload := fmt.Sprintf("{\n    \"nothing\" : %s\n}\n", quotedMessage)
	return os.WriteFile(fileName, []byte(payload), 0644)
}

// htCreateNewLanguage copies the names of the published English JSON files
// into a new language directory. Existing translation files are preserved.
func htCreateNewLanguage(language string, message string) error {
	language, err := htNormalizeISOLanguage(strings.TrimSpace(language))
	if err != nil {
		return err
	}

	srcDir := fmt.Sprintf("%slang/en-US", CFG.SrcPath)
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}

	dstDir := fmt.Sprintf("%slang/%s", CFG.SrcPath, language)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		dstFile := fmt.Sprintf("%s/%s", dstDir, entry.Name())
		if _, err := os.Stat(dstFile); err == nil {
			fmt.Printf("lang/%s/%s is already present.\n", language, entry.Name())
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		if err := htWriteNewLanguageFile(dstFile, message); err != nil {
			return err
		}
		if verboseFlag {
			fmt.Println("Creating file", dstFile)
		}
	}

	return nil
}
