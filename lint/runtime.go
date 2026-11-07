// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "context"

// RuleContext contains borrowed target input and detached rule options.
type RuleContext struct {
	// Options is a detached copy of the effective serializable rule options.
	Options any

	// Values is borrowed read-only for the duration of Check.
	Values map[string]any

	// Target identifies the subject for this synchronous rule call.
	Target Target

	// Content is borrowed read-only for the duration of Check.
	Content []byte
}

// Target identifies one analysis subject.
type Target struct {
	// RootDir is an optional filesystem root for path resolution.
	RootDir string `json:"root_dir,omitempty" yaml:"root_dir,omitempty"`

	// Path is the caller-provided logical or filesystem target path.
	Path string `json:"path,omitempty" yaml:"path,omitempty"`

	// Kind is the target file kind.
	Kind FileKind `json:"kind,omitempty" yaml:"kind,omitempty"`

	// IsDir reports whether Path identifies a directory.
	IsDir bool `json:"is_dir,omitempty" yaml:"is_dir,omitempty"`
}

// DiagnosticEmit accepts one diagnostic synchronously during RuleRunner.Check.
// Runners must not retain or call it after Check returns.
type DiagnosticEmit func(diagnostic Diagnostic)

// RuleRunner executes one rule against one runtime context.
type RuleRunner interface {
	// RuleSpec returns stable metadata descriptor for this rule.
	RuleSpec() RuleSpec

	// Check runs one rule and emits zero or more diagnostics.
	Check(ctx context.Context, run *RuleContext, emit DiagnosticEmit) error
}

// IndexByCode groups items by code and preserves their input order per code.
func IndexByCode[T any, Code comparable](items []T, codeOf func(item T) Code) map[Code][]T {
	if len(items) == 0 || codeOf == nil {
		return nil
	}

	indexed := make(map[Code][]T)

	for _, item := range items {
		code := codeOf(item)
		indexed[code] = append(indexed[code], item)
	}

	return indexed
}
