// SPDX-License-Identifier: GPL-3.0-or-later

// Conversion of the generated CSV files to GEDCOM. The CSV files are written by
// htUpdateAllFamilies. By default they are converted by the built-in converter
// (package historytracers/gedcom); with -gramps, Gramps converts them through
// scripts/python/csv_to_gedcom.py. Only CSV files whose content changed in the
// run are converted (plus those whose GEDCOM file is missing, or all of them
// with -gedcom-force or -timestamp), so GEDCOM files of unchanged families are
// not touched. When a conversion fails, its CSV file is restored to the
// previous content so that the next run tries again.

package main

import (
	"bytes"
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

// htSnapshotCSV returns the content of every .csv file in dir, keyed by file
// name. The content is kept so that the CSV of a failed conversion can be
// restored, which makes the next run retry it.
func htSnapshotCSV(dir string) (map[string][]byte, error) {
	snapshot := make(map[string][]byte)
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
		snapshot[entry.Name()] = data
	}
	return snapshot, nil
}

// htChangedCSV returns, sorted, the names present in after that are new or
// have different content than in before.
func htChangedCSV(before, after map[string][]byte) []string {
	var changed []string
	for name, data := range after {
		if old, ok := before[name]; !ok || !bytes.Equal(old, data) {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	return changed
}

// htGEDCOMName returns the GEDCOM file name for a CSV file name.
func htGEDCOMName(csvName string) string {
	return strings.TrimSuffix(csvName, filepath.Ext(csvName)) + ".ged"
}

// htGEDCOMWorklist returns, sorted, the CSV files that must be converted: all
// of them when force is set, otherwise the ones that changed in this run and
// the ones whose GEDCOM file in gedDir does not exist.
func htGEDCOMWorklist(before, after map[string][]byte, gedDir string, force bool) []string {
	var names []string
	changed := make(map[string]bool)
	for _, name := range htChangedCSV(before, after) {
		changed[name] = true
	}
	for name := range after {
		if force || changed[name] {
			names = append(names, name)
			continue
		}
		if _, err := os.Stat(filepath.Join(gedDir, htGEDCOMName(name))); os.IsNotExist(err) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// htRestoreCSV puts back the previous content of the CSV files whose
// conversion failed, so the next run detects them as changed and converts
// them again. A CSV file that did not exist before is kept: its missing GEDCOM
// file already makes the next run convert it.
func htRestoreCSV(csvDir string, names []string, before map[string][]byte) error {
	for _, name := range names {
		old, ok := before[name]
		if !ok {
			continue
		}
		if err := os.WriteFile(filepath.Join(csvDir, name), old, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// htConvertCSVToGEDCOM converts the given CSV files (names inside csv/) to
// GEDCOM files inside gedcom/, with Gramps when useGramps is set and with the
// built-in converter otherwise. It returns the names whose conversion failed.
func htConvertCSVToGEDCOM(names []string, useGramps bool) ([]string, error) {
	if len(names) == 0 {
		fmt.Println("GEDCOM: no CSV file changed, nothing to convert.")
		return nil, nil
	}
	if useGramps {
		return htConvertCSVToGEDCOMWithGramps(names)
	}
	return htConvertCSVToGEDCOMBuiltIn(names, time.Now().UTC())
}

// htGEDCOMTimestamp returns the last_update of the JSON file that produced the
// CSV file <uuid>_<lang>.csv (lang/<lang>/<uuid>.json), or the zero time when
// it is unknown. It is the same timestamp csv_to_gedcom.py writes to CHAN.
// The aggregate families_<lang>.csv joins records from every family file, so
// the last_update of the families index does not date its records: it gets
// the zero time and its CHAN records are omitted.
func htGEDCOMTimestamp(csvName string) time.Time {
	stem := strings.TrimSuffix(csvName, filepath.Ext(csvName))
	idx := strings.LastIndex(stem, "_")
	if idx < 0 {
		return time.Time{}
	}
	id, lang := stem[:idx], stem[idx+1:]
	if id == "families" {
		return time.Time{}
	}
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

// htConvertCSVToGEDCOMBuiltIn converts the CSV files with package gedcom. A
// failed file does not stop the others; the failed names are returned.
func htConvertCSVToGEDCOMBuiltIn(names []string, exportTime time.Time) ([]string, error) {
	fmt.Printf("GEDCOM: converting %d CSV file(s) with the built-in converter.\n", len(names))
	var failed []string
	for _, name := range names {
		gedName := htGEDCOMName(name)
		csvPath := filepath.Join(CFG.SrcPath, "csv", name)
		gedPath := filepath.Join(CFG.SrcPath, "gedcom", gedName)
		opts := gedcom.Options{
			FileName:   "/gedcom/" + gedName,
			Timestamp:  htGEDCOMTimestamp(name),
			ExportTime: exportTime,
		}
		if err := gedcom.ConvertFile(csvPath, gedPath, opts); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR GEDCOM conversion failed:", err)
			failed = append(failed, name)
			continue
		}
		if verboseFlag {
			fmt.Println("GEDCOM: wrote", gedPath)
		}
	}
	if len(failed) > 0 {
		return failed, fmt.Errorf("GEDCOM conversion failed for %d file(s): %s", len(failed), strings.Join(failed, ", "))
	}
	return nil, nil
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
// scripts/python/csv_to_gedcom.py. A file counts as converted only when its
// GEDCOM file was rewritten: the script keeps the previous file on failure,
// and Gramps always writes the export time in the header.
func htConvertCSVToGEDCOMWithGramps(names []string) ([]string, error) {
	python, err := htPythonInterpreter()
	if err != nil {
		return names, err
	}

	gedDir := filepath.Join(CFG.SrcPath, "gedcom")
	previous := make(map[string][]byte)
	args := []string{htCSVToGEDCOMScript}
	for _, name := range names {
		args = append(args, filepath.ToSlash(filepath.Join("csv", name)))
		if data, err := os.ReadFile(filepath.Join(gedDir, htGEDCOMName(name))); err == nil {
			previous[name] = data
		}
	}

	fmt.Printf("GEDCOM: converting %d CSV file(s) with Gramps.\n", len(names))
	cmd := exec.Command(python, args...)
	cmd.Dir = CFG.SrcPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	runErr := cmd.Run()

	var failed []string
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(gedDir, htGEDCOMName(name)))
		old, existed := previous[name]
		if err != nil || len(data) == 0 || (existed && bytes.Equal(old, data)) {
			failed = append(failed, name)
		}
	}
	if len(failed) > 0 || runErr != nil {
		return failed, fmt.Errorf("GEDCOM conversion failed (%s) for %d file(s): %s", htCSVToGEDCOMScript, len(failed), strings.Join(failed, ", "))
	}
	return nil, nil
}
