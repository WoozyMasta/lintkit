// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package render

import _ "embed"

// markdownListTemplate contains the built-in list-style documentation template.
//
//go:embed templates/list.gotmpl
var markdownListTemplate string

// markdownTableTemplate contains the built-in table-style documentation template.
//
//go:embed templates/table.gotmpl
var markdownTableTemplate string

// markdownHTMLTemplate contains the built-in HTML documentation template.
//
//go:embed templates/html.gotmpl
var markdownHTMLTemplate string
