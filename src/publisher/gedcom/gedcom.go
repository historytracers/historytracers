// SPDX-License-Identifier: GPL-3.0-or-later

// Package gedcom converts the genealogy CSV files written by the History
// Tracers publisher to GEDCOM 5.5.1 without external software.
//
// The CSV files follow the Gramps CSV import format
// (https://www.gramps-project.org/wiki/index.php/Gramps_6.0_Wiki_Manual_-_Manage_Family_Trees:_CSV_Import_and_Export).
// Until now they were converted by importing them in Gramps and exporting the
// result as GEDCOM (scripts/python/csv_to_gedcom.py). This package interprets
// the CSV with the same rules as the Gramps CSV importer and writes the GEDCOM
// records in the same layout as the Gramps GEDCOM exporter, so both paths
// produce equivalent files: the same individuals, families, events, places,
// sources, notes, identifiers and ordering.
//
// Differences from Gramps, by design:
//   - HEAD.SOUR names History Tracers instead of Gramps.
//   - CHAN and the note created for missing places use Options.Timestamp
//     (the time the content changed) and HEAD.DATE uses Options.ExportTime,
//     so converting the same CSV with the same options produces the same
//     file.
//   - Dates are parsed with a small English parser that accepts the formats
//     the publisher writes ("924", "Sep 22, 904", "22 Sep 904", "Sep 904").
//     Anything else is kept as a text date, as Gramps does for dates it
//     cannot parse.
package gedcom

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Options controls the values that are not taken from the CSV file.
type Options struct {
	// FileName is written to HEAD.FILE (e.g. "/gedcom/<uuid>_en-US.ged").
	FileName string
	// Timestamp is the time the content last changed. It is used for every
	// CHAN record and for the note attached to missing places. When it is
	// zero, CHAN records are omitted and the note uses the current time.
	Timestamp time.Time
	// ExportTime is written to HEAD.DATE/TIME (the transmission date). When
	// it is zero, Timestamp is used, or the current time if both are zero.
	ExportTime time.Time
	// Language is written to HEAD.LANG. Default: "English".
	Language string
	// Researcher is the name written to HEAD.COPR and SUBM.NAME. Default: "".
	Researcher string
	// System, Version and Name describe the producing software in HEAD.SOUR.
	// Defaults: "HistoryTracers", "1.0" and "History Tracers".
	System  string
	Version string
	Name    string
}

// ConvertFile converts the CSV file csvPath into the GEDCOM file gedPath.
// The output is written to a temporary file first, so gedPath is not
// modified when the conversion fails.
func ConvertFile(csvPath, gedPath string, opts Options) error {
	in, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := gedPath + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(out)
	if err := Convert(in, w, opts); err != nil {
		out.Close()
		os.Remove(tmp)
		return fmt.Errorf("%s: %w", csvPath, err)
	}
	if err := w.Flush(); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, gedPath)
}

// Convert reads a CSV document from r and writes the GEDCOM document to w.
func Convert(r io.Reader, w io.Writer, opts Options) error {
	rows, err := readCSV(r)
	if err != nil {
		return err
	}
	db := newDatabase()
	db.importRows(rows)

	ts := opts.Timestamp
	if ts.IsZero() {
		db.missingNoteTime = time.Now()
	} else {
		db.missingNoteTime = ts
	}
	db.checkRefs()

	return newWriter(w, db, opts).write()
}

// ---------------------------------------------------------------- CSV input

func readCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	for i, row := range records {
		for j := range row {
			row[j] = strings.TrimSpace(row[j])
		}
		if i == 0 && len(row) > 0 {
			row[0] = strings.TrimPrefix(row[0], "\uFEFF")
		}
	}
	return records, nil
}

// columnAliases maps the accepted column labels to the canonical column
// names used by the Gramps CSV importer.
var columnAliases = func() map[string]string {
	canonical := map[string][]string{
		"surname":         {"lastname", "last_name", "surname"},
		"firstname":       {"firstname", "first_name", "given_name", "given", "given name"},
		"callname":        {"call name", "callname", "call_name", "call"},
		"tag":             {"tag"},
		"title":           {"title"},
		"prefix":          {"prefix"},
		"suffix":          {"suffix"},
		"gender":          {"gender"},
		"source":          {"source"},
		"note":            {"note"},
		"birthplace":      {"birthplace", "birth_place", "birth place"},
		"birthplace_id":   {"birthplaceid", "birth_place_id", "birth place id", "birthplace_id"},
		"birthdate":       {"birthdate", "birth_date", "birth date"},
		"birthsource":     {"birthsource", "birth_source", "birth source"},
		"baptismplace":    {"baptismplace", "baptism place"},
		"baptismplace_id": {"baptismplaceid", "baptism place id", "baptism_place_id", "baptismplace_id"},
		"baptismdate":     {"baptismdate", "baptism date"},
		"baptismsource":   {"baptismsource", "baptism source"},
		"burialplace":     {"burialplace", "burial place"},
		"burialplace_id":  {"burialplaceid", "burial place id", "burial_place_id", "burialplace_id"},
		"burialdate":      {"burialdate", "burial date"},
		"burialsource":    {"burialsource", "burial source"},
		"deathplace":      {"deathplace", "death_place", "death place"},
		"deathplace_id":   {"deathplaceid", "death place id", "death_place_id", "deathplace_id"},
		"deathdate":       {"deathdate", "death_date", "death date"},
		"deathsource":     {"deathsource", "death_source", "death source"},
		"deathcause":      {"deathcause", "death_cause", "death cause"},
		"grampsid":        {"gramps id", "grampsid", "id", "gramps_id"},
		"person":          {"person"},
		"child":           {"child"},
		"family":          {"family"},
		"wife":            {"mother", "wife", "parent2"},
		"husband":         {"father", "husband", "parent1"},
		"marriage":        {"marriage"},
		"date":            {"date"},
		"place":           {"place"},
		"place_id":        {"place id", "place_id", "placeid"},
		"name":            {"name"},
		"type":            {"type"},
		"latitude":        {"latitude"},
		"longitude":       {"longitude"},
		"code":            {"code"},
		"enclosed_by":     {"enclosed by", "enclosed_by", "enclosedby"},
	}
	aliases := make(map[string]string)
	for key, labels := range canonical {
		for _, label := range labels {
			aliases[label] = key
		}
	}
	return aliases
}()

type row struct {
	values []string
	col    map[string]int
}

// get returns the trimmed value of the column, or "" and false when the
// column does not exist or the value is empty.
func (r row) get(key string) (string, bool) {
	idx, ok := r.col[key]
	if !ok || idx >= len(r.values) {
		return "", false
	}
	v := r.values[idx]
	return v, v != ""
}

// ---------------------------------------------------------------- dates

type gdate struct {
	day, month, year int
	text             string // set for dates that could not be parsed
}

func (d *gdate) valid() bool { return d != nil && d.year != 0 }

var months = map[string]int{
	"jan": 1, "january": 1, "feb": 2, "february": 2, "mar": 3, "march": 3,
	"apr": 4, "april": 4, "may": 5, "jun": 6, "june": 6, "jul": 7, "july": 7,
	"aug": 8, "august": 8, "sep": 9, "sept": 9, "september": 9, "oct": 10,
	"october": 10, "nov": 11, "november": 11, "dec": 12, "december": 12,
}

var monthNames = []string{"", "JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}

var (
	reYear        = regexp.MustCompile(`^(\d+)$`)
	reMonDayYear  = regexp.MustCompile(`^([A-Za-z]+)\.?\s+(\d{1,2}),?\s+(\d+)$`)
	reDayMonYear  = regexp.MustCompile(`^(\d{1,2})\s+([A-Za-z]+)\.?,?\s+(\d+)$`)
	reMonYear     = regexp.MustCompile(`^([A-Za-z]+)\.?,?\s+(\d+)$`)
	daysPerMonths = []int{0, 31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
)

func parseDate(s string) *gdate {
	s = strings.TrimSpace(s)
	atoi := func(v string) int { n, _ := strconv.Atoi(v); return n }
	build := func(day, month, year int) *gdate {
		if year <= 0 || month < 0 || month > 12 || day < 0 || (month > 0 && day > daysPerMonths[month]) || (month == 0 && day > 0) {
			return &gdate{text: s}
		}
		return &gdate{day: day, month: month, year: year}
	}
	if m := reYear.FindStringSubmatch(s); m != nil {
		return build(0, 0, atoi(m[1]))
	}
	if m := reMonDayYear.FindStringSubmatch(s); m != nil {
		if mon, ok := months[strings.ToLower(m[1])]; ok {
			return build(atoi(m[2]), mon, atoi(m[3]))
		}
	}
	if m := reDayMonYear.FindStringSubmatch(s); m != nil {
		if mon, ok := months[strings.ToLower(m[2])]; ok {
			return build(atoi(m[1]), mon, atoi(m[3]))
		}
	}
	if m := reMonYear.FindStringSubmatch(s); m != nil {
		if mon, ok := months[strings.ToLower(m[1])]; ok {
			return build(0, mon, atoi(m[2]))
		}
	}
	return &gdate{text: s}
}

// gedcomValue returns the value written after DATE, or false when there is
// nothing to write.
func (d *gdate) gedcomValue() (string, bool) {
	if d == nil {
		return "", false
	}
	if d.valid() {
		switch {
		case d.day == 0 && d.month == 0:
			return strconv.Itoa(d.year), true
		case d.day == 0:
			return fmt.Sprintf("%s %d", monthNames[d.month], d.year), true
		default:
			return fmt.Sprintf("%d %s %d", d.day, monthNames[d.month], d.year), true
		}
	}
	if d.text != "" {
		return d.text, true
	}
	return "", false
}

// matchExact reproduces Date.match_exact for the dates handled here: only two
// valid, identical dates match.
func (d *gdate) matchExact(other *gdate) bool {
	if !d.valid() || !other.valid() {
		return false
	}
	return d.day == other.day && d.month == other.month && d.year == other.year
}

// ---------------------------------------------------------------- model

const (
	genderUnknown = iota
	genderMale
	genderFemale
	genderOther
)

type source struct {
	id    string
	title string
}

type note struct {
	id   string
	text string
}

type placeRef struct {
	place *place
	date  *gdate // nil when the reference has no date
}

type place struct {
	id    string
	title string
	name  string
	ptype string
	lat   string
	long  string
	code  string
	refs  []*placeRef
}

type event struct {
	date      *gdate
	place     *place
	citations []*source
	notes     []*note
	descr     string
}

func (e *event) cite(s *source) {
	for _, c := range e.citations {
		if c == s {
			return
		}
	}
	e.citations = append(e.citations, s)
}

func (e *event) hasSubordinateData() bool {
	_, hasDate := e.date.gedcomValue()
	return strings.TrimSpace(e.descr) != "" || hasDate || e.place != nil || len(e.notes) > 0 || len(e.citations) > 0
}

type person struct {
	id        string
	given     string
	surname   string
	callname  string
	title     string
	prefix    string
	suffix    string
	gender    int
	notes     []*note
	birth     *event
	death     *event
	others    []*event // baptism and burial, in creation order
	otherTags []string
	famc      []*family
	fams      []*family
	citations []*source
}

func (p *person) cite(s *source) {
	for _, c := range p.citations {
		if c == s {
			return
		}
	}
	p.citations = append(p.citations, s)
}

type family struct {
	id       string
	husband  *person
	wife     *person
	children []*person
	marriage *event
	notes    []*note
}

type database struct {
	persons     []*person
	personByID  map[string]*person
	personRef   map[string]*person
	families    []*family
	familyByID  map[string]*family
	familyRef   map[string]*family
	places      []*place
	placeByID   map[string]*place
	placeRef    map[string]*place
	placeOrder  []string
	sources     []*source
	notes       []*note
	nextPerson  int
	nextFamily  int
	nextPlace   int
	missingNote *note
	// missingNoteTime is the time written in the note attached to places
	// that were referenced but not defined.
	missingNoteTime time.Time
}

func newDatabase() *database {
	return &database{
		personByID: map[string]*person{},
		personRef:  map[string]*person{},
		familyByID: map[string]*family{},
		familyRef:  map[string]*family{},
		placeByID:  map[string]*place{},
		placeRef:   map[string]*place{},
	}
}

func isBracketed(id string) bool {
	return len(id) >= 2 && strings.HasPrefix(id, "[") && strings.HasSuffix(id, "]")
}

func unbracket(id string) string {
	if isBracketed(id) {
		return id[1 : len(id)-1]
	}
	return id
}

func (db *database) newNote(text string) *note {
	n := &note{id: fmt.Sprintf("N%04d", len(db.notes)), text: text}
	db.notes = append(db.notes, n)
	return n
}

// addNote reproduces ImportCSV.add_note: the text is appended to the first
// note of the object unless it is already contained in it.
func (db *database) addNote(notes *[]*note, text string) {
	if len(*notes) > 0 {
		prev := (*notes)[0]
		if !strings.Contains(prev.text, text) {
			prev.text = prev.text + "\n" + text
		}
		return
	}
	*notes = append(*notes, db.newNote(text))
}

func (db *database) getOrCreateSource(title string) *source {
	for _, s := range db.sources {
		if s.title == title {
			return s
		}
	}
	s := &source{id: fmt.Sprintf("S%04d", len(db.sources)), title: title}
	db.sources = append(db.sources, s)
	return s
}

// ---- persons

func (db *database) lookupPerson(ref string, ok bool) *person {
	if !ok {
		return nil
	}
	if isBracketed(ref) {
		if p := db.personByID[ref[1:len(ref)-1]]; p != nil {
			return p
		}
		ref = ref[1 : len(ref)-1]
	}
	return db.personRef[strings.ToLower(ref)]
}

func (db *database) createPerson() *person {
	p := &person{id: fmt.Sprintf("I%04d", db.nextPerson)}
	db.nextPerson++
	db.persons = append(db.persons, p)
	db.personByID[p.id] = p
	return p
}

func (db *database) setPersonID(p *person, id string) {
	if p.id == id {
		return
	}
	if db.personByID[p.id] == p {
		delete(db.personByID, p.id)
	}
	p.id = id
	db.personByID[id] = p
}

func parseGender(v string) int {
	switch strings.ToLower(v) {
	case "male":
		return genderMale
	case "female":
		return genderFemale
	case "other":
		return genderOther
	}
	return genderUnknown
}

func (db *database) parsePerson(r row) {
	ref, hasRef := r.get("person")
	p := db.lookupPerson(ref, hasRef)
	if p == nil {
		p = db.createPerson()
		if v, ok := r.get("firstname"); ok {
			p.given = v
		}
	}
	if hasRef {
		db.personRef[strings.ToLower(unbracket(ref))] = p
	}
	if v, ok := r.get("surname"); ok {
		p.surname = v
	}
	if v, ok := r.get("firstname"); ok {
		p.given = v
	}
	if v, ok := r.get("callname"); ok {
		p.callname = v
	}
	if v, ok := r.get("title"); ok {
		p.title = v
	}
	if v, ok := r.get("prefix"); ok {
		p.prefix = v
	}
	if v, ok := r.get("suffix"); ok {
		p.suffix = v
	}
	if v, ok := r.get("note"); ok {
		db.addNote(&p.notes, v)
	}
	if v, ok := r.get("grampsid"); ok {
		db.setPersonID(p, v)
	} else if hasRef && isBracketed(ref) {
		db.setPersonID(p, unbracket(ref))
	}
	if v, ok := r.get("gender"); ok && p.gender == genderUnknown {
		p.gender = parseGender(v)
	}

	p.birth = db.personEvent(r, p.birth, "birth", "")
	if e := db.personEvent(r, p.otherEvent("BAPM"), "baptism", ""); e != nil {
		p.setOtherEvent("BAPM", e)
	}
	cause, _ := r.get("deathcause")
	p.death = db.personEvent(r, p.death, "death", cause)
	if e := db.personEvent(r, p.otherEvent("BURI"), "burial", ""); e != nil {
		p.setOtherEvent("BURI", e)
	}

	if v, ok := r.get("source"); ok {
		p.cite(db.getOrCreateSource(v))
	}
}

func (p *person) otherEvent(tag string) *event {
	for i, t := range p.otherTags {
		if t == tag {
			return p.others[i]
		}
	}
	return nil
}

func (p *person) setOtherEvent(tag string, e *event) {
	for i, t := range p.otherTags {
		if t == tag {
			p.others[i] = e
			return
		}
	}
	p.otherTags = append(p.otherTags, tag)
	p.others = append(p.others, e)
}

// personEvent reads the <prefix>date, <prefix>place, <prefix>place_id and
// <prefix>source columns and updates or creates the event, as
// ImportCSV._parse_person does.
func (db *database) personEvent(r row, current *event, prefix, descr string) *event {
	var date *gdate
	if v, ok := r.get(prefix + "date"); ok {
		date = parseDate(v)
	}
	var pl *place
	name, hasName := r.get(prefix + "place")
	if hasName {
		pl = db.getOrCreatePlace(name)
	} else if id, ok := r.get(prefix + "place_id"); ok {
		pl = db.lookupPlace(id)
	}
	var src *source
	if v, ok := r.get(prefix + "source"); ok {
		src = db.getOrCreateSource(v)
	}
	if date == nil && pl == nil && src == nil && descr == "" {
		return current
	}
	e := current
	if e == nil {
		e = &event{}
	}
	if date != nil {
		e.date = date
	}
	if pl != nil {
		e.place = pl
	}
	if src != nil {
		e.cite(src)
	}
	if descr != "" {
		e.descr = descr
	}
	return e
}

// ---- families

func (db *database) lookupFamily(ref string) *family {
	if isBracketed(ref) {
		if f := db.familyByID[ref[1:len(ref)-1]]; f != nil {
			return f
		}
		ref = ref[1 : len(ref)-1]
	}
	return db.familyRef[strings.ToLower(ref)]
}

func addFamily(list []*family, f *family) []*family {
	for _, x := range list {
		if x == f {
			return list
		}
	}
	return append(list, f)
}

func (db *database) getOrCreateFamily(ref string, husband, wife *person) *family {
	if isBracketed(ref) {
		if f := db.familyByID[ref[1:len(ref)-1]]; f != nil {
			if husband != nil {
				f.husband = husband
			}
			if wife != nil {
				f.wife = wife
			}
			return f
		}
	}
	f := &family{}
	if isBracketed(ref) {
		f.id = ref[1 : len(ref)-1]
	} else {
		f.id = fmt.Sprintf("F%04d", db.nextFamily)
		db.nextFamily++
	}
	db.families = append(db.families, f)
	db.familyByID[f.id] = f
	if husband != nil {
		f.husband = husband
		husband.fams = addFamily(husband.fams, f)
	}
	if wife != nil {
		f.wife = wife
		wife.fams = addFamily(wife.fams, f)
	}
	return f
}

func (db *database) parseMarriage(r row) {
	ref, hasRef := r.get("marriage")
	husbandRef, hasHusband := r.get("husband")
	wifeRef, hasWife := r.get("wife")
	date, hasDate := r.get("date")
	placeName, hasPlace := r.get("place")
	placeID, hasPlaceID := r.get("place_id")
	src, hasSource := r.get("source")
	text, hasNote := r.get("note")
	_, hasTag := r.get("tag")

	wife := db.lookupPerson(wifeRef, hasWife)
	husband := db.lookupPerson(husbandRef, hasHusband)

	if husband == nil && wife == nil && (hasTag || hasNote) && hasRef {
		// Gramps treats this row as a note for an existing marriage event
		// identified by an event reference; such references are never
		// defined in the publisher CSV files, so the row is ignored.
		return
	}

	if !hasRef {
		ref = ""
	}
	f := db.getOrCreateFamily(ref, husband, wife)
	if husband != nil && husband.gender == genderUnknown {
		husband.gender = genderMale
	}
	if wife != nil && wife.gender == genderUnknown {
		wife.gender = genderFemale
	}
	if hasRef {
		db.familyRef[strings.ToLower(unbracket(ref))] = f
	}

	var s *source
	if hasSource {
		s = db.getOrCreateSource(src)
	}
	var pl *place
	if hasPlace {
		pl = db.getOrCreatePlace(placeName)
	} else if hasPlaceID {
		pl = db.lookupPlace(placeID)
	}
	var d *gdate
	if hasDate {
		d = parseDate(date)
	}
	if d != nil || pl != nil || s != nil {
		if f.marriage == nil {
			f.marriage = &event{}
		}
		if d != nil {
			f.marriage.date = d
		}
		if pl != nil {
			f.marriage.place = pl
		}
		if s != nil {
			f.marriage.cite(s)
		}
		if hasNote {
			db.addNote(&f.marriage.notes, text)
		}
	}
}

func (db *database) parseFamily(r row) {
	ref, ok := r.get("family")
	if !ok {
		return
	}
	src, hasSource := r.get("source")
	text, hasNote := r.get("note")
	gender, hasGender := r.get("gender")
	childRef, hasChild := r.get("child")
	child := db.lookupPerson(childRef, hasChild)
	f := db.lookupFamily(ref)
	if f == nil {
		return
	}
	if child == nil {
		if hasNote {
			db.addNote(&f.notes, text)
		}
		return
	}
	found := false
	for _, c := range f.children {
		if c == child {
			found = true
			break
		}
	}
	if !found {
		f.children = append(f.children, child)
		child.famc = addFamily(child.famc, f)
	}
	if hasGender {
		child.gender = parseGender(gender)
	}
	if hasSource {
		child.cite(db.getOrCreateSource(src))
	}
	if hasNote {
		db.addNote(&child.notes, text)
	}
}

// ---- places

func (db *database) createPlace() *place {
	p := &place{id: fmt.Sprintf("P%04d", db.nextPlace)}
	db.nextPlace++
	db.places = append(db.places, p)
	db.placeByID[p.id] = p
	return p
}

func (db *database) storePlace(ref string, p *place) {
	key := strings.ToLower(unbracket(ref))
	if _, ok := db.placeRef[key]; !ok {
		db.placeOrder = append(db.placeOrder, key)
	}
	db.placeRef[key] = p
}

func (db *database) setPlaceID(p *place, id string) {
	if db.placeByID[p.id] == p {
		delete(db.placeByID, p.id)
	}
	p.id = id
	db.placeByID[id] = p
}

func (db *database) lookupPlace(ref string) *place {
	if isBracketed(ref) {
		if p := db.placeByID[ref[1:len(ref)-1]]; p != nil {
			return p
		}
		ref = ref[1 : len(ref)-1]
	}
	return db.placeRef[strings.ToLower(ref)]
}

// getOrCreatePlace reproduces ImportCSV.get_or_create_place for places given
// by name instead of by identifier.
func (db *database) getOrCreatePlace(name string) *place {
	if isBracketed(name) {
		return db.lookupPlace(name)
	}
	for _, p := range db.places {
		if displayName(p, nil) == name {
			return p
		}
	}
	p := db.createPlace()
	p.title = name
	p.name = name
	return p
}

func (db *database) parsePlace(r row) {
	ref, hasRef := r.get("place")
	var p *place
	if hasRef {
		p = db.lookupPlace(ref)
	}
	if p == nil {
		p = db.createPlace()
		if hasRef {
			if isBracketed(ref) {
				db.setPlaceID(p, unbracket(ref))
			}
			db.storePlace(ref, p)
		}
	}
	if v, ok := r.get("title"); ok {
		p.title = v
	}
	if v, ok := r.get("name"); ok {
		p.name = v
	}
	if v, ok := r.get("type"); ok {
		p.ptype = v
	}
	if v, ok := r.get("latitude"); ok {
		p.lat = v
	}
	if v, ok := r.get("longitude"); ok {
		p.long = v
	}
	if v, ok := r.get("code"); ok {
		p.code = v
	}
	if encRef, ok := r.get("enclosed_by"); ok {
		enclosing := db.lookupPlace(encRef)
		if enclosing == nil {
			// Not defined (yet): Gramps creates a placeholder named
			// "Unknown" that a later row with the same identifier fills.
			enclosing = db.createPlace()
			enclosing.name = "Unknown"
			if isBracketed(encRef) {
				db.setPlaceID(enclosing, unbracket(encRef))
			}
			db.storePlace(encRef, enclosing)
		}
		var pr *placeRef
		for _, x := range p.refs {
			if x.place == enclosing {
				pr = x
				break
			}
		}
		if pr == nil {
			pr = &placeRef{place: enclosing}
			p.refs = append(p.refs, pr)
		}
		if v, ok := r.get("date"); ok {
			pr.date = parseDate(v)
		}
	}
}

// checkRefs reproduces ImportCSV._check_refs: when a place referenced by
// another one was never defined, a note explaining it is created.
func (db *database) checkRefs() {
	for _, key := range db.placeOrder {
		if db.placeRef[key].name == "Unknown" {
			text := fmt.Sprintf("Objects referenced by this note were missing in a file imported on %s.",
				db.missingNoteTime.Format("01/02/2006 03:04:05 PM"))
			db.missingNote = db.newNote(text)
			return
		}
	}
}

// ---- dispatcher

func (db *database) importRows(rows [][]string) {
	var header []string
	var col map[string]int
	for _, values := range rows {
		if strings.Join(values, "") == "" {
			header = nil
			continue
		}
		if header == nil {
			header = make([]string, len(values))
			col = make(map[string]int)
			for i, v := range values {
				key := strings.ToLower(v)
				if alias, ok := columnAliases[key]; ok {
					key = alias
				}
				header[i] = key
				col[key] = i
			}
			continue
		}
		r := row{values: values, col: col}
		has := func(k string) bool { _, ok := col[k]; return ok }
		switch {
		case has("marriage") || has("husband") || has("wife"):
			db.parseMarriage(r)
		case has("family"):
			db.parseFamily(r)
		case has("surname") || has("person"):
			db.parsePerson(r)
		case has("place"):
			db.parsePlace(r)
		}
	}
}

// ---------------------------------------------------------------- places display

type placeLevel struct {
	name  string
	ptype string
}

// locationList reproduces gramps.gen.utils.location.get_location_list. A
// nil date stands for "no event date", which only follows undated
// references.
func locationList(p *place, date *gdate) []placeLevel {
	visited := map[*place]bool{p: true}
	levels := []placeLevel{{p.name, p.ptype}}
	for {
		var next *place
		for _, ref := range p.refs {
			if ref.date == nil || (date != nil && date.matchExact(ref.date)) {
				next = ref.place
				break
			}
		}
		if next == nil || visited[next] {
			break
		}
		visited[next] = true
		p = next
		levels = append(levels, placeLevel{p.name, p.ptype})
	}
	return levels
}

func displayName(p *place, date *gdate) string {
	levels := locationList(p, date)
	names := make([]string, len(levels))
	for i, l := range levels {
		names[i] = l.name
	}
	return strings.Join(names, ", ")
}

// placeTypeKey returns the canonical Gramps place type for the address
// fields, or "" for other or custom types.
func placeTypeKey(t string) string {
	switch t {
	case "Street", "street":
		return "street"
	case "Locality", "locality":
		return "locality"
	case "City", "city":
		return "city"
	case "State", "state":
		return "state"
	case "Country", "country":
		return "country"
	}
	return ""
}

func gedcomCoordinates(lat, long string) (string, string, bool) {
	la, err1 := strconv.ParseFloat(strings.TrimSpace(lat), 64)
	lo, err2 := strconv.ParseFloat(strings.TrimSpace(long), 64)
	if err1 != nil || err2 != nil || la < -90 || la > 90 || lo < -180 || lo > 180 {
		return "", "", false
	}
	format := func(v float64, pos, neg string) string {
		prefix := pos
		if v < 0 {
			prefix = neg
			v = -v
		}
		s := strings.TrimRight(strconv.FormatFloat(v, 'f', 6, 64), "0")
		if strings.HasSuffix(s, ".") {
			s += "0"
		}
		return prefix + s
	}
	return format(la, "N", "S"), format(lo, "E", "W"), true
}

// ---------------------------------------------------------------- GEDCOM output

type writer struct {
	w    *bufio.Writer
	db   *database
	opts Options
	err  error
}

func newWriter(w io.Writer, db *database, opts Options) *writer {
	if opts.Language == "" {
		opts.Language = "English"
	}
	if opts.System == "" {
		opts.System = "HistoryTracers"
	}
	if opts.Version == "" {
		opts.Version = "1.0"
	}
	if opts.Name == "" {
		opts.Name = "History Tracers"
	}
	return &writer{w: bufio.NewWriter(w), db: db, opts: opts}
}

func isGedcomSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// breakup reproduces the Gramps breakup function: lines are split at limit
// characters, avoiding a split next to a space.
func breakup(txt []rune, limit int) [][]rune {
	var data [][]rune
	for len(txt) > limit {
		idx := limit
		for idx > 0 && (isGedcomSpace(txt[idx-1]) || isGedcomSpace(txt[idx])) {
			idx--
		}
		if idx == 0 {
			idx = limit
		}
		data = append(data, txt[:idx])
		txt = txt[idx:]
	}
	if len(txt) > 0 {
		data = append(data, txt)
	}
	return data
}

// line reproduces GedcomWriter._writeln.
func (wr *writer) line(level int, token, text string, limit int) {
	if wr.err != nil {
		return
	}
	if text == "" {
		_, wr.err = fmt.Fprintf(wr.w, "%d %s\n", level, token)
		return
	}
	text = strings.ReplaceAll(text, "\n\r", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if !strings.HasPrefix(text, "@") && !strings.Contains(text, "@#") {
		text = strings.ReplaceAll(text, "@", "@@")
	}
	tokenLevel := level
	for _, t := range strings.Split(text, "\n") {
		parts := breakup([]rune(t), limit)
		strs := make([]string, len(parts))
		for i, p := range parts {
			strs[i] = string(p)
		}
		joined := strings.Join(strs, fmt.Sprintf("\n%d CONC ", level+1))
		if _, err := fmt.Fprintf(wr.w, "%d %s %s\n", tokenLevel, token, joined); err != nil {
			wr.err = err
			return
		}
		tokenLevel = level + 1
		token = "CONT"
	}
}

func (wr *writer) ln(level int, token, text string) { wr.line(level, token, text, 72) }

func gedcomDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), monthNames[int(t.Month())], t.Year())
}

func (wr *writer) change(level int) {
	if wr.opts.Timestamp.IsZero() {
		return
	}
	t := wr.opts.Timestamp
	wr.ln(level, "CHAN", "")
	wr.ln(level+1, "DATE", gedcomDate(t))
	wr.ln(level+2, "TIME", t.Format("15:04:05"))
}

func (wr *writer) write() error {
	wr.header()
	wr.submitter()
	wr.individuals()
	wr.families()
	wr.sources()
	wr.notes()
	wr.ln(0, "TRLR", "")
	if wr.err != nil {
		return wr.err
	}
	return wr.w.Flush()
}

func (wr *writer) header() {
	t := wr.opts.ExportTime
	if t.IsZero() {
		t = wr.opts.Timestamp
	}
	if t.IsZero() {
		t = time.Now()
	}
	wr.ln(0, "HEAD", "")
	wr.ln(1, "SOUR", wr.opts.System)
	wr.ln(2, "VERS", wr.opts.Version)
	wr.ln(2, "NAME", wr.opts.Name)
	wr.ln(1, "DATE", gedcomDate(t))
	wr.ln(2, "TIME", t.Format("15:04:05"))
	wr.ln(1, "SUBM", "@SUBM@")
	wr.line(1, "FILE", wr.opts.FileName, 255)
	wr.ln(1, "COPR", fmt.Sprintf("Copyright (c) %d %s.", t.Year(), wr.opts.Researcher))
	wr.ln(1, "GEDC", "")
	wr.ln(2, "VERS", "5.5.1")
	wr.ln(2, "FORM", "LINEAGE-LINKED")
	wr.ln(1, "CHAR", "UTF-8")
	wr.ln(1, "LANG", wr.opts.Language)
}

func (wr *writer) submitter() {
	wr.ln(0, "@SUBM@", "SUBM")
	wr.ln(1, "NAME", wr.opts.Researcher)
}

func (wr *writer) noteRefs(notes []*note, level int) {
	for _, n := range notes {
		wr.ln(level, "NOTE", "@"+n.id+"@")
	}
}

func (wr *writer) sourceRefs(sources []*source, level int) {
	for _, s := range sources {
		wr.ln(level, "SOUR", "@"+s.id+"@")
	}
}

func (wr *writer) eventDetails(e *event) {
	if v, ok := e.date.gedcomValue(); ok {
		wr.ln(2, "DATE", v)
	}
	if e.place != nil {
		wr.place(e.place, e.date, 2)
	}
	wr.noteRefs(e.notes, 2)
	wr.sourceRefs(e.citations, 2)
}

func (wr *writer) event(tag string, e *event) {
	if e == nil {
		return
	}
	if e.hasSubordinateData() {
		wr.ln(1, tag, "")
	} else {
		wr.ln(1, tag, "Y")
	}
	if strings.TrimSpace(e.descr) != "" {
		wr.ln(2, "TYPE", e.descr)
	}
	wr.eventDetails(e)
}

func (wr *writer) place(p *place, date *gdate, level int) {
	wr.line(level, "PLAC", strings.ReplaceAll(displayName(p, date), "\r", " "), 120)
	if p.lat != "" && p.long != "" {
		if la, lo, ok := gedcomCoordinates(p.lat, p.long); ok {
			wr.ln(level+1, "MAP", "")
			wr.ln(level+2, "LATI", la)
			wr.ln(level+2, "LONG", lo)
		}
	}
	loc := map[string]string{}
	for _, l := range locationList(p, nil) {
		if key := placeTypeKey(l.ptype); key != "" {
			loc[key] = l.name
		}
	}
	street, locality, city, state, country := loc["street"], loc["locality"], loc["city"], loc["state"], loc["country"]
	if street != "" || locality != "" || city != "" || state != "" || p.code != "" || country != "" {
		wr.ln(level, "ADDR", street)
		if street != "" {
			wr.ln(level+1, "ADR1", street)
		}
		if locality != "" {
			wr.ln(level+1, "ADR2", locality)
		}
		if city != "" {
			wr.ln(level+1, "CITY", city)
		}
		if state != "" {
			wr.ln(level+1, "STAE", state)
		}
		if p.code != "" {
			wr.ln(level+1, "POST", p.code)
		}
		if country != "" {
			wr.ln(level+1, "CTRY", country)
		}
	}
}

func (wr *writer) individuals() {
	persons := append([]*person(nil), wr.db.persons...)
	sort.SliceStable(persons, func(i, j int) bool { return persons[i].id < persons[j].id })
	for _, p := range persons {
		wr.ln(0, "@"+p.id+"@", "INDI")

		surname := strings.ReplaceAll(p.surname, "/", "?")
		given := strings.TrimSpace(p.given)
		name := fmt.Sprintf("%s /%s/", given, surname)
		if p.suffix != "" {
			name += " " + p.suffix
		}
		wr.ln(1, "NAME", name)
		wr.ln(2, "TYPE", "birth")
		if given != "" {
			wr.ln(2, "GIVN", given)
		}
		if prefix := strings.ReplaceAll(p.prefix, "/", "?"); prefix != "" {
			wr.ln(2, "SPFX", prefix)
		}
		if surname != "" {
			wr.ln(2, "SURN", surname)
		}
		if p.callname != "" {
			wr.ln(2, "_RUFNAME", p.callname)
		}
		if p.suffix != "" {
			wr.ln(2, "NSFX", p.suffix)
		}
		if p.title != "" {
			wr.ln(2, "NPFX", p.title)
		}

		switch p.gender {
		case genderMale:
			wr.ln(1, "SEX", "M")
		case genderFemale:
			wr.ln(1, "SEX", "F")
		case genderOther:
			wr.ln(1, "SEX", "X")
		}

		wr.event("BIRT", p.birth)
		wr.event("DEAT", p.death)
		for i, e := range p.others {
			wr.event(p.otherTags[i], e)
		}
		for _, f := range p.famc {
			wr.ln(1, "FAMC", "@"+f.id+"@")
			wr.ln(2, "PEDI birth", "")
		}
		for _, f := range p.fams {
			wr.ln(1, "FAMS", "@"+f.id+"@")
		}
		wr.sourceRefs(p.citations, 1)
		wr.noteRefs(p.notes, 1)
		wr.change(1)
	}
}

func (wr *writer) families() {
	families := append([]*family(nil), wr.db.families...)
	sort.SliceStable(families, func(i, j int) bool { return families[i].id < families[j].id })
	for _, f := range families {
		wr.ln(0, "@"+f.id+"@", "FAM")
		if f.husband != nil {
			wr.ln(1, "HUSB", "@"+f.husband.id+"@")
		}
		if f.wife != nil {
			wr.ln(1, "WIFE", "@"+f.wife.id+"@")
		}
		wr.event("MARR", f.marriage)
		for _, c := range f.children {
			wr.ln(1, "CHIL", "@"+c.id+"@")
		}
		wr.noteRefs(f.notes, 1)
		wr.change(1)
	}
}

func (wr *writer) sources() {
	sources := append([]*source(nil), wr.db.sources...)
	sort.SliceStable(sources, func(i, j int) bool { return sources[i].id < sources[j].id })
	for _, s := range sources {
		wr.ln(0, "@"+s.id+"@", "SOUR")
		if s.title != "" {
			wr.ln(1, "TITL", s.title)
		}
		wr.change(1)
	}
}

func (wr *writer) notes() {
	notes := append([]*note(nil), wr.db.notes...)
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].id < notes[j].id })
	for _, n := range notes {
		wr.ln(0, "@"+n.id+"@", "NOTE "+n.text)
	}
}
