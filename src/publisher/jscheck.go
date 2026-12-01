// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// htFindHostTool looks for an external tool first in PATH and then in the
// standard Go binary directory (~/go/bin). The returned string is a path that
// can be passed straight to exec.Command.
func htFindHostTool(name string) (string, bool) {
	if found, err := exec.LookPath(name); err == nil && htIsExecutable(found) {
		return found, true
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.Getenv("HOME")
	}
	if home != "" {
		candidate := filepath.Join(home, "go", "bin", name)
		if runtime.GOOS == "windows" && filepath.Ext(candidate) == "" {
			candidate += ".exe"
		}
		if htIsExecutable(candidate) {
			return candidate, true
		}
	}

	return "", false
}

// htIsExecutable reports whether path is an existing, executable file.
func htIsExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode().Perm()&0111 != 0
}

// htCollectJSFiles reproduces the file list built in js/README.md with
// `ls js/*.js src/js/*.js`. Paths are relative to the repository root so the
// commands can be run from there, exactly as documented.
func htCollectJSFiles(rootDir string) []string {
	// The directories are literal, so read them directly instead of passing
	// their paths to filepath.Glob (which would interpret metacharacters in
	// rootDir as part of the pattern).
	dirs := []string{
		filepath.Join(rootDir, "js"),
		filepath.Join(rootDir, "src", "js"),
	}

	var files []string
	seen := make(map[string]bool)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".js") {
				continue
			}
			match := filepath.Join(dir, entry.Name())
			rel, err := filepath.Rel(rootDir, match)
			if err != nil {
				continue
			}
			rel = filepath.ToSlash(rel)
			if !seen[rel] {
				seen[rel] = true
				files = append(files, rel)
			}
		}
	}
	sort.Strings(files)
	return files
}

// htWriteJSFileList writes the file list consumed by JSHunter's -l option.
// The file is replaced on every run so stale entries from a previous analysis
// cannot be picked up.
func htWriteJSFileList(rootDir string, files []string) (string, error) {
	listPath := filepath.Join(rootDir, "list.txt")
	var content strings.Builder
	for _, file := range files {
		content.WriteString(file)
		content.WriteString("\n")
	}
	if err := os.WriteFile(listPath, []byte(content.String()), 0644); err != nil {
		return "", err
	}
	return listPath, nil
}

// htRunSemgrep runs the Semgrep command from js/README.md. Semgrep can return
// a non-zero status when it finds issues; this is reported but never fatal so
// the developer can review and fix the findings.
func htRunSemgrep(rootDir, toolPath string) {
	fmt.Printf("Running: %s --config auto js src/js\n", toolPath)
	cmd := exec.Command(toolPath, "--config", "auto", "js", "src/js")
	cmd.Dir = rootDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: semgrep reported an error or findings: %v\n", err)
	}
}

// htRunJSHunter runs the JSHunter command from js/README.md, saving its report
// to `out` in the repository root while also showing it on the console.
func htRunJSHunter(rootDir, toolPath, listPath string) {
	reportPath := filepath.Join(rootDir, "out")
	report, err := os.OpenFile(reportPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: cannot create %s: %v\n", reportPath, err)
		return
	}
	defer report.Close()

	listName := filepath.Base(listPath)
	fmt.Printf("Running: %s -d -m -e -s -x -P -g -F -B -L -l %s > out\n", toolPath, listName)
	cmd := exec.Command(toolPath, "-d", "-m", "-e", "-s", "-x", "-P", "-g", "-F", "-B", "-L", "-l", listName)
	cmd.Dir = rootDir
	cmd.Stdout = io.MultiWriter(os.Stdout, report)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: jshunter reported an error or findings: %v\n", err)
	}
	fmt.Printf("JSHunter report saved to %s\n", reportPath)
}

// htJSCheck implements the optional JavaScript reliability checks described in
// js/README.md. Tools that are not installed are skipped with an informational
// message; findings from the tools are only reported, never fatal.
func htJSCheck() {
	rootDir := filepath.Clean(CFG.SrcPath)

	fmt.Println("JavaScript source code checks (see js/README.md)")
	fmt.Println(strings.Repeat("=", 60))

	semgrepPath, hasSemgrep := htFindHostTool("semgrep")
	if hasSemgrep {
		fmt.Printf("semgrep found at %s\n", semgrepPath)
		htRunSemgrep(rootDir, semgrepPath)
	} else {
		fmt.Println("semgrep not found in PATH or ~/go/bin; skipping. Install it with 'pip install semgrep'.")
	}

	jshunterPath, hasJSHunter := htFindHostTool("jshunter")
	if hasJSHunter {
		fmt.Printf("jshunter found at %s\n", jshunterPath)
		files := htCollectJSFiles(rootDir)
		if len(files) == 0 {
			fmt.Fprintln(os.Stderr, "WARNING: no JavaScript files found in js/ or src/js/; skipping jshunter.")
		} else {
			listPath, err := htWriteJSFileList(rootDir, files)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ERROR: cannot write the jshunter file list: %v\n", err)
			} else {
				htRunJSHunter(rootDir, jshunterPath, listPath)
			}
		}
	} else {
		fmt.Println("jshunter not found in PATH or ~/go/bin; skipping. Install it with 'go install -v github.com/cc1a2b/jshunter/cmd/jshunter@latest'.")
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("Review any reported finding and fix it before opening a pull request.")
	fmt.Println("Done.")
}
