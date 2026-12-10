// SPDX-License-Identifier: GPL-3.0-or-later

// Conversion of the generated CSV files to GEDCOM. The CSV files are written by
// htUpdateAllFamilies; Gramps converts them through
// scripts/python/csv_to_gedcom.py. Only CSV files whose content changed in the
// run are converted, because Gramps stamps the export time in the GEDCOM
// header and converting unchanged files would modify them without reason.

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

// htPythonInterpreter returns the first Python 3 interpreter found in PATH.
func htPythonInterpreter() (string, error) {
	for _, name := range []string{"python3", "python"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("python was not found in PATH; it is required to run %s", htCSVToGEDCOMScript)
}

// htConvertCSVToGEDCOM converts the given CSV files (names inside csv/) to
// GEDCOM files inside gedcom/.
func htConvertCSVToGEDCOM(names []string) error {
	if len(names) == 0 {
		fmt.Println("GEDCOM: no CSV file changed, nothing to convert.")
		return nil
	}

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
