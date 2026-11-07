// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestCodeSpecFileKindsJSONYAMLRoundTripPreservesThreeStates checks catalog semantics.
func TestCodeSpecFileKindsJSONYAMLRoundTripPreservesThreeStates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		jsonInput string
		yamlInput string
		wantKinds []FileKind
		wantNil   bool
	}{
		{
			name:      "omitted",
			jsonInput: `{"code":1,"name":"rule","message":"Rule."}`,
			yamlInput: "code: 1\nname: rule\nmessage: Rule.\n",
			wantNil:   true,
		},
		{
			name:      "null",
			jsonInput: `{"code":1,"name":"rule","message":"Rule.","file_kinds":null}`,
			yamlInput: "code: 1\nname: rule\nmessage: Rule.\nfile_kinds: null\n",
			wantNil:   true,
		},
		{
			name:      "empty",
			jsonInput: `{"code":1,"name":"rule","message":"Rule.","file_kinds":[]}`,
			yamlInput: "code: 1\nname: rule\nmessage: Rule.\nfile_kinds: []\n",
			wantKinds: []FileKind{},
		},
		{
			name:      "populated",
			jsonInput: `{"code":1,"name":"rule","message":"Rule.","file_kinds":["source.other"]}`,
			yamlInput: "code: 1\nname: rule\nmessage: Rule.\nfile_kinds:\n  - source.other\n",
			wantKinds: []FileKind{"source.other"},
		},
	}

	for _, format := range []string{"json", "yaml"} {
		for _, test := range tests {
			t.Run(format+"/"+test.name, func(t *testing.T) {
				t.Parallel()

				var (
					row CodeSpec
					err error
				)

				if format == "json" {
					err = json.Unmarshal([]byte(test.jsonInput), &row)
				} else {
					err = yaml.Unmarshal([]byte(test.yamlInput), &row)
				}

				if err != nil {
					t.Fatalf("unmarshal input: %v", err)
				}

				if (row.FileKinds == nil) != test.wantNil ||
					!reflect.DeepEqual(row.FileKinds, test.wantKinds) {
					t.Fatalf(
						"decoded FileKinds=%#v, want %#v (nil=%t)",
						row.FileKinds, test.wantKinds, test.wantNil,
					)
				}

				catalog, err := NewCodeCatalog(CodeCatalogConfig{
					Module:     "module_alpha",
					CodePrefix: "ALPHA",
					FileKinds:  []FileKind{"source.cfg"},
				}, []CodeSpec{row})
				if err != nil {
					t.Fatalf("NewCodeCatalog() error: %v", err)
				}

				rule, ok := catalog.Rule(1)
				if !ok {
					t.Fatal("Rule(1) not found")
				}

				wantEffective := test.wantKinds
				if test.wantNil {
					wantEffective = []FileKind{"source.cfg"}
				}

				if !reflect.DeepEqual(rule.FileKinds, wantEffective) {
					t.Fatalf("catalog Rule.FileKinds=%#v, want %#v", rule.FileKinds, wantEffective)
				}

				var encoded []byte

				if format == "json" {
					encoded, err = json.Marshal(row)
				} else {
					encoded, err = yaml.Marshal(row)
				}

				if err != nil {
					t.Fatalf("marshal row: %v", err)
				}

				var roundTripped CodeSpec

				if format == "json" {
					err = json.Unmarshal(encoded, &roundTripped)
				} else {
					err = yaml.Unmarshal(encoded, &roundTripped)
				}

				if err != nil {
					t.Fatalf("unmarshal round-trip: %v", err)
				}

				if (roundTripped.FileKinds == nil) != test.wantNil ||
					!reflect.DeepEqual(roundTripped.FileKinds, test.wantKinds) {
					t.Fatalf(
						"round-trip FileKinds=%#v, want %#v (nil=%t); payload=%s",
						roundTripped.FileKinds, test.wantKinds, test.wantNil, encoded,
					)
				}
			})
		}
	}
}
