// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHTChangedCSV(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("same_en-US.csv", "a,b\n")
	write("edited_en-US.csv", "old\n")
	write("removed_en-US.csv", "x\n")
	write("README.md", "not a csv\n")

	before, err := htSnapshotCSV(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := before["README.md"]; ok {
		t.Fatalf("non-CSV file included in snapshot")
	}

	write("same_en-US.csv", "a,b\n")
	write("edited_en-US.csv", "new\n")
	write("added_en-US.csv", "y\n")
	if err := os.Remove(filepath.Join(dir, "removed_en-US.csv")); err != nil {
		t.Fatal(err)
	}

	after, err := htSnapshotCSV(dir)
	if err != nil {
		t.Fatal(err)
	}

	got := htChangedCSV(before, after)
	want := []string{"added_en-US.csv", "edited_en-US.csv"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("htChangedCSV = %v, want %v", got, want)
	}
}

func TestHTSnapshotCSVMissingDirectory(t *testing.T) {
	snapshot, err := htSnapshotCSV(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(snapshot) != 0 {
		t.Errorf("expected empty snapshot, got %d entries", len(snapshot))
	}
}

func TestHTConvertCSVToGEDCOMNothingToDo(t *testing.T) {
	if failed, err := htConvertCSVToGEDCOM(nil, false); err != nil || len(failed) != 0 {
		t.Errorf("unexpected result: %v, %v", failed, err)
	}
}

func TestHTGEDCOMWorklist(t *testing.T) {
	gedDir := t.TempDir()
	for _, name := range []string{"same_en-US.ged", "edited_en-US.ged"} {
		if err := os.WriteFile(filepath.Join(gedDir, name), []byte("0 HEAD\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := map[string][]byte{
		"same_en-US.csv":      []byte("a"),
		"edited_en-US.csv":    []byte("old"),
		"no-gedcom_en-US.csv": []byte("b"),
	}
	after := map[string][]byte{
		"same_en-US.csv":      []byte("a"),
		"edited_en-US.csv":    []byte("new"),
		"no-gedcom_en-US.csv": []byte("b"),
	}

	got := htGEDCOMWorklist(before, after, gedDir, false)
	want := []string{"edited_en-US.csv", "no-gedcom_en-US.csv"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("worklist = %v, want %v", got, want)
	}

	got = htGEDCOMWorklist(before, after, gedDir, true)
	want = []string{"edited_en-US.csv", "no-gedcom_en-US.csv", "same_en-US.csv"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("forced worklist = %v, want %v", got, want)
	}
}

func TestHTRestoreCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "edited_en-US.csv")
	if err := os.WriteFile(path, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(dir, "added_en-US.csv")
	if err := os.WriteFile(newPath, []byte("added"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{"edited_en-US.csv": []byte("old")}
	if err := htRestoreCSV(dir, []string{"edited_en-US.csv", "added_en-US.csv"}, before); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "old" {
		t.Errorf("restored CSV = %q, want %q", data, "old")
	}
	if data, _ := os.ReadFile(newPath); string(data) != "added" {
		t.Errorf("new CSV changed to %q", data)
	}
}

func TestHTGEDCOMTimestampAggregateHasNoCHAN(t *testing.T) {
	if got := htGEDCOMTimestamp("families_en-US.csv"); !got.IsZero() {
		t.Errorf("aggregate timestamp = %v, want the zero time", got)
	}
}
