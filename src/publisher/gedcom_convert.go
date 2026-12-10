// SPDX-License-Identifier: GPL-3.0-or-later

// Conversion of the generated CSV files to GEDCOM. The CSV files are written by
// htUpdateAllFamilies. By default they are converted by the built-in converter
// (package historytracers/gedcom); with -gramps, Gramps converts them through
// scripts/python/csv_to_gedcom.py. Only CSV files whose content changed in the
// run are converted, so GEDCOM files of unchanged families are not touched.

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"historytracers/gedcom"
)

const htCSVToGEDCOMScript = "scripts/python/csv_to_gedcom.py"

// htSnapshotCSV returns the SHA-256 of every .csv file in dir, keyed by file name.
func htSnapshotCSV(dir string) (map[string][sha256.Size]byte, error) {
	snapshot := make(map[string][sha256.Size]byte)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return snapshot, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".csv" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		snapshot[entry.Name()] = sha256.Sum256(data)
	}
	return snapshot, nil
}

// htChangedCSV returns, sorted, the names present in after that are new or
// have different content than in before.
func htChangedCSV(before, after map[string][sha256.Size]byte) []string {
	var changed []string
	for name, sum := range after {
		if old, ok := before[name]; !ok || old != sum {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	return changed
}

// htConvertCSVToGEDCOM converts the given CSV files (names inside csv/) to
// GEDCOM files inside gedcom/, with Gramps when useGramps is set and with the
// built-in converter otherwise.
func htConvertCSVToGEDCOM(names []string, useGramps bool) error {
	if len(names) == 0 {
		fmt.Println("GEDCOM: no CSV file changed, nothing to convert.")
		return nil
	}
	if useGramps {
		return htConvertCSVToGEDCOMWithGramps(names)
	}
	return htConvertCSVToGEDCOMBuiltIn(names)
}

// htGEDCOMTimestamp returns the last_update of the JSON file that produced the
// CSV file <uuid>_<lang>.csv (lang/<lang>/<uuid>.json), or the zero time when
// it is unknown. It is the same timestamp csv_to_gedcom.py writes to CHAN.
func htGEDCOMTimestamp(csvName string) time.Time {
	stem := strings.TrimSuffix(csvName, filepath.Ext(csvName))
	idx := strings.LastIndex(stem, "_")
	if idx < 0 {
		return time.Time{}
	}
	id, lang := stem[:idx], stem[idx+1:]
	data, err := os.ReadFile(filepath.Join(CFG.SrcPath, "lang", lang, id+".json"))
	if err != nil {
		return time.Time{}
	}
	var content struct {
		LastUpdate json.RawMessage `json:"last_update"`
	}
	if err := json.Unmarshal(data, &content); err != nil || len(content.LastUpdate) == 0 {
		return time.Time{}
	}
	var value interface{}
	if err := json.Unmarshal(content.LastUpdate, &value); err != nil {
		return time.Time{}
	}
	if list, ok := value.([]interface{}); ok {
		if len(list) == 0 {
			return time.Time{}
		}
		value = list[0]
	}
	var seconds int64
	switch v := value.(type) {
	case string:
		seconds, err = strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	case float64:
		seconds = int64(v)
	default:
		return time.Time{}
	}
	if err != nil || seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

// htConvertCSVToGEDCOMBuiltIn converts the CSV files with package gedcom.
func htConvertCSVToGEDCOMBuiltIn(names []string) error {
	fmt.Printf("GEDCOM: converting %d changed CSV file(s) with the built-in converter.\n", len(names))
	for _, name := range names {
		gedName := strings.TrimSuffix(name, filepath.Ext(name)) + ".ged"
		csvPath := filepath.Join(CFG.SrcPath, "csv", name)
		gedPath := filepath.Join(CFG.SrcPath, "gedcom", gedName)
		opts := gedcom.Options{
			FileName:  "/gedcom/" + gedName,
			Timestamp: htGEDCOMTimestamp(name),
		}
		if err := gedcom.ConvertFile(csvPath, gedPath, opts); err != nil {
			return fmt.Errorf("GEDCOM conversion failed: %w", err)
		}
		if verboseFlag {
			fmt.Println("GEDCOM: wrote", gedPath)
		}
	}
	return nil
}

// htPythonInterpreter returns the first Python 3 interpreter found in PATH.
func htPythonInterpreter() (string, error) {
	for _, name := range []string{"python3", "python"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("python was not found in PATH; it is required to run %s", htCSVToGEDCOMScript)
}

// htConvertCSVToGEDCOMWithGramps converts the CSV files with Gramps through
// scripts/python/csv_to_gedcom.py.
func htConvertCSVToGEDCOMWithGramps(names []string) error {
	python, err := htPythonInterpreter()
	if err != nil {
		return err
	}

	args := []string{htCSVToGEDCOMScript}
	for _, name := range names {
		args = append(args, filepath.ToSlash(filepath.Join("csv", name)))
	}

	fmt.Printf("GEDCOM: converting %d changed CSV file(s) with Gramps.\n", len(names))
	cmd := exec.Command(python, args...)
	cmd.Dir = CFG.SrcPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("GEDCOM conversion failed (%s): %w", htCSVToGEDCOMScript, err)
	}
	return nil
}
