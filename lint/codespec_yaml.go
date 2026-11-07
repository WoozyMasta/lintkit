// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

// MarshalYAML preserves nil and explicitly empty FileKinds slices.
func (spec CodeSpec) MarshalYAML() (any, error) {
	var fileKinds *[]FileKind

	if spec.FileKinds != nil {
		fileKinds = &spec.FileKinds
	}

	return struct {
		Options          any         `yaml:"options,omitempty"`
		Enabled          *bool       `yaml:"enabled,omitempty"`
		ID               string      `yaml:"id,omitempty"`
		Name             string      `yaml:"name,omitempty"`
		Scope            string      `yaml:"scope,omitempty"`
		ScopeDescription string      `yaml:"scope_description,omitempty"`
		Severity         Severity    `yaml:"severity,omitempty"`
		Message          string      `yaml:"message,omitempty"`
		Description      string      `yaml:"description,omitempty"`
		References       []Reference `yaml:"references,omitempty"`
		PublicCode       string      `yaml:"public_code,omitempty"`
		FileKinds        *[]FileKind `yaml:"file_kinds,omitempty"`
		Code             Code        `yaml:"code,omitempty"`
		Deprecated       bool        `yaml:"deprecated,omitempty"`
	}{
		Options:          spec.Options,
		Enabled:          spec.Enabled,
		ID:               spec.ID,
		Name:             spec.Name,
		Scope:            spec.Scope,
		ScopeDescription: spec.ScopeDescription,
		Severity:         spec.Severity,
		Message:          spec.Message,
		Description:      spec.Description,
		References:       spec.References,
		PublicCode:       spec.PublicCode,
		FileKinds:        fileKinds,
		Code:             spec.Code,
		Deprecated:       spec.Deprecated,
	}, nil
}
