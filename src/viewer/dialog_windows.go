//go:build windows

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procFreeConsole = kernel32.NewProc("FreeConsole")
)

func hideConsole() {
	procFreeConsole.Call()
}

// savePDFFile is not available on Windows: the print dialog (which includes
// the "Microsoft Print to PDF" destination) is used as the fallback instead.
func savePDFFile(parent unsafe.Pointer, html, title, base string) string {
	return "unsupported"
}
