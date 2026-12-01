// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeFakeTool(t *testing.T, path string) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$HT_TOOL_LOG\"\npwd >> \"$HT_TOOL_LOG\"\necho finding\n"
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestHTFindHostTool(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tool uses a POSIX shell script and a Unix home directory")
	}

	home := t.TempDir()
	goBin := filepath.Join(home, "go", "bin")
	if err := os.MkdirAll(goBin, 0755); err != nil {
		t.Fatal(err)
	}
	goTool := filepath.Join(goBin, "jshunter")
	if err := os.WriteFile(goTool, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}

	emptyPath := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", emptyPath)

	got, ok := htFindHostTool("jshunter")
	if !ok || got != goTool {
		t.Fatalf("expected tool in ~/go/bin (%s), got %q, found=%v", goTool, got, ok)
	}

	// PATH has priority over ~/go/bin.
	pathTool := filepath.Join(emptyPath, "jshunter")
	if err := os.WriteFile(pathTool, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	got, ok = htFindHostTool("jshunter")
	if !ok || got != pathTool {
		t.Fatalf("expected tool in PATH (%s), got %q, found=%v", pathTool, got, ok)
	}

	// A non-executable file is not considered a usable tool.
	if err := os.Chmod(pathTool, 0644); err != nil {
		t.Fatal(err)
	}
	otherHome := t.TempDir()
	t.Setenv("HOME", otherHome)
	if _, ok := htFindHostTool("jshunter"); ok {
		t.Fatal("non-executable tool must be ignored")
	}
}

func TestHTCollectAndWriteJSFiles(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"js", "src/js"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"js/b.js", "js/a.js", "js/notes.txt", "src/js/c.js"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}

	got := htCollectJSFiles(dir)
	want := []string{"js/a.js", "js/b.js", "src/js/c.js"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("htCollectJSFiles() = %v, want %v", got, want)
	}

	listPath, err := htWriteJSFileList(dir, got)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "js/a.js\njs/b.js\nsrc/js/c.js\n" {
		t.Fatalf("unexpected list.txt content: %q", content)
	}
}

func TestHTRunChecksUseDocumentedCommands(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tool uses a POSIX shell script")
	}

	dir := t.TempDir()
	logPath := filepath.Join(dir, "args.log")
	t.Setenv("HT_TOOL_LOG", logPath)
	tool := filepath.Join(dir, "tool")
	writeFakeTool(t, tool)

	htRunSemgrep(dir, tool)
	semgrepArgs, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(semgrepArgs) != "--config\nauto\njs\nsrc/js\n"+dir+"\n" {
		t.Fatalf("unexpected semgrep invocation:\n%s", semgrepArgs)
	}

	htRunJSHunter(dir, tool, filepath.Join(dir, "list.txt"))
	jshunterArgs, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "-d\n-m\n-e\n-s\n-x\n-P\n-g\n-F\n-B\n-L\n-l\nlist.txt\n" + dir + "\n"
	if string(jshunterArgs) != want {
		t.Fatalf("unexpected jshunter invocation:\n%s\nwant:\n%s", jshunterArgs, want)
	}

	report, err := os.ReadFile(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(report), "finding") {
		t.Fatalf("jshunter report was not saved to out: %q", report)
	}
}

func TestHTJSCheckWithAvailableTools(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tools use POSIX shell scripts")
	}

	root := useTempSource(t)
	for _, sub := range []string{"js", "src/js"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "js", "a.js"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "js", "b.js"), nil, 0644); err != nil {
		t.Fatal(err)
	}

	toolsDir := t.TempDir()
	logPath := filepath.Join(toolsDir, "args.log")
	t.Setenv("HT_TOOL_LOG", logPath)
	writeFakeTool(t, filepath.Join(toolsDir, "semgrep"))
	writeFakeTool(t, filepath.Join(toolsDir, "jshunter"))
	t.Setenv("PATH", toolsDir)
	t.Setenv("HOME", t.TempDir())

	htJSCheck()

	list, err := os.ReadFile(filepath.Join(root, "list.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(list) != "js/a.js\nsrc/js/b.js\n" {
		t.Fatalf("unexpected list.txt content: %q", list)
	}
	if _, err := os.Stat(filepath.Join(root, "out")); err != nil {
		t.Fatalf("jshunter report was not created: %v", err)
	}
}
