// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "testing"

// TestBuildRuleID covers construction of rule id.
func TestBuildRuleID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		module      string
		scope       string
		description string
		fallback    Code
		want        string
	}{
		{
			name:        "scope and description",
			module:      "rvcfg",
			scope:       "parse",
			description: "expected value",
			fallback:    2016,
			want:        "rvcfg.parse.expected-value",
		},
		{
			name:        "fallback code",
			module:      "pofile",
			scope:       "lint",
			description: "",
			fallback:    2001,
			want:        "pofile.lint.rule-2001",
		},
		{
			name:        "description starts digit",
			module:      "module_alpha",
			scope:       "stage",
			description: "123 value",
			fallback:    1001,
			want:        "module_alpha.stage.rule-123-value",
		},
		{
			name:        "non ascii description fallback",
			module:      "module_alpha",
			scope:       "parse",
			description: "неожиданная ошибка",
			fallback:    2002,
			want:        "module_alpha.parse.rule-2002",
		},
		{
			name:        "short description fallback",
			module:      "module_alpha",
			scope:       "parse",
			description: "ab",
			fallback:    2003,
			want:        "module_alpha.parse.rule-2003",
		},
		{
			name:        "separator collapse",
			module:      "module_alpha",
			scope:       "parse",
			description: "a   ---   b",
			fallback:    0,
			want:        "module_alpha.parse.a-b",
		},
		{
			name:        "empty inputs",
			module:      "",
			scope:       "",
			description: "",
			fallback:    0,
			want:        "module.rule",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := BuildRuleID(tc.module, tc.scope, tc.description, tc.fallback)
			if got != tc.want {
				t.Fatalf("BuildRuleID()=%q, want %q", got, tc.want)
			}
		})
	}
}
