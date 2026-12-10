// SPDX-License-Identifier: GPL-3.0-or-later

package gedcom

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestAgainstGrampsReference compares the conversion of every CSV file in the
// repository csv/ directory with GEDCOM files exported by Gramps for the same
// CSV files. It runs only when HT_GEDCOM_REFERENCE_DIR names a directory
// containing those files (<name>.ged for csv/<name>.csv), e.g. generated with
//
//	gramps --yes --quiet --import csv/<name>.csv --format csv \
//	       --export <dir>/<name>.ged --options format=gedcom
//
// Lines that legitimately differ are ignored: the header up to COPR (producer
// and export time), CHAN timestamps and the time inside the note created for
// missing places.
func TestAgainstGrampsReference(t *testing.T) {
	refDir := os.Getenv("HT_GEDCOM_REFERENCE_DIR")
	if refDir == "" {
		t.Skip("HT_GEDCOM_REFERENCE_DIR is not set")
	}
	csvFiles, err := filepath.Glob(filepath.Join("..", "..", "..", "csv", "*.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(csvFiles) == 0 {
		t.Fatal("no CSV files found")
	}
	compared := 0
	for _, csvPath := range csvFiles {
		name := strings.TrimSuffix(filepath.Base(csvPath), ".csv")
		refPath := filepath.Join(refDir, name+".ged")
		want, err := os.ReadFile(refPath)
		if err != nil {
			t.Logf("skipping %s: no reference file", name)
			continue
		}
		in, err := os.ReadFile(csvPath)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		opts := Options{FileName: "/gedcom/" + name + ".ged", Timestamp: time.Unix(0, 0).UTC()}
		if err := Convert(bytes.NewReader(in), &out, opts); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got := normalizeForComparison(out.String())
		exp := normalizeForComparison(string(want))
		if got != exp {
			gl, el := strings.Split(got, "\n"), strings.Split(exp, "\n")
			for i := 0; i < len(gl) || i < len(el); i++ {
				var g, e string
				if i < len(gl) {
					g = gl[i]
				}
				if i < len(el) {
					e = el[i]
				}
				if g != e {
					t.Errorf("%s: first difference at normalized line %d:\n got: %q\nwant: %q", name, i+1, g, e)
					break
				}
			}
			continue
		}
		compared++
	}
	if compared == 0 && !t.Failed() {
		t.Fatalf("no CSV file was compared: %s has no reference for the files in csv/", refDir)
	}
	t.Logf("%d files identical to the Gramps reference", compared)
}

func normalizeForComparison(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	var out []string
	inHeader := true
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if inHeader {
			if l == "1 GEDC" {
				inHeader = false
				out = append(out, l)
			}
			continue
		}
		if l == "1 CHAN" {
			for i+1 < len(lines) && (strings.HasPrefix(lines[i+1], "2 DATE") || strings.HasPrefix(lines[i+1], "3 TIME")) {
				i++
			}
			continue
		}
		if strings.HasPrefix(l, "0 @N") && strings.Contains(l, " NOTE Objects referenced by this note") {
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "1 CONC") {
				i++
			}
			out = append(out, strings.SplitN(l, " NOTE ", 2)[0]+" NOTE <missing objects note>")
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}
