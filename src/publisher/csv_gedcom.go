// SPDX-License-Identifier: GPL-3.0-or-later

// The tested GEDCOM libraries did not meet our requirements. As an alternative,
// we are exporting the data as CSV and using Gramps to convert it to GEDCOM.
//
// https://www.gramps-project.org/wiki/index.php/Gramps_6.0_Wiki_Manual_-_Manage_Family_Trees:_CSV_Import_and_Export

package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	. "github.com/historytracers/common"
)

var familyUpdated bool
var indexUpdated bool

// CSV Types
var htFamilyPlaceCSV [][]string
var htFamilyPeopleCSV [][]string
var htFamilyMarriageCSV [][]string
var htFamilyFamilyCSV [][]string

var htFamiliesPlaceCSV [][]string
var htFamiliesPeopleCSV [][]string
var htFamiliesMarriageCSV [][]string
var htFamiliesFamilyCSV [][]string

type FamilyKey struct {
	firstPerson  string
	secondPerson string
	file         string
}

type AddrKey struct {
	Place string
	Type  string
}

// addrMap keeps the place rows of every place, across languages, so a place
// keeps the same identifier in all CSV files. addrMapLang and addrMapFile
// record which places were already written to the families_<lang>.csv
// aggregate and to the current family CSV.
var addrMap map[AddrKey][]string
var addrMapLang map[AddrKey][]string
var addrMapFile map[AddrKey]bool

// addrByID finds the place row of an identifier ("[L...]"), to write the
// enclosing place together with a place that was first created in another
// family file.
var addrByID map[string]AddrKey
var marriagesMap map[FamilyKey][]string
var peopleMap map[string][]string

// Common CSV and GEDCOM
// htNormalizeGEDCOMGender maps the localized sex values used in the content
// files to the English values expected by the GEDCOM/CSV importer.
func htNormalizeGEDCOMGender(gender string) string {
	switch gender {
	case "masculine", "masculino", "male":
		return "male"
	case "feminine", "femenino", "feminino", "female":
		return "female"
	}
	return gender
}

// htCSVDateLang is the language used to write dates in the CSV files. They are
// read by English date parsers (the Gramps CSV importer and package gedcom),
// which keep localized dates such as "26 de Sep de 862" as plain text.
const htCSVDateLang = "en-US"

// htIsHypothesis reports whether a marriage or child relationship is only a
// hypothesis: any type other than "theory" (the content files also contain the
// misspelling "hypothersis").
func htIsHypothesis(relType string) bool {
	return relType != "" && relType != "theory"
}

// htHypothesisNote returns the note that records a hypothetical relationship.
// GEDCOM (and the CSV format converted to it) cannot mark a marriage or a
// child link as hypothetical, so the relationship is kept as a family note
// instead of a MARR event or a CHIL link. childName is empty for marriages.
func htHypothesisNote(lang string, childName string, source string) string {
	var text, sourceLabel string
	switch lang {
	case "pt-BR":
		sourceLabel = "Fonte"
		if childName == "" {
			text = "Relação hipotética, não confirmada por fontes primárias."
		} else {
			text = "Descendente hipotético, não confirmado por fontes primárias: " + childName + "."
		}
	case "es-ES":
		sourceLabel = "Fuente"
		if childName == "" {
			text = "Relación hipotética, no confirmada por fuentes primarias."
		} else {
			text = "Descendiente hipotético, no confirmado por fuentes primarias: " + childName + "."
		}
	default:
		sourceLabel = "Source"
		if childName == "" {
			text = "Hypothetical relationship, not confirmed by primary sources."
		} else {
			text = "Hypothetical child, not confirmed by primary sources: " + childName + "."
		}
	}
	if source != "" {
		text += " " + sourceLabel + ": " + source + "."
	}
	return text
}

func htXrefGEDCOM(prefix string, id string) string {
	if len(id) < 19 {
		panic("AN EMPTY ID WAS GIVEN TO A PERSON")
	}
	localXRef := fmt.Sprintf("%s%s", prefix, id[0:18])
	return localXRef
}

// CSV
func htInitializeCSVPlace() [][]string {
	return [][]string{{"", "", "", "", "", "", "", "", ""}, {"", "", "", "", "", "", "", "", ""}, {"place", "title", "name", "type", "latitude", "longitude", "code", "enclosed_by", "date"}}
}

func htInitializeCSVPeople() [][]string {
	return [][]string{{"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""}, {"", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", "", ""}, {"person", "firstname", "surname", "callname", "prefix", "suffix", "title", "gender", "source", "note", "birthdate", "birthplace", "birthplaceid", "birthsource", "baptismdate", "baptismplace", "baptismplaceid", "baptismsouce", "deathdate", "deathplace", "deathplaceid", "deathsource"}}
}

func htCSVSelectFirstSource(sources []HTSource) (string, int) {
	for _, src := range sources {
		element, ok := sourceMap[src.UUID]
		if ok {
			var url string = ""
			if element.URL != "" {
				url = ", (" + element.URL + ")"
			}
			return element.Citation + url, src.Type
		}
		return src.Text, src.Type
	}

	return "", -1
}

func htSelectCSVSource(sources []HTSource) (string, int) {
	var uuid string = ""
	var idx int = 0
	var i int = 0
	for _, src := range sources {
		if src.Type == 0 {
			idx = i
			uuid = src.UUID
			break
		} else if len(uuid) == 0 {
			idx = i
			uuid = src.UUID
		}
		i++
	}

	if len(uuid) > 0 {
		src := &sources[idx]
		element, ok := sourceMap[uuid]
		if ok {
			var url string = ""
			if element.URL != "" {
				url = ", (" + element.URL + ")"
			}
			return element.Citation + url, src.Type
		}
		return src.Text, src.Type
	}

	return "", -1
}

// htIsContextText reports whether a history block is a context box (e.g.
// "Around the World"): its sources support the context, not the person.
func htIsContextText(text *HTText) bool {
	return strings.Contains(text.Text, "ht_around_world")
}

func htSelectSourceFromText(texts []HTText) (string, int) {
	for i := 0; i < len(texts); i++ {
		text := &texts[i]

		if text.Source == nil || htIsContextText(text) {
			continue
		}
		ret, sourceType := htSelectCSVSource(text.Source)

		if sourceType >= 0 {
			return ret, sourceType
		}
	}

	return "", -1
}

func htSelectSourceNote(lang string, src int) string {
	if src == 0 {
		if lang == "pt-BR" {
			return "Confirmado por fontes primárias."
		} else if lang == "es-ES" {
			return "De acuerdo con fuentes primarias."
		}
		return "According to Primary Sources."
	} else {
		if lang == "pt-BR" {
			return "Não foram encontradas fontes primárias."
		} else if lang == "es-ES" {
			return "No se encontraron fuentes primarias."
		}
		return "No primary source was found to confirm this."
	}
}

func htSetCSVBasicPerson(name string, id string, lang string, child *FamilyPersonChild) []string {
	pID := htXrefGEDCOM("P", id)

	var historySource string = ""
	var historyNote string = ""
	var historyPrimary int

	if child != nil {
		historySource, historyPrimary = htSelectSourceFromText(child.History)
		historyNote = htSelectSourceNote(lang, historyPrimary)
	}

	return []string{"[" + pID + "]", name, "", "", "", "", "", "", historySource, historyNote, "", "", "", "", "", "", "", "", "", "", "", ""}
}

// htFillAddrKey returns the CSV place row for place, creating it when needed,
// and adds it to the current family CSV and to the language aggregate CSV when
// they do not have it yet. enclosed is the identifier of the enclosing place
// ("" when there is none). The date column of the row is left empty: it is the
// period in which the enclosure is valid, which is unknown.
func htFillAddrKey(extKey *string, place string, placeType string, enclosed string, PC string) []string {
	if len(place) == 0 {
		return nil
	}

	key := AddrKey{Place: place, Type: placeType}
	data, ok := addrMap[key]
	if !ok {
		if len(*extKey) == 0 {
			id := uuid.New()
			strID := id.String()
			pID := htXrefGEDCOM("L", strID)
			*extKey = string(pID)
			familyUpdated = true
		}

		data = []string{"[" + *extKey + "]", place, place, placeType, "", "", PC, enclosed, ""}
		addrMap[key] = data
		addrByID[data[0]] = key
	} else if len(*extKey) == 0 {
		val := data[0]
		copyID := val[1 : len(val)-1]
		*extKey = string(copyID)
	}

	htAddPlaceRow(key, data)
	return data
}

// htAddPlaceRow adds the place row to the current family CSV and to the
// language aggregate CSV when they do not have it yet, after its enclosing
// places, so every enclosed_by reference is defined in the same CSV file.
func htAddPlaceRow(key AddrKey, data []string) {
	_, inLang := addrMapLang[key]
	if inLang && addrMapFile[key] {
		return
	}
	// Mark first: a malformed cycle of enclosures must not recurse forever.
	if !inLang {
		addrMapLang[key] = data
	}
	inFile := addrMapFile[key]
	addrMapFile[key] = true

	if parentKey, ok := addrByID[data[7]]; ok {
		htAddPlaceRow(parentKey, addrMap[parentKey])
	}
	if !inLang {
		htFamiliesPlaceCSV = append(htFamiliesPlaceCSV, data)
	}
	if !inFile {
		htFamilyPlaceCSV = append(htFamilyPlaceCSV, data)
	}
}

func htFillAddrKeys(pe *FamilyPersonEvent) []string {
	if pe == nil {
		return nil
	}

	var nextBoundary string = ""
	retC := htFillAddrKey(&pe.CountryID, pe.Country, "Country", "", "")
	if retC != nil {
		nextBoundary = retC[0]
	}

	retS := htFillAddrKey(&pe.StateID, pe.State, "State", nextBoundary, "")
	if retS != nil {
		nextBoundary = retS[0]
	}

	retCi := htFillAddrKey(&pe.CityID, pe.City, "City", nextBoundary, pe.PC)

	if retCi != nil {
		return retCi
	} else if retS != nil {
		return retS
	}

	return retC
}

func htSetCSVPeople(person *FamilyPerson, lang string) []string {
	// When exporting to Gramps, ID and Place cannot be used together. To resolve this, we selected ID
	// as the unique identifier.
	var birthDate string = ""
	// var birthPlace string = ""
	var birthPlaceID string = ""
	var birthSource string = ""

	var baptismDate string = ""
	// var baptismPlace string = ""
	var baptismPlaceID string = ""
	var baptismSource string = ""

	var deathDate string = ""
	// var deathPlace string = ""
	var deathPlaceID string = ""
	var deathSource string = ""

	pID := htXrefGEDCOM("P", person.ID)
	historySource, historyPrimary := htSelectSourceFromText(person.History)
	// If we lack proper citations or direct evidence to verify a fact, we should classify it as a Reference
	// but only if there is reasonable confidence that the person actually existed.
	if person.IsReal {
		historyPrimary = 0
	}
	historyNote := htSelectSourceNote(lang, historyPrimary)
	if person.Birth != nil && len(person.Birth) > 0 {
		for i := 0; i < len(person.Birth); i++ {
			b := &person.Birth[i]

			if i == 0 {
				if b.Date != nil && len(b.Date) > 0 {
					birthDate = htDateToString(&b.Date[0], htCSVDateLang, true)
					birthSource, _ = htCSVSelectFirstSource(b.Sources)
				}
			}

			// Every place is registered, but only the first entry fills the
			// row, so date, place and source come from the same event.
			birthPlaceData := htFillAddrKeys(b)
			if i == 0 && birthPlaceData != nil {
				// birthPlace = birthPlaceData[1]
				birthPlaceID = birthPlaceData[0]
			}
		}
	}

	if person.Baptism != nil && len(person.Baptism) > 0 {
		for i := 0; i < len(person.Baptism); i++ {
			b := &person.Baptism[i]

			if i == 0 {
				if b.Date != nil && len(b.Date) > 0 {
					baptismDate = htDateToString(&b.Date[0], htCSVDateLang, true)
					baptismSource, _ = htCSVSelectFirstSource(b.Sources)
				}
			}
			// Every place is registered, but only the first entry fills the
			// row, so date, place and source come from the same event.
			baptismPlaceData := htFillAddrKeys(b)
			if i == 0 && baptismPlaceData != nil {
				// baptismPlace = baptismPlaceData[1]
				baptismPlaceID = baptismPlaceData[0]
			}
		}
	}

	if person.Death != nil && len(person.Death) > 0 {
		for i := 0; i < len(person.Death); i++ {
			d := &person.Death[i]

			if i == 0 {
				if d.Date != nil && len(d.Date) > 0 {
					deathDate = htDateToString(&d.Date[0], htCSVDateLang, true)
					deathSource, _ = htCSVSelectFirstSource(d.Sources)
				}
			}
			// Every place is registered, but only the first entry fills the
			// row, so date, place and source come from the same event.
			deathPlaceData := htFillAddrKeys(d)
			if i == 0 && deathPlaceData != nil {
				// deathPlace = deathPlaceData[1]
				deathPlaceID = deathPlaceData[0]
			}
		}
	}

	return []string{"[" + pID + "]", person.Name, person.Surname, "", "", "", "", htNormalizeGEDCOMGender(person.Gender), historySource, historyNote, birthDate, "", birthPlaceID, birthSource, baptismDate, "", baptismPlaceID, baptismSource, deathDate, "", deathPlaceID, deathSource}
}

func htInitializeCSVMarriage() [][]string {
	return [][]string{{"", "", "", "", "", "", "", ""}, {"", "", "", "", "", "", "", ""}, {"marriage", " parent1", " parent2", " date", " place", " placeID", " source", " note"}}
}

func htSetCSVMarriage(id string, parent1 string, parent2 string, marr *FamilyPersonMarriage, lang string) []string {
	var marrDate string = ""

	if marr.DateTime.Date != nil && len(marr.DateTime.Date) > 0 {
		marrDate = htDateToString(&marr.DateTime.Date[0], htCSVDateLang, true)
	}

	marrSource, marrType := htSelectSourceFromText(marr.History)
	marrNote := htSelectSourceNote(lang, marrType)
	if htIsHypothesis(marr.Type) {
		marrSource = ""
		marrNote = ""
	}

	pID1 := htXrefGEDCOM("P", parent1)
	pID2 := htXrefGEDCOM("P", parent2)
	return []string{"[" + id + "]", " [" + pID1 + "]", " [" + pID2 + "]", marrDate, "", "", marrSource, marrNote}
}

func htUpdateCSVMarriage(out []string, marr *FamilyPersonMarriage, lang string) {
	if htIsHypothesis(marr.Type) {
		return
	}
	marrSource, marrType := htSelectSourceFromText(marr.History)
	marrNote := htSelectSourceNote(lang, marrType)

	out[6] = marrSource
	out[7] = marrNote
}

func htInitializeCSVFamily() [][]string {
	return [][]string{{"", "", "", "", ""}, {"", "", "", "", ""}, {"family", " child", " source", " note", " gender"}}
}

// htSetCSVHypotheticalMarriage returns the family row (without child) that
// keeps a hypothetical marriage, with its citation, as a note of the family.
func htSetCSVHypotheticalMarriage(data []string, marr *FamilyPersonMarriage, lang string) []string {
	marrSource, _ := htSelectSourceFromText(marr.History)
	return []string{data[0], "", "", htHypothesisNote(lang, "", marrSource), ""}
}

// htParentageNote labels the assessment of a child row: it is about the
// parentage, and the GEDCOM import appends it to the note of the person, next
// to the assessment of the biography.
func htParentageNote(lang string, src int) string {
	label := "Parentage: "
	if lang == "pt-BR" {
		label = "Filiação: "
	} else if lang == "es-ES" {
		label = "Filiación: "
	}
	return label + htSelectSourceNote(lang, src)
}

func htSetCSVFamily(data []string, child *FamilyPersonChild, lang string) []string {
	pID := htXrefGEDCOM("P", child.ID)
	historySource, historyType := htSelectSourceFromText(child.History)
	childNote := htParentageNote(lang, historyType)

	// A hypothetical child is not linked to the family (the link would be
	// exported as a birth pedigree); the hypothesis is kept as a family note.
	if htIsHypothesis(child.Type) {
		return []string{data[0], "", "", htHypothesisNote(lang, child.Name, historySource), ""}
	}

	// Gender is specified in Person
	return []string{data[0], " [" + pID + "]", historySource, childNote, ""}
}

func htParseFamilySetGEDCOM(families *Family, fileName string, lang string) {
	if len(families.GEDCOM) > 0 {
		return
	}

	families.GEDCOM = fmt.Sprintf("gedcom/%s_%s.ged", fileName, lang)
	if verboseFlag {
		fmt.Println("Setting GEDCOM file to: ", families.GEDCOM)
	}
	familyUpdated = true
}

func htParseFamilySetCSV(families *Family, fileName string, lang string) {
	if len(families.CSV) > 0 {
		return
	}

	families.CSV = fmt.Sprintf("csv/%s_%s.csv", fileName, lang)
	if verboseFlag {
		fmt.Println("Setting CSV file to: ", families.CSV)
	}
	familyUpdated = true
}

func htParseFamilySetLicenses(families *Family, lang string) {
	if len(families.License) == 2 {
		if families.License[0] == "SPDX-License-Identifier: GPL-3.0-or-later" && families.License[1] == "CC BY-NC 4.0 DEED" {
			return
		}
	}

	// Replace the whole vector: indexing an empty license list panics, and
	// appending to an already two-entry list produced three entries.
	families.License = []string{"SPDX-License-Identifier: GPL-3.0-or-later", "CC BY-NC 4.0 DEED"}

	familyUpdated = true
}

func htFamilyFillGEDCOM(person *FamilyPerson, fileName string, lang string) {
	var gedcomID string
	// To maintain consistency with GEDCOM files, we always list males first. However, this rule is not
	// mandatory in History Tracers files.
	var first string
	var second string

	for i := 0; i < len(person.Marriages); i++ {
		marr := &person.Marriages[i]

		if person.Sex == "masculine" || person.Sex == "masculino" || person.Sex == "male" {
			if person.Sex == "masculine" {
				person.Sex = "male"
			}

			if person.Gender == "masculine" {
				person.Gender = "male"
			}
			first = person.ID
			second = marr.ID
		} else {
			if person.Sex == "feminine" {
				person.Sex = "female"
			}

			if person.Gender == "feminine" {
				person.Gender = "female"
			}
			first = marr.ID
			second = person.ID
		}

		if len(marr.History) > 0 {
			for k := 0; k < len(marr.History); k++ {
				m := &marr.History[k]
				htUpdateSourcesData(m.Source)
			}
		}

		if len(marr.GEDCOMId) == 0 {
			id := uuid.New()
			strID := id.String()
			gedcomID = fmt.Sprintf("F%s", strID[0:18])

			marr.GEDCOMId = gedcomID
			familyUpdated = true
		}

		key := FamilyKey{firstPerson: first, secondPerson: second, file: fileName}
		if cmp, ok := marriagesMap[key]; !ok {
			localMarr := htSetCSVMarriage(marr.GEDCOMId, first, second, marr, lang)
			marriagesMap[key] = localMarr
			htFamilyMarriageCSV = append(htFamilyMarriageCSV, localMarr)
			htFamiliesMarriageCSV = append(htFamiliesMarriageCSV, localMarr)
			if htIsHypothesis(marr.Type) {
				hypothesis := htSetCSVHypotheticalMarriage(localMarr, marr, lang)
				htFamilyFamilyCSV = append(htFamilyFamilyCSV, hypothesis)
				htFamiliesFamilyCSV = append(htFamiliesFamilyCSV, hypothesis)
			}
		} else {
			htUpdateCSVMarriage(cmp, marr, lang)
			htFamilyMarriageCSV = append(htFamilyMarriageCSV, cmp)
			htFamiliesMarriageCSV = append(htFamiliesMarriageCSV, cmp)

			cmpID := cmp[0]
			partialCmpID := cmpID[1 : len(cmpID)-1]
			// Families with different IDs across languages must be corrected.
			if partialCmpID != marr.GEDCOMId {
				marr.GEDCOMId = partialCmpID
				familyUpdated = true
			}
			/* RELATIONSHIP BETWEEN BROTHERS CAN HAPPEN IN THE SAME FILE
			verr := fmt.Sprintf("The same couple %s and %s, appears more than once in %s", person.ID, marr.ID, fileName)
			panic(verr)
			*/
		}

		newPerson := htSetCSVBasicPerson(marr.Name, marr.ID, lang, nil)
		//if oldPerson, ok := peopleMap[marr.ID]; !ok {
		if _, ok := peopleMap[marr.ID]; !ok {
			peopleMap[marr.ID] = newPerson
			// TODO: NEXT TWO SHOULD BE REMOVED FROM HERE WHEN WE HAVE THE SAME PEOPLE IN DIFFERENT FILES
			htFamilyPeopleCSV = append(htFamilyPeopleCSV, newPerson)
			htFamiliesPeopleCSV = append(htFamiliesPeopleCSV, newPerson)
		} /* else { BROTHERS MARRIAGE
			if oldPerson[1] == newPerson[1] {
				if verboseFlag {
					fmt.Fprintln(os.Stderr, "The person", marr.Name, "(", marr.ID, ")", "appears more than one time in", fileName)
				}
			}
		}*/

	}
}

func htParseFamilySetDefaultValues(families *Family, lang string, fileName string) {
	people := make(map[string]bool)
	var first string
	var second string

	for i := 0; i < len(families.Families); i++ {
		family := &families.Families[i]

		if len(family.History) > 0 {
			for j := 0; j < len(family.History); j++ {
				history := &family.History[j]

				if len(history.PostMention) == 0 {
					history.PostMention = "."
					familyUpdated = true
				}
				if len(history.Format) == 0 {
					if len(history.Source) == 0 {
						history.Format = "html"
					} else {
						history.Format = "markdown"
					}
					familyUpdated = true
				}
			}
		}

		if family.People == nil {
			continue
		}
		for j := 0; j < len(family.People); j++ {
			person := &family.People[j]
			people[person.ID] = true

			if len(person.History) > 0 {
				for k := 0; k < len(person.History); k++ {
					h := &person.History[k]
					htUpdateSourcesData(h.Source)
				}
			}

			newPerson := htSetCSVPeople(person, lang)
			if _, ok := peopleMap[person.ID]; !ok {
				peopleMap[person.ID] = newPerson
				htFamilyPeopleCSV = append(htFamilyPeopleCSV, newPerson)
				htFamiliesPeopleCSV = append(htFamiliesPeopleCSV, newPerson)
			} else {
				peopleMap[person.ID] = newPerson
			}

			htFamilyFillGEDCOM(person, fileName, lang)
		}
	}

	for i := 0; i < len(families.Families); i++ {
		family := &families.Families[i]

		if family.People == nil {
			continue
		}

		for j := 0; j < len(family.People); j++ {
			person := &family.People[j]
			if person.Children == nil {
				continue
			}

			for k := 0; k < len(person.Children); k++ {
				child := &person.Children[k]
				if val, ok := people[child.ID]; ok {
					child.AddLink = val
					familyUpdated = true
				}

				if len(child.History) > 0 {
					for k := 0; k < len(child.History); k++ {
						c := &child.History[k]
						htUpdateSourcesData(c.Source)
					}
				}

				newPerson := htSetCSVBasicPerson(child.Name, child.ID, lang, child)
				if _, ok := peopleMap[child.ID]; !ok {
					peopleMap[child.ID] = newPerson
					htFamilyPeopleCSV = append(htFamilyPeopleCSV, newPerson)
					htFamiliesPeopleCSV = append(htFamiliesPeopleCSV, newPerson)
				}

				if person.Sex == "masculine" || person.Sex == "masculino" || person.Sex == "male" {
					if person.Sex == "masculine" {
						person.Sex = "male"
					}

					if person.Gender == "masculine" {
						person.Gender = "male"
					}
					first = person.ID
					second = child.MarriageID
				} else {
					if person.Sex == "feminine" {
						person.Sex = "female"
					}

					if person.Gender == "feminine" {
						person.Gender = "female"
					}
					first = child.MarriageID
					second = person.ID
				}

				key := FamilyKey{firstPerson: first, secondPerson: second, file: fileName}
				if mm, ok := marriagesMap[key]; ok {
					childFam := htSetCSVFamily(mm, child, lang)
					htFamilyFamilyCSV = append(htFamilyFamilyCSV, childFam)
					htFamiliesFamilyCSV = append(htFamiliesFamilyCSV, childFam)
				}
			}
		}
	}
}

func htWriteCSVtoFile(fileName string, in [][]string) error {
	tmpFile := fmt.Sprintf("%s%s", CFG.SrcPath, fileName)

	if verboseFlag {
		fmt.Println("CREATING CSV FILE ", tmpFile)
	}

	fp, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	w := csv.NewWriter(fp)
	w.WriteAll(in)

	fp.Close()

	return nil
}

func htParseFamily(fileName string, lang string, rewrite bool) (string, string, error) {
	htFamilyPlaceCSV = htInitializeCSVPlace()
	htFamilyPeopleCSV = htInitializeCSVPeople()
	htFamilyMarriageCSV = htInitializeCSVMarriage()
	htFamilyFamilyCSV = htInitializeCSVFamily()
	addrMapFile = make(map[AddrKey]bool)

	familyUpdated = false
	localPath := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, lang, fileName)
	if verboseFlag {
		fmt.Println("Parsing Family File", localPath)
	}

	byteValue, err := htOpenFileReadClose(localPath)
	if err != nil {
		return "", "", err
	}

	var family Family
	err = json.Unmarshal(byteValue, &family)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return "", "", err
	}

	htLoadSourceFromFile(family.Sources)

	if rewrite == false {
		return "", "", nil
	}

	htParseFamilySetGEDCOM(&family, fileName, lang)
	htParseFamilySetCSV(&family, fileName, lang)
	htParseFamilySetLicenses(&family, lang)
	_, fileWasModified := htGitModifiedMap[localPath]
	if familyUpdated == true || updateDateFlag == true || fileWasModified {
		if err := htUpdateSitemapLastmod(fileName, htStampLastUpdate(&family.LastUpdate)); err != nil {
			return "", "", err
		}
	}
	htParseFamilySetDefaultValues(&family, lang, localPath)

	newFile, err := htWriteTmpFile(lang, &family)
	if err != nil {
		return "", "", err
	}

	if err := HTCopyFilesWithoutChanges(localPath, newFile); err != nil {
		os.Remove(newFile)
		return "", "", err
	}
	err = os.Remove(newFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return "", "", err
	}

	htFamilyMarriageCSV = append(htFamilyMarriageCSV, htFamilyFamilyCSV...)
	htFamilyPeopleCSV = append(htFamilyPeopleCSV, htFamilyMarriageCSV...)
	htFamilyPlaceCSV = append(htFamilyPlaceCSV, htFamilyPeopleCSV...)

	err = htWriteCSVtoFile(family.CSV, htFamilyPlaceCSV)
	if err != nil {
		return "", "", err
	}

	return family.GEDCOM, family.CSV, nil
}

func htRewriteFamilyFileTemplate() Family {
	fileName := fmt.Sprintf("%ssrc/json/family_template.json", CFG.SrcPath)
	if verboseFlag {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR Adjusting file", fileName)
		panic(err)
	}

	var family Family
	err = json.Unmarshal(byteValue, &family)
	if err != nil {
		htCommonJSONError(byteValue, err)
		panic(err)
	}

	_, fileWasModified := htGitModifiedMap[fileName]
	if fileWasModified {
		htStampLastUpdate(&family.LastUpdate)
	}

	newFile, err := htWriteTmpFile(htLangPaths[0], &family)
	if err != nil {
		panic(err)
	}
	HTCopyFilesWithoutChanges(fileName, newFile)
	err = os.Remove(newFile)
	if err != nil {
		panic(err)
	}

	return family
}

// Index
func htParseIndexSetGEDCOM(families *IdxFamily, lang string) {
	families.GEDCOM = fmt.Sprintf("gedcom/families_%s.ged", lang)
	if verboseFlag {
		fmt.Println("Setting INDEX GEDCOM file to: ", families.GEDCOM)
	}
	indexUpdated = true
}

func htParseIndexSetCSV(families *IdxFamily, lang string) {
	families.CSV = fmt.Sprintf("csv/families_%s.csv", lang)
	if verboseFlag {
		fmt.Println("Setting INDEX CSV file to: ", families.CSV)
	}
	indexUpdated = true
}

func htParseIndexSetLicenses(families *IdxFamily, lang string) {
	if len(families.License) == 2 {
		if families.License[0] == "SPDX-License-Identifier: GPL-3.0-or-later" && families.License[1] == "CC BY-NC 4.0 DEED" {
			return
		}
	}

	// Replace the whole vector: indexing an empty license list panics, and
	// appending to an already two-entry list produced three entries.
	families.License = []string{"SPDX-License-Identifier: GPL-3.0-or-later", "CC BY-NC 4.0 DEED"}

	indexUpdated = true
}

func htParseFamilyIndex(fileName string, lang string, rewrite bool) error {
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

	for i := 0; i < len(index.Contents); i++ {
		content := index.Contents[i]
		if content.Value == nil {
			continue
		}

		if verboseFlag {
			fmt.Println("Parsing group", content.ID)
		}

		value := content.Value
		for j := 0; j < len(value); j++ {

			gedcom, csv, err := htParseFamily(value[j].ID, lang, rewrite)
			if err != nil {
				return err
			}
			value[j].GEDCOM = gedcom
			value[j].CSV = csv
		}
	}

	if rewrite == false {
		return nil
	}

	htParseIndexSetGEDCOM(&index, lang)
	htParseIndexSetCSV(&index, lang)
	htParseIndexSetLicenses(&index, lang)

	newFile, err := htWriteFamilyIndexFile(lang, &index)
	if err != nil {
		return err
	}

	equal, err := HTAreFilesEqual(fileName, newFile)
	_, fileWasModified := htGitModifiedMap[fileName]
	if !equal && err == nil || updateDateFlag == true || fileWasModified {
		idxName := strings.TrimSuffix(filepath.Base(fileName), ".json")
		if err := htUpdateSitemapLastmod(idxName, htStampLastUpdate(&index.LastUpdate)); err != nil {
			return err
		}
		// Re-serialize with the refreshed timestamp so the saved index and the
		// sitemap carry the same last_update instant.
		if err := os.Remove(newFile); err != nil {
			return err
		}
		newFile, err = htWriteFamilyIndexFile(lang, &index)
		if err != nil {
			return err
		}
	}

	HTCopyFilesWithoutChanges(fileName, newFile)
	err = os.Remove(newFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	htFamiliesMarriageCSV = append(htFamiliesMarriageCSV, htFamiliesFamilyCSV...)
	htFamiliesPeopleCSV = append(htFamiliesPeopleCSV, htFamiliesMarriageCSV...)
	htFamiliesPlaceCSV = append(htFamiliesPlaceCSV, htFamiliesPeopleCSV...)

	err = htWriteCSVtoFile(index.CSV, htFamiliesPlaceCSV)
	if err != nil {
		return err
	}

	return nil
}

func htUpdateAllFamilies(rewrite bool) error {
	marriagesMap = make(map[FamilyKey][]string)
	addrMap = make(map[AddrKey][]string)
	addrByID = make(map[string]AddrKey)
	for i := 0; i < len(htLangPaths); i++ {
		indexUpdated = false
		peopleMap = make(map[string][]string)
		addrMapLang = make(map[AddrKey][]string)
		htFamiliesPlaceCSV = htInitializeCSVPlace()
		htFamiliesPeopleCSV = htInitializeCSVPeople()
		htFamiliesMarriageCSV = htInitializeCSVMarriage()
		htFamiliesFamilyCSV = htInitializeCSVFamily()

		localPath := fmt.Sprintf("%slang/%s/families.json", CFG.SrcPath, htLangPaths[i])
		err := htParseFamilyIndex(localPath, htLangPaths[i], rewrite)
		if err != nil {
			return err
		}
	}

	return nil
}

// Create Directories
func htCleanCSVGEDWorkDirectory(subdir string) {
	localPath := fmt.Sprintf("%s%s/", CFG.SrcPath, subdir)
	if !htDirectoryExists(localPath) {
		htCreateDirectory(localPath)
		if verboseFlag {
			fmt.Println("Creating directory", localPath)
		}
	} else {
		if subdir != "gedcom" {
			htRemoveFilesWithoutextension(localPath, ".md")
		}
	}
}

// Entries
func htCreateGEDCOM() error {
	htRewriteFamilyFileTemplate()
	htRewriteSourceFileTemplate()

	csvDir := fmt.Sprintf("%scsv", CFG.SrcPath)
	before, err := htSnapshotCSV(csvDir)
	if err != nil {
		return err
	}

	htCleanCSVGEDWorkDirectory("csv")
	htCleanCSVGEDWorkDirectory("gedcom")

	if err := htUpdateAllFamilies(true); err != nil {
		return err
	}

	after, err := htSnapshotCSV(csvDir)
	if err != nil {
		return err
	}

	// -timestamp changes last_update (written to CHAN) without changing the
	// CSV files, so every file is converted again.
	force := GedcomForceFlag || updateDateFlag
	names := htGEDCOMWorklist(before, after, fmt.Sprintf("%sgedcom", CFG.SrcPath), force)
	failed, convErr := htConvertCSVToGEDCOM(names, GrampsFlag)
	if len(failed) > 0 {
		if err := htRestoreCSV(csvDir, failed, before); err != nil {
			return fmt.Errorf("%v; restoring CSV files: %w", convErr, err)
		}
	}
	return convErr
}

// Validate
func htValidateGEDCOM() {
	htUpdateAllFamilies(false)
}

func htCreateNewFamily(id string, family *Family) {
	htAddNewSourceToDirectory(id)
	htAddNewJSToDirectory(id)
	for _, dir := range htLangPaths {
		HTNewFamilySetDefaultValues(family, dir, id)
		pathFile := fmt.Sprintf("%slang/%s/%s.json", CFG.SrcPath, dir, id)

		fp, err := os.Create(pathFile)
		if err != nil {
			panic(err)
		}

		e := json.NewEncoder(fp)
		e.SetEscapeHTML(false)
		e.SetIndent("", "   ")
		e.Encode(family)

		fp.Close()
	}
}

func htOpenFamilyIdx(fileName string, newFile string, lang string) error {
	localClassIDXUpdate = len(newFile) > 0
	if verboseFlag && localClassIDXUpdate {
		fmt.Println("Adjusting file", fileName)
	}

	byteValue, err := htOpenFileReadClose(fileName)
	if err != nil {
		return err
	}

	var index IdxFamily
	err = json.Unmarshal(byteValue, &index)
	if err != nil {
		htCommonJSONError(byteValue, err)
		return err
	}

	HTAddNewFamilyToIdxAfter(&index, newFile, lang, insertAfterID)
	tmpName, err := htWriteFamilyIndexFile(lang, &index)
	if err != nil {
		return err
	}

	HTCopyFilesWithoutChanges(fileName, tmpName)
	err = os.Remove(tmpName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR", err)
		return err
	}

	return nil
}

func htUpdateIndexes(newFile string) {
	for _, dir := range htLangPaths {
		idxPath := fmt.Sprintf("%slang/%s/families.json", CFG.SrcPath, dir)
		err := htOpenFamilyIdx(idxPath, newFile, dir)
		if err != nil {
			panic(err)
		}
	}
}

func htNewFamily() {
	id := uuid.New()
	strID := id.String()

	family := htRewriteFamilyFileTemplate()
	htRewriteSourceFileTemplate()

	htCreateNewFamily(strID, &family)
	htUpdateIndexes(strID)
	htAddToAdditionalIndexes(strID)
	htUpdateFeedInAllLangs("tree", strID, strID)
	fmt.Printf("Family %s created\n", strID)
}
