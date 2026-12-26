// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"strings"
	"testing"

	. "github.com/historytracers/common"
)

func TestHTInitializeCSVHeaders(t *testing.T) {
	if got := htInitializeCSVPlace(); len(got) != 3 || len(got[2]) != 9 || got[2][0] != "place" {
		t.Errorf("place headers = %v", got)
	}
	if got := htInitializeCSVPeople(); len(got) != 3 || len(got[2]) != 22 || got[2][0] != "person" {
		t.Errorf("people headers = %v", got)
	}
	if got := htInitializeCSVMarriage(); len(got) != 3 || len(got[2]) != 8 || got[2][0] != "marriage" {
		t.Errorf("marriage headers = %v", got)
	}
	if got := htInitializeCSVFamily(); len(got) != 3 || len(got[2]) != 5 || got[2][0] != "family" {
		t.Errorf("family headers = %v", got)
	}
}

func TestHTSetCSVBasicPerson(t *testing.T) {
	got := htSetCSVBasicPerson("John Smith", testUUID1, "en-US", nil)
	if len(got) != 22 {
		t.Fatalf("basic person has %d columns, want 22", len(got))
	}
	if got[0] != "[P11111111-1111-4111]" || got[1] != "John Smith" {
		t.Errorf("basic person = %v", got)
	}
}

func TestHTFillAddrKey(t *testing.T) {
	oldAddrMap := addrMap
	oldAddrMapLang := addrMapLang
	oldFamiliesPlaceCSV := htFamiliesPlaceCSV
	oldFamilyPlaceCSV := htFamilyPlaceCSV
	oldFamilyUpdated := familyUpdated
	oldAddrMapFile := addrMapFile
	oldAddrByID := addrByID
	t.Cleanup(func() {
		addrByID = oldAddrByID
		addrMap = oldAddrMap
		addrMapLang = oldAddrMapLang
		addrMapFile = oldAddrMapFile
		htFamiliesPlaceCSV = oldFamiliesPlaceCSV
		htFamilyPlaceCSV = oldFamilyPlaceCSV
		familyUpdated = oldFamilyUpdated
	})

	addrMap = make(map[AddrKey][]string)
	addrMapLang = make(map[AddrKey][]string)
	addrMapFile = make(map[AddrKey]bool)
	addrByID = make(map[string]AddrKey)
	htFamiliesPlaceCSV = nil
	htFamilyPlaceCSV = nil
	familyUpdated = false

	extKey := ""
	got := htFillAddrKey(&extKey, "Lisbon", "City", "[LCountry]", "1000")
	if len(got) != 9 {
		t.Fatalf("address row = %v", got)
	}
	if !strings.HasPrefix(got[0], "[L") || got[1] != "Lisbon" || got[3] != "City" || got[6] != "1000" || got[7] != "[LCountry]" || got[8] != "" {
		t.Errorf("address row = %v", got)
	}
	if got[0] != "["+extKey+"]" {
		t.Errorf("external key = %q, row id = %q", extKey, got[0])
	}
	if !familyUpdated {
		t.Error("familyUpdated should be true after adding a new place")
	}
	if len(htFamiliesPlaceCSV) != 1 || len(htFamilyPlaceCSV) != 1 {
		t.Errorf("place CSV lists = %d/%d, want 1/1", len(htFamiliesPlaceCSV), len(htFamilyPlaceCSV))
	}

	secondKey := ""
	second := htFillAddrKey(&secondKey, "Lisbon", "City", "[LCountry]", "1000")
	if "["+secondKey+"]" != got[0] || len(second) != len(got) {
		t.Errorf("reused address = %v (key %q), want row id %q", second, secondKey, got[0])
	}
	if len(htFamiliesPlaceCSV) != 1 || len(htFamilyPlaceCSV) != 1 {
		t.Errorf("duplicate place was appended to CSV lists")
	}

	// Another family file of the same language must also define the place,
	// but the language aggregate already has it.
	addrMapFile = make(map[AddrKey]bool)
	otherFileKey := ""
	htFillAddrKey(&otherFileKey, "Lisbon", "City", "[LCountry]", "1000")
	if len(htFamiliesPlaceCSV) != 1 || len(htFamilyPlaceCSV) != 2 {
		t.Errorf("place CSV lists after a new file = %d/%d, want 1/2", len(htFamiliesPlaceCSV), len(htFamilyPlaceCSV))
	}

	// Another language reuses the identifier and adds the place to its
	// aggregate.
	addrMapLang = make(map[AddrKey][]string)
	addrMapFile = make(map[AddrKey]bool)
	otherLangKey := ""
	htFillAddrKey(&otherLangKey, "Lisbon", "City", "[LCountry]", "1000")
	if "["+otherLangKey+"]" != got[0] || len(htFamiliesPlaceCSV) != 2 || len(htFamilyPlaceCSV) != 3 {
		t.Errorf("place CSV lists after a new language = %d/%d (key %q), want 2/3", len(htFamiliesPlaceCSV), len(htFamilyPlaceCSV), otherLangKey)
	}

	emptyKey := ""
	if empty := htFillAddrKey(&emptyKey, "", "City", "", ""); empty != nil {
		t.Errorf("empty place = %v, want nil", empty)
	}
}

func TestHTSetCSVMarriage(t *testing.T) {
	old := sourceMap
	sourceMap = map[string]HTSourceElement{}
	t.Cleanup(func() { sourceMap = old })

	marr := &FamilyPersonMarriage{
		DateTime: FamilyPersonEvent{Date: []HTDate{{DateType: "gregory", Year: "2024", Month: "2", Day: "29"}}},
		History:  []HTText{{Source: []HTSource{{Type: 1, UUID: testUUID3, Text: "Source text"}}}},
	}
	out := htSetCSVMarriage("F123", testUUID1, testUUID2, marr, "en-US")
	if len(out) != 8 {
		t.Fatalf("marriage row = %v", out)
	}
	if out[0] != "[F123]" || !strings.HasPrefix(out[1], " [P") || !strings.HasPrefix(out[2], " [P") {
		t.Errorf("marriage ids = %v", out)
	}
	if out[3] != "Feb 29, 2024" || out[6] != "Source text" || out[7] != "No primary source was found to confirm this." {
		t.Errorf("marriage details = %v", out)
	}

	htUpdateCSVMarriage(out, marr, "en-US")
	if out[6] != "Source text" || out[7] != "No primary source was found to confirm this." {
		t.Errorf("updated marriage row = %v", out)
	}
}

func TestHTParseFamilySetLicenses(t *testing.T) {
	want := []string{"SPDX-License-Identifier: GPL-3.0-or-later", "CC BY-NC 4.0 DEED"}
	for _, license := range [][]string{nil, {"old"}, {"old", "older"}} {
		family := Family{License: license}
		htParseFamilySetLicenses(&family, "en-US")
		if strings.Join(family.License, "|") != strings.Join(want, "|") {
			t.Errorf("license %v -> %v, want %v", license, family.License, want)
		}

		index := IdxFamily{License: license}
		htParseIndexSetLicenses(&index, "en-US")
		if strings.Join(index.License, "|") != strings.Join(want, "|") {
			t.Errorf("index license %v -> %v, want %v", license, index.License, want)
		}
	}
}

func TestHTSetCSVFamily(t *testing.T) {
	child := &FamilyPersonChild{ID: testUUID1}
	out := htSetCSVFamily([]string{"[F123]", "", "", "", ""}, child, "en-US")
	if len(out) != 5 {
		t.Fatalf("family row = %v", out)
	}
	if out[0] != "[F123]" || !strings.HasPrefix(out[1], " [P") {
		t.Errorf("family ids = %v", out)
	}
	if out[2] != "" || out[3] != "Parentage: No primary source was found to confirm this." || out[4] != "" {
		t.Errorf("family details = %v", out)
	}
}

func TestHTHypotheticalRelationships(t *testing.T) {
	old := sourceMap
	sourceMap = map[string]HTSourceElement{}
	t.Cleanup(func() { sourceMap = old })

	history := []HTText{{Source: []HTSource{{Type: 1, UUID: testUUID3, Text: "Source text"}}}}
	marr := &FamilyPersonMarriage{Type: "hypothesis", History: history}
	out := htSetCSVMarriage("F123", testUUID1, testUUID2, marr, "en-US")
	if out[6] != "" || out[7] != "" {
		t.Errorf("hypothetical marriage row has source/note %q/%q; a MARR event would be created", out[6], out[7])
	}
	row := htSetCSVHypotheticalMarriage(out, marr, "en-US")
	want := []string{"[F123]", "", "", "Hypothetical relationship, not confirmed by primary sources. Source: Source text.", ""}
	if strings.Join(row, "|") != strings.Join(want, "|") {
		t.Errorf("hypothetical marriage note row = %q, want %q", row, want)
	}

	child := &FamilyPersonChild{Type: "hypothersis", ID: testUUID3, Name: "Urraca", History: history}
	childRow := htSetCSVFamily(out, child, "pt-BR")
	if childRow[1] != "" {
		t.Errorf("hypothetical child linked to the family: %q", childRow)
	}
	if childRow[3] != "Descendente hipotético, não confirmado por fontes primárias: Urraca. Fonte: Source text." {
		t.Errorf("hypothetical child note = %q", childRow[3])
	}

	real := &FamilyPersonChild{Type: "theory", ID: testUUID3, Name: "Lubb", History: history}
	if realRow := htSetCSVFamily(out, real, "en-US"); realRow[1] == "" {
		t.Errorf("child of a theory relationship was not linked: %q", realRow)
	}
}

func TestHTFillAddrKeyWritesEnclosingPlace(t *testing.T) {
	oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID := addrMap, addrMapLang, addrMapFile, addrByID
	oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated := htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated
	t.Cleanup(func() {
		addrMap, addrMapLang, addrMapFile, addrByID = oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID
		htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated = oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated
	})
	addrMap = make(map[AddrKey][]string)
	addrMapLang = make(map[AddrKey][]string)
	addrMapFile = make(map[AddrKey]bool)
	addrByID = make(map[string]AddrKey)
	htFamiliesPlaceCSV, htFamilyPlaceCSV = nil, nil

	// First family file: the state is created inside "Brazil".
	country := "LBrazil"
	brazil := htFillAddrKey(&country, "Brazil", "Country", "", "")
	state := ""
	htFillAddrKey(&state, "Minas Gerais", "State", brazil[0], "")

	// Second family file reuses the state without mentioning "Brazil".
	addrMapFile = make(map[AddrKey]bool)
	htFamilyPlaceCSV = nil
	reused := ""
	htFillAddrKey(&reused, "Minas Gerais", "State", "", "")
	if len(htFamilyPlaceCSV) != 2 || htFamilyPlaceCSV[0][0] != brazil[0] || htFamilyPlaceCSV[1][1] != "Minas Gerais" {
		t.Errorf("family CSV places = %v, want the enclosing country before the state", htFamilyPlaceCSV)
	}
}

func TestHTSetCSVPeopleUsesFirstDeathEntry(t *testing.T) {
	oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID := addrMap, addrMapLang, addrMapFile, addrByID
	oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated := htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated
	t.Cleanup(func() {
		addrMap, addrMapLang, addrMapFile, addrByID = oldAddrMap, oldAddrMapLang, oldAddrMapFile, oldAddrByID
		htFamiliesPlaceCSV, htFamilyPlaceCSV, familyUpdated = oldFamiliesPlaceCSV, oldFamilyPlaceCSV, oldFamilyUpdated
	})
	addrMap = make(map[AddrKey][]string)
	addrMapLang = make(map[AddrKey][]string)
	addrMapFile = make(map[AddrKey]bool)
	addrByID = make(map[string]AddrKey)
	htFamiliesPlaceCSV, htFamilyPlaceCSV = nil, nil

	person := &FamilyPerson{
		ID: testUUID1, Name: "Musa", Sex: "male", IsReal: true,
		Death: []FamilyPersonEvent{
			{Date: []HTDate{{DateType: "gregory", Year: "789", Month: "-1", Day: "-1"}}, CityID: "LTudela", City: "Tudela"},
			{Date: []HTDate{{DateType: "gregory", Year: "802", Month: "-1", Day: "-1"}}, CityID: "LZaragoza", City: "Zaragoza"},
		},
	}
	got := htSetCSVPeople(person, "en-US")
	if got[18] != "789" || got[20] != "[LTudela]" {
		t.Errorf("death = %q at %q, want 789 at [LTudela]", got[18], got[20])
	}
	if _, ok := addrMap[AddrKey{Place: "Zaragoza", Type: "City"}]; !ok {
		t.Errorf("the place of a later death entry was not registered")
	}
}

// The generator writes the language files again from these structures, so a
// field that is missing here is deleted from the content.
func TestHTFamilyChildKeepsSex(t *testing.T) {
	var child FamilyPersonChild
	if err := json.Unmarshal([]byte(`{"id": "`+testUUID1+`", "name": "John", "sex": "male"}`), &child); err != nil {
		t.Fatal(err)
	}
	if got, err := json.Marshal(child); err != nil || !strings.Contains(string(got), `"sex":"male"`) {
		t.Errorf("sex of the child was lost: %s (%v)", got, err)
	}
	child.Sex = ""
	if got, _ := json.Marshal(child); strings.Contains(string(got), `"sex"`) {
		t.Errorf("unknown sex must be omitted: %s", got)
	}
}
