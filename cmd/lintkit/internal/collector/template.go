// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import _ "embed"

// collectorProgramTemplateText stores embedded go-run helper template.
//
//go:embed templates/main.go.gotmpl
var collectorProgramTemplateText string
