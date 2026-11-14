// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package registryio

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// TestReadSnapshotYAMLFromStdin covers read snapshot yaml from stdin behavior.
func TestReadSnapshotYAMLFromStdin(t *testing.T) {
	t.Parallel()

	snapshot, err := ReadSnapshot(
		"-",
		strings.NewReader(`rules:
  - id: module_alpha.rule
    module: module_alpha
    title: Rule
    message: Rule
`),
		errors.New("empty stdin"),
	)
	if err != nil {
		t.Fatalf("ReadSnapshot(yaml stdin) error: %v", err)
	}

	if len(snapshot.Rules) != 1 {
		t.Fatalf("len(snapshot.Rules)=%d, want 1", len(snapshot.Rules))
	}
}

// TestReadSnapshotEmptyStdinError covers read snapshot empty stdin error behavior.
func TestReadSnapshotEmptyStdinError(t *testing.T) {
	t.Parallel()

	emptyErr := errors.New("empty stdin")
	_, err := ReadSnapshot("-", strings.NewReader("   "), emptyErr)

	if !errors.Is(err, emptyErr) {
		t.Fatalf("ReadSnapshot(empty stdin) error=%v, want emptyErr", err)
	}
}

// TestReadSnapshotMetadataRoundTrip verifies module URLs
// and ordered references survive decoding, registry registration,
// and snapshot export in both formats.
func TestReadSnapshotMetadataRoundTrip(t *testing.T) {
	t.Parallel()

	input := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{{
			ID:               "module_alpha",
			DocumentationURL: "https://example.test/module",
		}},
		Rules: []lint.RuleSpec{{
			ID:              "module_alpha.parse.rule",
			Module:          "module_alpha",
			Message:         "Rule",
			Description:     "First line.\nSecond line.",
			DefaultSeverity: lint.SeverityWarning,
			References: []lint.Reference{
				{ID: "language.basics", URL: "https://example.test/first", Title: "First"},
				{URL: "https://example.test/second"},
			},
		}},
	}

	tests := []struct {
		name    string
		marshal func(any) ([]byte, error)
	}{
		{name: "json", marshal: json.Marshal},
		{name: "yaml", marshal: yaml.Marshal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			payload, err := test.marshal(input)
			if err != nil {
				t.Fatalf("marshal input: %v", err)
			}

			decoded, err := ReadSnapshot(
				"-", strings.NewReader(string(payload)), errors.New("empty"),
			)
			if err != nil {
				t.Fatalf("ReadSnapshot() error: %v", err)
			}

			registry := linting.NewRegistry()
			for _, module := range decoded.Modules {
				if err := registry.RegisterModule(module); err != nil {
					t.Fatalf("RegisterModule() error: %v", err)
				}
			}

			if err := registry.RegisterMany(decoded.Rules...); err != nil {
				t.Fatalf("RegisterMany() error: %v", err)
			}

			exported := registry.Snapshot()
			if len(exported.Modules) != 1 ||
				exported.Modules[0].DocumentationURL != input.Modules[0].DocumentationURL {
				t.Fatalf("exported module metadata=%+v", exported.Modules)
			}

			if len(exported.Rules) != 1 {
				t.Fatalf("len(exported.Rules)=%d, want 1", len(exported.Rules))
			}

			if !reflect.DeepEqual(exported.Rules[0].References, input.Rules[0].References) {
				t.Fatalf(
					"exported references=%+v, want %+v",
					exported.Rules[0].References, input.Rules[0].References,
				)
			}

			if exported.Rules[0].Description != input.Rules[0].Description {
				t.Fatalf(
					"exported description=%q, want %q",
					exported.Rules[0].Description, input.Rules[0].Description,
				)
			}

			if _, err := test.marshal(exported); err != nil {
				t.Fatalf("marshal exported snapshot: %v", err)
			}
		})
	}
}
