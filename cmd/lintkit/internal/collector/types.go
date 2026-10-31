// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

// Options stores provider collection input.
type Options struct {
	// WorkDir is go toolchain working directory. Defaults to ".".
	WorkDir string

	// CollectorTempDir stores optional directory for generated collector source.
	// Empty value means system temporary directory.
	CollectorTempDir string

	// Modules is explicit provider package import list.
	Modules []string

	// Scopes selects provider rules by rule scope tokens.
	Scopes []string

	// KeepCollector keeps generated collector source file for diagnostics.
	KeepCollector bool
}

// collectorImport stores one generated provider import entry.
type collectorImport struct {
	// Alias stores deterministic generated import alias.
	Alias string

	// Path stores provider package import path.
	Path string
}

// collectorTemplateData stores template input for collector source.
type collectorTemplateData struct {
	// Imports stores generated provider package imports.
	Imports []collectorImport

	// Scopes stores normalized scope filter tokens.
	Scopes []string
}

// listedPackage stores minimal go list package payload used by discovery.
type listedPackage struct {
	// ImportPath stores package import path.
	ImportPath string

	// Dir stores absolute package directory path.
	Dir string

	// GoFiles stores package .go file basenames, without _test.go files.
	GoFiles []string

	// CgoFiles stores compiler-selected files that import "C".
	CgoFiles []string

	// Standard reports whether package belongs to Go standard library.
	Standard bool
}
