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
	if err := htConvertCSVToGEDCOM(nil, false); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
