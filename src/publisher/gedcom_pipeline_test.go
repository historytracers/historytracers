// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"historytracers/gedcom"

	. "github.com/historytracers/common"
)

const (
	pipeUUIDDad   = "a1111111-1111-4111-8111-111111111111"
	pipeUUIDMom   = "a2222222-2222-4222-8222-222222222222"
	pipeUUIDKid   = "a3333333-3333-4333-8333-333333333333"
	pipeUUIDHypo  = "a4444444-4444-4444-8444-444444444444"
	pipeUUIDOther = "a5555555-5555-4555-8555-555555555555"
)

// resetPlaceState isolates the global place maps used by the CSV generator.
func resetPlaceState(t *testing.T) {
	t.Helper()
	oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID := addrMap, addrMapLang, addrMapFile, addrByID
	oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated := htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated
	oldSourceMap := sourceMap
	t.Cleanup(func() {
		addrMap, addrMapLang, addrMapFile, addrByID = oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID
		htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated = oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated
		sourceMap = oldSourceMap
	})
	addrMap = make(map[AddrKey][]string)
	addrMapLang = make(map[AddrKey][]string)
	addrMapFile = make(map[AddrKey]bool)
	addrByID = make(map[string]AddrKey)
	htFamiliesPlaceCSV, htFamilyPlaceCSV = nil, nil
	sourceMap = map[string]HTSourceElement{}
}

func TestHTIsHypothesis(t *testing.T) {
	cases := map[string]bool{
		"theory":      false,
		"":            false,
		"hypothesis":  true,
		"hypothersis": true, // misspelling found in content files
	}
	for in, want := range cases {
		if got := htIsHypothesis(in); got != want {
			t.Errorf("htIsHypothesis(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestHTHypothesisNote(t *testing.T) {
	cases := []struct {
		lang, child, source, want string
	}{
		{"en-US", "", "", "Hypothetical relationship, not confirmed by primary sources."},
		{"en-US", "", "Book", "Hypothetical relationship, not confirmed by primary sources. Source: Book."},
		{"en-US", "Aurea", "Book", "Hypothetical child, not confirmed by primary sources: Aurea. Source: Book."},
		{"es-ES", "", "Libro", "Relación hipotética, no confirmada por fuentes primarias. Fuente: Libro."},
		{"es-ES", "Aurea", "", "Descendiente hipotético, no confirmado por fuentes primarias: Aurea."},
		{"pt-BR", "", "", "Relação hipotética, não confirmada por fontes primárias."},
		{"pt-BR", "Aurea", "Livro", "Descendente hipotético, não confirmado por fontes primárias: Aurea. Fonte: Livro."},
		{"xx-XX", "", "", "Hypothetical relationship, not confirmed by primary sources."},
	}
	for _, c := range cases {
		if got := htHypothesisNote(c.lang, c.child, c.source); got != c.want {
			t.Errorf("htHypothesisNote(%q, %q, %q) = %q, want %q", c.lang, c.child, c.source, got, c.want)
		}
	}
}

func TestHTFillAddrKeys(t *testing.T) {
	resetPlaceState(t)

	if got := htFillAddrKeys(nil); got != nil {
		t.Errorf("htFillAddrKeys(nil) = %v", got)
	}

	ev := &FamilyPersonEvent{City: "Tudela", State: "Navarra", Country: "Spain", PC: "31500"}
	city := htFillAddrKeys(ev)
	if city == nil || city[1] != "Tudela" || city[3] != "City" || city[6] != "31500" {
		t.Fatalf("city row = %v", city)
	}
	if ev.CityID == "" || ev.StateID == "" || ev.CountryID == "" {
		t.Errorf("identifiers not filled: %+v", ev)
	}
	if city[0] != "["+ev.CityID+"]" || city[7] != "["+ev.StateID+"]" {
		t.Errorf("city row = %v, want enclosed by the state [%s]", city, ev.StateID)
	}
	if len(htFamilyPlaceCSV) != 3 {
		t.Fatalf("family place rows = %d, want 3", len(htFamilyPlaceCSV))
	}
	country, state := htFamilyPlaceCSV[0], htFamilyPlaceCSV[1]
	if country[1] != "Spain" || country[7] != "" {
		t.Errorf("country row = %v, want no enclosing place", country)
	}
	if state[1] != "Navarra" || state[7] != country[0] {
		t.Errorf("state row = %v, want enclosed by %s", state, country[0])
	}
	for _, row := range htFamilyPlaceCSV {
		if row[8] != "" {
			t.Errorf("place row %v has a date; the enclosure period is unknown", row)
		}
	}

	// Only a state: it is returned and enclosed by nothing.
	onlyState := &FamilyPersonEvent{State: "Lima"}
	if got := htFillAddrKeys(onlyState); got == nil || got[1] != "Lima" || got[7] != "" {
		t.Errorf("state-only row = %v", got)
	}

	// No place at all.
	if got := htFillAddrKeys(&FamilyPersonEvent{}); got != nil {
		t.Errorf("empty event row = %v, want nil", got)
	}
}

func TestHTUpdateCSVMarriage(t *testing.T) {
	old := sourceMap
	sourceMap = map[string]HTSourceElement{}
	t.Cleanup(func() { sourceMap = old })

	history := []HTText{{Source: []HTSource{{Type: 0, UUID: testUUID3, Text: "Primary"}}}}

	out := []string{"[F1]", " [P1]", " [P2]", "", "", "", "old source", "old note"}
	htUpdateCSVMarriage(out, &FamilyPersonMarriage{Type: "hypothesis", History: history}, "en-US")
	if out[6] != "old source" || out[7] != "old note" {
		t.Errorf("hypothetical marriage changed the row: %v", out)
	}

	htUpdateCSVMarriage(out, &FamilyPersonMarriage{Type: "theory", History: history}, "en-US")
	if out[6] != "Primary" || out[7] != "According to Primary Sources." {
		t.Errorf("theory marriage did not update the row: %v", out)
	}
}

func TestHTGEDCOMName(t *testing.T) {
	cases := map[string]string{
		"9cd69f67_en-US.csv": "9cd69f67_en-US.ged",
		"families_pt-BR.csv": "families_pt-BR.ged",
		"noext":              "noext.ged",
	}
	for in, want := range cases {
		if got := htGEDCOMName(in); got != want {
			t.Errorf("htGEDCOMName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHTGEDCOMTimestamp(t *testing.T) {
	dir := useTempSource(t)
	langDir := filepath.Join(dir, "lang", "en-US")
	if err := os.MkdirAll(langDir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(langDir, name+".json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("list", `{"last_update": ["1700000000"]}`)
	write("string", `{"last_update": "1700000001"}`)
	write("number", `{"last_update": 1700000002}`)
	write("emptylist", `{"last_update": []}`)
	write("zero", `{"last_update": ["0"]}`)
	write("invalid", `{"last_update": ["abc"]}`)
	write("missing", `{}`)
	write("broken", `{`)

	cases := map[string]time.Time{
		"list_en-US.csv":      time.Unix(1700000000, 0).UTC(),
		"string_en-US.csv":    time.Unix(1700000001, 0).UTC(),
		"number_en-US.csv":    time.Unix(1700000002, 0).UTC(),
		"emptylist_en-US.csv": {},
		"zero_en-US.csv":      {},
		"invalid_en-US.csv":   {},
		"missing_en-US.csv":   {},
		"broken_en-US.csv":    {},
		"nofile_en-US.csv":    {},
		"nolang.csv":          {},
	}
	for name, want := range cases {
		if got := htGEDCOMTimestamp(name); !got.Equal(want) {
			t.Errorf("htGEDCOMTimestamp(%q) = %v, want %v", name, got, want)
		}
	}
}

const pipelineMiniCSV = `person,firstname,surname
[Pa],Musa,
`

func TestHTConvertCSVToGEDCOMBuiltIn(t *testing.T) {
	dir := useTempSource(t)
	for _, sub := range []string{"csv", "gedcom", filepath.Join("lang", "en-US")} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "csv", "ok_en-US.csv"), []byte(pipelineMiniCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lang", "en-US", "ok.json"), []byte(`{"last_update": ["1700000000"]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	export := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	failed, err := htConvertCSVToGEDCOMBuiltIn([]string{"missing_en-US.csv", "ok_en-US.csv"}, export)
	if err == nil || !reflect.DeepEqual(failed, []string{"missing_en-US.csv"}) {
		t.Fatalf("failed = %v, err = %v; want only the missing file to fail", failed, err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "gedcom", "ok_en-US.ged"))
	if err != nil {
		t.Fatalf("the conversion after a failure did not run: %v", err)
	}
	got := string(data)
	for _, want := range []string{
		"1 DATE 10 DEC 2026\n2 TIME 18:00:00\n",         // export time
		"1 FILE /gedcom/ok_en-US.ged\n",                 // public path
		"1 CHAN\n2 DATE 14 NOV 2023\n3 TIME 22:13:20\n", // last_update
		"0 @Pa@ INDI\n1 NAME Musa //\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("GEDCOM output does not contain %q:\n%s", want, got)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "gedcom", "missing_en-US.ged")); !os.IsNotExist(err) {
		t.Error("a GEDCOM file was written for a missing CSV")
	}

	if failed, err := htConvertCSVToGEDCOM([]string{"ok_en-US.csv"}, false); err != nil || len(failed) != 0 {
		t.Errorf("htConvertCSVToGEDCOM = %v, %v", failed, err)
	}
}

func TestHTPythonInterpreter(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := htPythonInterpreter(); err == nil {
		t.Error("expected an error when python is not in PATH")
	}
	if failed, err := htConvertCSVToGEDCOMWithGramps([]string{"a_en-US.csv"}); err == nil || len(failed) != 1 {
		t.Errorf("Gramps conversion without python = %v, %v; want the file reported as failed", failed, err)
	}
}

// TestHTConvertCSVToGEDCOMWithGramps replaces scripts/python/csv_to_gedcom.py
// with a fake script that rewrites one GEDCOM file, leaves another unchanged
// (as the real script does on failure) and does not create a third one.
func TestHTConvertCSVToGEDCOMWithGramps(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err := exec.LookPath("python"); err != nil {
			t.Skip("python is not available")
		}
	}
	dir := useTempSource(t)
	for _, sub := range []string{"csv", "gedcom", filepath.Join("scripts", "python")} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"converted", "unchanged", "absent"} {
		if err := os.WriteFile(filepath.Join(dir, "csv", name+"_en-US.csv"), []byte(pipelineMiniCSV), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"converted", "unchanged"} {
		if err := os.WriteFile(filepath.Join(dir, "gedcom", name+"_en-US.ged"), []byte("0 HEAD\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	script := `import sys
open("gedcom/converted_en-US.ged", "w").write("0 HEAD\n1 SOUR Gramps\n")
sys.exit(1)
`
	if err := os.WriteFile(filepath.Join(dir, htCSVToGEDCOMScript), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}

	failed, err := htConvertCSVToGEDCOMWithGramps([]string{"absent_en-US.csv", "converted_en-US.csv", "unchanged_en-US.csv"})
	if err == nil {
		t.Error("expected an error")
	}
	want := []string{"absent_en-US.csv", "unchanged_en-US.csv"}
	if !reflect.DeepEqual(failed, want) {
		t.Errorf("failed = %v, want %v", failed, want)
	}
}

// TestHTCSVToGEDCOMPipeline builds a family CSV with the generator functions,
// as htParseFamily does, converts it with the built-in converter and checks
// the final GEDCOM: places with their real hierarchy, English dates in every
// language, hypothetical marriages and children kept as family notes.
func TestHTCSVToGEDCOMPipeline(t *testing.T) {
	for _, lang := range []string{"en-US", "es-ES", "pt-BR"} {
		t.Run(lang, func(t *testing.T) {
			got := buildPipelineGEDCOM(t, lang)
			assertPipelineGEDCOM(t, lang, got)
		})
	}
}

func buildPipelineGEDCOM(t *testing.T, lang string) string {
	t.Helper()
	resetPlaceState(t)

	primary := []HTText{{Source: []HTSource{{Type: 0, UUID: testUUID3, Text: "Al-Udri"}}}}
	reference := []HTText{{Source: []HTSource{{Type: 1, UUID: testUUID3, Text: "Medieval Lands"}}}}

	places := htInitializeCSVPlace()
	people := htInitializeCSVPeople()
	marriages := htInitializeCSVMarriage()
	families := htInitializeCSVFamily()
	htFamilyPlaceCSV = nil

	dad := &FamilyPerson{
		ID: pipeUUIDDad, Name: "Musa", Sex: "male", IsReal: true, History: primary,
		Death: []FamilyPersonEvent{{
			Date: []HTDate{{DateType: "gregory", Year: "862", Month: "9", Day: "26"}},
			City: "Tudela", State: "Navarra", Country: "Spain",
		}},
	}
	people = append(people, htSetCSVPeople(dad, lang))
	people = append(people, htSetCSVBasicPerson("Unknown", pipeUUIDMom, lang, nil))
	people = append(people, htSetCSVBasicPerson("Assona", pipeUUIDOther, lang, nil))

	real := &FamilyPersonMarriage{Type: "theory", History: primary}
	realRow := htSetCSVMarriage("Freal0000-0000-0000", pipeUUIDDad, pipeUUIDMom, real, lang)
	hypo := &FamilyPersonMarriage{Type: "hypothesis", History: reference}
	hypoRow := htSetCSVMarriage("Fhypo0000-0000-0000", pipeUUIDDad, pipeUUIDOther, hypo, lang)
	marriages = append(marriages, realRow, hypoRow)
	families = append(families, htSetCSVHypotheticalMarriage(hypoRow, hypo, lang))

	kid := &FamilyPersonChild{Type: "theory", ID: pipeUUIDKid, Name: "Lubb", History: primary}
	hypoKid := &FamilyPersonChild{Type: "hypothesis", ID: pipeUUIDHypo, Name: "Aurea", History: reference}
	people = append(people, htSetCSVBasicPerson(kid.Name, kid.ID, lang, kid))
	people = append(people, htSetCSVBasicPerson(hypoKid.Name, hypoKid.ID, lang, hypoKid))
	families = append(families, htSetCSVFamily(realRow, kid, lang), htSetCSVFamily(realRow, hypoKid, lang))

	places = append(places, htFamilyPlaceCSV...)
	all := append(append(append(places, people...), marriages...), families...)

	var csvBuf bytes.Buffer
	w := csv.NewWriter(&csvBuf)
	if err := w.WriteAll(all); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts := gedcom.Options{FileName: "/gedcom/pipeline.ged", Timestamp: time.Unix(1700000000, 0).UTC()}
	if err := gedcom.Convert(&csvBuf, &out, opts); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// record returns the lines of the level-0 record whose first line starts with
// prefix.
func record(ged, prefix string) string {
	lines := strings.Split(ged, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, prefix) {
			end := i + 1
			for end < len(lines) && !strings.HasPrefix(lines[end], "0 ") {
				end++
			}
			return strings.Join(lines[i:end], "\n") + "\n"
		}
	}
	return ""
}

func assertPipelineGEDCOM(t *testing.T, lang, ged string) {
	t.Helper()
	dad := record(ged, "0 @"+htXrefGEDCOM("P", pipeUUIDDad)+"@ INDI")
	if dad == "" {
		t.Fatalf("father not exported:\n%s", ged)
	}
	// English dates are parsed in every language; the place has its real
	// hierarchy and no "Unknown" parent.
	for _, want := range []string{"1 DEAT\n2 DATE 26 SEP 862\n2 PLAC Tudela, Navarra, Spain\n", "3 CITY Tudela\n3 STAE Navarra\n3 CTRY Spain\n"} {
		if !strings.Contains(dad, want) {
			t.Errorf("father record does not contain %q:\n%s", want, dad)
		}
	}
	if strings.Contains(ged, "Unknown,") || strings.Contains(ged, ", Unknown") || strings.Contains(ged, "Objects referenced by this note") {
		t.Errorf("output has placeholder places:\n%s", ged)
	}

	// Theory marriage: MARR event with its source, theory child linked.
	realFam := record(ged, "0 @Freal0000-0000-0000@ FAM")
	if !strings.Contains(realFam, "1 MARR\n") || !strings.Contains(realFam, "1 CHIL @"+htXrefGEDCOM("P", pipeUUIDKid)+"@\n") {
		t.Errorf("theory family is missing MARR or its child:\n%s", realFam)
	}
	// The hypothetical child is not linked, the hypothesis is a family note.
	if strings.Contains(realFam, htXrefGEDCOM("P", pipeUUIDHypo)) {
		t.Errorf("hypothetical child linked to the family:\n%s", realFam)
	}
	hypoKid := record(ged, "0 @"+htXrefGEDCOM("P", pipeUUIDHypo)+"@ INDI")
	if strings.Contains(hypoKid, "FAMC") || strings.Contains(hypoKid, "PEDI") {
		t.Errorf("hypothetical child has a pedigree:\n%s", hypoKid)
	}
	kid := record(ged, "0 @"+htXrefGEDCOM("P", pipeUUIDKid)+"@ INDI")
	if !strings.Contains(kid, "1 FAMC @Freal0000-0000-0000@\n2 PEDI birth\n") {
		t.Errorf("theory child has no pedigree:\n%s", kid)
	}

	// Hypothetical marriage: no MARR event, a family note with the citation.
	hypoFam := record(ged, "0 @Fhypo0000-0000-0000@ FAM")
	if hypoFam == "" || strings.Contains(hypoFam, "MARR") || !strings.Contains(hypoFam, "1 NOTE @N") {
		t.Errorf("hypothetical family exported with MARR or without note:\n%s", hypoFam)
	}

	flat := strings.ReplaceAll(strings.ReplaceAll(ged, "\n1 CONC ", ""), "\n1 CONT ", "\n")
	wantMarriage := htHypothesisNote(lang, "", "Medieval Lands")
	wantChild := htHypothesisNote(lang, "Aurea", "Medieval Lands")
	if !strings.Contains(flat, wantMarriage) {
		t.Errorf("marriage hypothesis note %q not found:\n%s", wantMarriage, flat)
	}
	if !strings.Contains(flat, wantChild) {
		t.Errorf("child hypothesis note %q not found:\n%s", wantChild, flat)
	}
}
