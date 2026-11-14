// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "testing"

// TestNewCodeSpec covers new code spec behavior.
func TestNewCodeSpec(t *testing.T) {
	t.Parallel()

	spec := NewCodeSpec(CodeSpec{
		Code:     1001,
		Scope:    "parse",
		Name:     "sample",
		Severity: SeverityWarning,
		Message:  "sample",
	})
	if spec.Code != 1001 {
		t.Fatalf("unexpected code: %d", spec.Code)
	}

	if spec.Scope != "parse" {
		t.Fatalf("unexpected scope: %q", spec.Scope)
	}

	if spec.Severity != SeverityWarning {
		t.Fatalf("unexpected severity: %q", spec.Severity)
	}

	if spec.Message != "sample" {
		t.Fatalf("unexpected message: %q", spec.Message)
	}
}

// TestNewCodeSpecWithOptions covers new code spec with options behavior.
func TestNewCodeSpecWithOptions(t *testing.T) {
	t.Parallel()

	spec := NewCodeSpec(
		CodeSpec{
			Code:      1002,
			Scope:     "validate",
			Name:      "sample-options",
			Severity:  SeverityError,
			Message:   "sample options",
			FileKinds: []FileKind{"alpha.cfg", "alpha.cfg", "beta.cfg"},
		},
	)
	spec = WithCodeEnabled(spec, false)
	spec = WithCodeSeverity(spec, SeverityWarning)
	spec = WithCodeOptions(spec, map[string]any{
		"allow_list": []string{"foo", "bar"},
	})
	spec.Deprecated = true
	spec.Description = "Longer code description."

	if spec.Enabled == nil || *spec.Enabled {
		t.Fatal("unexpected enabled flag, want false")
	}

	options, ok := spec.Options.(map[string]any)
	if !ok {
		t.Fatalf("unexpected options type: %T", spec.Options)
	}

	if len(options) != 1 {
		t.Fatalf("unexpected options size: %d", len(options))
	}

	if spec.Description != "Longer code description." {
		t.Fatalf("unexpected description: %q", spec.Description)
	}

	if len(spec.FileKinds) != 3 {
		t.Fatalf("unexpected file kinds size: %d", len(spec.FileKinds))
	}

	if !spec.Deprecated {
		t.Fatal("unexpected deprecated flag, want true")
	}
}

// TestSeverityCodeSpecHelpers covers severity code spec helpers behavior.
func TestSeverityCodeSpecHelpers(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		got      CodeSpec
		severity Severity
	}{
		{
			name:     "error",
			got:      ErrorCodeSpec(1010, "lex", "err", "err"),
			severity: SeverityError,
		},
		{
			name:     "warning",
			got:      WarningCodeSpec(1011, "parse", "warn", "warn"),
			severity: SeverityWarning,
		},
		{
			name:     "info",
			got:      InfoCodeSpec(1012, "analyze", "info", "info"),
			severity: SeverityInfo,
		},
		{
			name:     "notice",
			got:      NoticeCodeSpec(1013, "post", "note", "note"),
			severity: SeverityNotice,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if tc.got.Severity != tc.severity {
				t.Fatalf(
					"unexpected severity: got %q want %q",
					tc.got.Severity,
					tc.severity,
				)
			}
		})
	}

	cases[0].got.Enabled = boolPtr(false)
	if cases[0].got.Enabled == nil || *cases[0].got.Enabled {
		t.Fatal("CodeSpec enabled setter fallback failed")
	}
}
