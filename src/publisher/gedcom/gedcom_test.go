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

const sampleCSV = `,,,,,,,,
place,title,name,type,latitude,longitude,code,enclosed_by,date
[Lcity],Tudela,Tudela,City,,,,789,
[Lold],Old,Old,City,,,,999,[Lcity]
,,,,,,,,,,,,,,,,,,,,,
person,firstname,surname,callname,prefix,suffix,title,gender,source,note,birthdate,birthplace,birthplaceid,birthsource,baptismdate,baptismplace,baptismplaceid,baptismsouce,deathdate,deathplace,deathplaceid,deathsource
[Pdad],Musa,,,,,,male,"Source A, a title that is long enough to be split in more than one GEDCOM line",According to Primary Sources.,,,,,,,,,"Sep 26, 862",,[Lcity],Source B
[Pmom],Unknown,,,,,,,,,,,,,,,,,,,,
[Pkid],Lubb,Banu Qasi,,,,,,"Source A, a title that is long enough to be split in more than one GEDCOM line",No primary source was found to confirm this.,26 de Sep de 862,,[Lold],,,,,,,,,
,,,,,,,
marriage," parent1"," parent2"," date"," place"," placeID"," source"," note"
[Fone]," [Pdad]"," [Pmom]",,,,Source B,According to Primary Sources.
[Ftwo]," [Pkid]",,,,,,Only a note
,,,,
family," child"," source"," note"," gender"
[Fone]," [Pkid]",Source C,mail@example.org,
`

const sampleGEDCOM = `0 HEAD
1 SOUR HistoryTracers
2 VERS 1.0
2 NAME History Tracers
1 DATE 2 JAN 2026
2 TIME 03:04:05
1 SUBM @SUBM@
1 FILE /gedcom/sample.ged
1 COPR Copyright (c) 2026 .
1 GEDC
2 VERS 5.5.1
2 FORM LINEAGE-LINKED
1 CHAR UTF-8
1 LANG English
0 @SUBM@ SUBM
1 NAME
0 @Pdad@ INDI
1 NAME Musa //
2 TYPE birth
2 GIVN Musa
1 SEX M
1 DEAT
2 DATE 26 SEP 862
2 PLAC Tudela, Unknown
2 ADDR
3 CITY Tudela
2 SOUR @S0000@
1 FAMS @Fone@
1 SOUR @S0001@
1 NOTE @N0000@
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @Pkid@ INDI
1 NAME Lubb /Banu Qasi/
2 TYPE birth
2 GIVN Lubb
2 SURN Banu Qasi
1 SEX M
1 BIRT
2 DATE 26 de Sep de 862
2 PLAC Old
2 ADDR
3 CITY Old
1 FAMC @Fone@
2 PEDI birth
1 FAMS @Ftwo@
1 SOUR @S0001@
1 SOUR @S0002@
1 NOTE @N0001@
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @Pmom@ INDI
1 NAME Unknown //
2 TYPE birth
2 GIVN Unknown
1 SEX F
1 FAMS @Fone@
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @Fone@ FAM
1 HUSB @Pdad@
1 WIFE @Pmom@
1 MARR
2 NOTE @N0002@
2 SOUR @S0000@
1 CHIL @Pkid@
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @Ftwo@ FAM
1 HUSB @Pkid@
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @S0000@ SOUR
1 TITL Source B
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @S0001@ SOUR
1 TITL Source A, a title that is long enough to be split in more than one GEDCO
2 CONC M line
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @S0002@ SOUR
1 TITL Source C
1 CHAN
2 DATE 2 JAN 2026
3 TIME 03:04:05
0 @N0000@ NOTE According to Primary Sources.
0 @N0001@ NOTE No primary source was found to confirm this.
1 CONT mail@@example.org
0 @N0002@ NOTE According to Primary Sources.
0 @N0003@ NOTE Objects referenced by this note were missing in a file imported o
1 CONC n 01/02/2026 03:04:05 AM.
0 TRLR
`

func TestConvertSample(t *testing.T) {
	var out bytes.Buffer
	opts := Options{FileName: "/gedcom/sample.ged", Timestamp: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if err := Convert(strings.NewReader(sampleCSV), &out, opts); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != sampleGEDCOM {
		gl, wl := strings.Split(got, "\n"), strings.Split(sampleGEDCOM, "\n")
		for i := 0; i < len(gl) || i < len(wl); i++ {
			var g, w string
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Fatalf("line %d:\n got: %q\nwant: %q\n\nfull output:\n%s", i+1, g, w, got)
			}
		}
	}
}

func TestConvertExportTime(t *testing.T) {
	var out bytes.Buffer
	opts := Options{
		FileName:   "/gedcom/sample.ged",
		Timestamp:  time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ExportTime: time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC),
	}
	if err := Convert(strings.NewReader(sampleCSV), &out, opts); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "1 DATE 10 DEC 2026\n2 TIME 18:00:00\n") {
		t.Error("HEAD.DATE does not use ExportTime")
	}
	if !strings.Contains(got, "1 CHAN\n2 DATE 2 JAN 2026\n3 TIME 03:04:05\n") {
		t.Error("CHAN does not use Timestamp")
	}
	if !strings.Contains(got, "1 COPR Copyright (c) 2026 .") {
		t.Error("COPR year does not use ExportTime")
	}
}

func TestConvertWithoutTimestampOmitsChan(t *testing.T) {
	var out bytes.Buffer
	if err := Convert(strings.NewReader(sampleCSV), &out, Options{FileName: "/gedcom/sample.ged"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "1 CHAN") {
		t.Error("CHAN written without timestamp")
	}
}

func TestConvertIsDeterministic(t *testing.T) {
	opts := Options{FileName: "/gedcom/sample.ged", Timestamp: time.Unix(1700000000, 0).UTC()}
	var a, b bytes.Buffer
	if err := Convert(strings.NewReader(sampleCSV), &a, opts); err != nil {
		t.Fatal(err)
	}
	if err := Convert(strings.NewReader(sampleCSV), &b, opts); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Error("two conversions of the same CSV differ")
	}
}

func TestConvertFile(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "sample.csv")
	gedPath := filepath.Join(dir, "sample.ged")
	if err := os.WriteFile(csvPath, []byte(sampleCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := Options{FileName: "/gedcom/sample.ged", Timestamp: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	if err := ConvertFile(csvPath, gedPath, opts); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(gedPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != sampleGEDCOM {
		t.Error("ConvertFile output differs from Convert")
	}
	if _, err := os.Stat(gedPath + ".tmp"); !os.IsNotExist(err) {
		t.Error("temporary file left behind")
	}
	if err := ConvertFile(filepath.Join(dir, "missing.csv"), gedPath, opts); err == nil {
		t.Error("expected error for a missing CSV file")
	}
}

func TestParseDate(t *testing.T) {
	cases := map[string]string{
		"924":              "924",
		"Sep 22, 904":      "22 SEP 904",
		"Apr 1, 867":       "1 APR 867",
		"22 Sep 904":       "22 SEP 904",
		"Sep 904":          "SEP 904",
		"26 de Sep de 862": "26 de Sep de 862",
		"Feb 30, 900":      "Feb 30, 900",
	}
	for in, want := range cases {
		got, ok := parseDate(in).gedcomValue()
		if !ok || got != want {
			t.Errorf("parseDate(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

// Gramps splits inside words so that no CONC line starts or ends with a space.
func TestBreakupAvoidsSpaces(t *testing.T) {
	parts := breakup([]rune("aaaa bbbb"), 5)
	want := []string{"aaa", "a bbb", "b"}
	if len(parts) != len(want) {
		t.Fatalf("breakup = %q, want %q", parts, want)
	}
	for i := range want {
		if string(parts[i]) != want[i] {
			t.Errorf("breakup = %q, want %q", parts, want)
		}
	}
}

func TestGedcomCoordinates(t *testing.T) {
	cases := [][4]string{
		{"41.65", "-0.88", "N41.65", "W0.88"},
		{"-23.5505", "-46.6333", "S23.5505", "W46.6333"},
		{"10", "20", "N10.0", "E20.0"},
		{"41.123456789", "2.5", "N41.123457", "E2.5"},
	}
	for _, c := range cases {
		la, lo, ok := gedcomCoordinates(c[0], c[1])
		if !ok || la != c[2] || lo != c[3] {
			t.Errorf("gedcomCoordinates(%s, %s) = %s, %s, %v", c[0], c[1], la, lo, ok)
		}
	}
	if _, _, ok := gedcomCoordinates("abc", "1"); ok {
		t.Error("invalid coordinates accepted")
	}
}
