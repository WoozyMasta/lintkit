// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package render

import (
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// TestSnapshotRendersModuleURLAndOrderedReferences checks all built-in styles.
func TestSnapshotRendersModuleURLAndOrderedReferences(t *testing.T) {
	t.Parallel()

	snapshot := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{{
			ID:               "module_alpha",
			DocumentationURL: "javascript:alert('module')",
		}},
		Rules: []lint.RuleSpec{{
			ID:              "module_alpha.parse.rule",
			Module:          "module_alpha",
			Scope:           "parse",
			Message:         "Rule",
			DefaultSeverity: lint.SeverityWarning,
			References: []lint.Reference{
				{ID: "language.basics"},
				{URL: "https://example.test/reference"},
				{
					ID:    "security`ref",
					URL:   "data:text/html,<script>alert(1)</script>",
					Title: "quoted \"title\" | [docs]\n& more",
				},
			},
		}},
	}

	for _, style := range []string{"list", "table", "html"} {
		t.Run(style, func(t *testing.T) {
			t.Parallel()

			output, err := Snapshot(snapshot, Options{TemplateName: style})
			if err != nil {
				t.Fatalf("Snapshot() error: %v", err)
			}

			text := string(output)

			if strings.Count(text, "javascript:alert") != 1 {
				t.Fatalf(
					"module URL occurrence count=%d, output:\n%s",
					strings.Count(text, "javascript:alert"), text,
				)
			}

			first := strings.Index(text, "language.basics")
			second := strings.Index(text, "https://example.test/reference")
			third := strings.Index(text, "security")

			if first < 0 || second <= first || third <= second {
				t.Fatalf("references missing or out of order: %d, %d, %d\n%s", first, second, third, text)
			}

			groupedReference := "  * ID: " + markdownCodeSpan("security`ref") +
				"; URL: " + markdownCodeSpan("data:text/html,<script>alert(1)</script>") +
				"; Title: " + markdownCodeSpan("quoted \"title\" | [docs]\n& more")
			if style != "html" && !strings.Contains(text, groupedReference) {
				t.Fatalf("Markdown fields were not grouped by reference:\n%s", text)
			}

			if strings.Contains(text, `href="javascript:`) ||
				strings.Contains(text, `href="data:`) {
				t.Fatalf("unsafe reference rendered as a link:\n%s", text)
			}

			if style == "html" {
				if !strings.Contains(text, "data:text/html,&lt;script&gt;alert(1)&lt;/script&gt;") {
					t.Fatalf("HTML reference was not escaped:\n%s", text)
				}

				if !strings.Contains(text, "quoted &#34;title&#34; | [docs]") ||
					!strings.Contains(text, "&amp; more") {
					t.Fatalf("HTML title was not escaped:\n%s", text)
				}
			} else if !strings.Contains(text, "data:text/html,<script>alert(1)</script>") {
				t.Fatalf("Markdown reference was not displayed literally:\n%s", text)
			}
		})
	}
}

// TestSampleRuleSelectorsOmitServiceRules covers sample rule selectors omit service rules behavior.
func TestSampleRuleSelectorsOmitServiceRules(t *testing.T) {
	t.Parallel()

	serviceSnapshot := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{linting.ServiceModuleSpec()},
		Rules:   linting.ServiceRuleSpecs(),
	}
	if got := sampleRuleSelectors(serviceSnapshot); got != (sampleSelectors{}) {
		t.Fatalf("service-only sample selectors=%+v, want empty", got)
	}

	serviceSnapshot.Modules = append(serviceSnapshot.Modules, lint.ModuleSpec{ID: "empty_module"})
	serviceSnapshot.Modules = append(serviceSnapshot.Modules, lint.ModuleSpec{ID: "module_alpha"})
	serviceSnapshot.Rules = append(serviceSnapshot.Rules, lint.RuleSpec{
		ID:      "module_alpha.parse.rule",
		Module:  "module_alpha",
		Scope:   "parse",
		Code:    "ALPHA1001",
		Message: "Rule.",
	})
	want := sampleSelectors{
		Module: "module_alpha.*",
		Scope:  "module_alpha.parse.*",
		Code:   "ALPHA1001",
		RuleID: "module_alpha.parse.rule",
	}

	if got := sampleRuleSelectors(serviceSnapshot); got != want {
		t.Fatalf("sample selectors=%+v, want %+v", got, want)
	}
}
