// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import (
	"bytes"
	"fmt"
	"text/template"
)

// BuildCollectorProgram renders helper source for provider collection.
func BuildCollectorProgram(packages []string) ([]byte, error) {
	var output bytes.Buffer

	parsedTemplate, err := template.New("provider_collector_program").Parse(collectorProgramTemplateText)
	if err != nil {
		return nil, fmt.Errorf("%w: parse template: %w", errProviderCollection, err)
	}

	if err := parsedTemplate.Execute(&output, packages); err != nil {
		return nil, fmt.Errorf("%w: execute template: %w", errProviderCollection, err)
	}

	return output.Bytes(), nil
}
