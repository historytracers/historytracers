// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHTCreateNewLanguage(t *testing.T) {
	dir := useTempSource(t)

	srcDir := filepath.Join(dir, "lang", "en-US")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.json", "main.json"} {
		if err := os.WriteFile(filepath.Join(srcDir, name), []byte("{\n   \"type\": \"index\"\n}\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	message := `Aguardando "tradução"`
	if err := htCreateNewLanguage("fr-FR", message); err != nil {
		t.Fatal(err)
	}

	dstDir := filepath.Join(dir, "lang", "fr-FR")
	want := "{\n    \"nothing\" : \"Aguardando \\\"tradução\\\"\"\n}\n"
	for _, name := range []string{"index.json", "main.json"} {
		got, err := os.ReadFile(filepath.Join(dstDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("%s: got %q, want %q", name, got, want)
		}
	}

	// A second run must not overwrite a file that already exists.
	existing := filepath.Join(dstDir, "index.json")
	if err := os.WriteFile(existing, []byte("translated"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := htCreateNewLanguage("fr-FR", message); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(existing)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "translated" {
		t.Fatalf("existing file was overwritten: %q", got)
	}
}

func TestHTNormalizeISOLanguage(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"en-US", "en-US"},
		{"pt-BR", "pt-BR"},
		{"es-ES", "es-ES"},
		{"bh-IN", "bh-IN"},
		{"FR-fr", "fr-FR"},
	}

	for _, test := range tests {
		got, err := htNormalizeISOLanguage(test.input)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", test.input, err)
		}
		if got != test.want {
			t.Fatalf("%s: got %q, want %q", test.input, got, test.want)
		}
	}
}

func TestHTNormalizeISOLanguageRejectsInvalidCodes(t *testing.T) {
	tests := []string{
		"../invalid",
		"english-US",
		"zz-US",
		"en-ZZ",
		"sh-RS",
		"en-XK",
		"en",
	}

	for _, input := range tests {
		if _, err := htNormalizeISOLanguage(input); err == nil {
			t.Fatalf("expected an error for %q", input)
		}
	}
}

func TestHTCreateNewLanguageRejectsInvalidName(t *testing.T) {
	useTempSource(t)

	if err := htCreateNewLanguage("../invalid", "message"); err == nil {
		t.Fatal("expected an error for an invalid language name")
	}
}
