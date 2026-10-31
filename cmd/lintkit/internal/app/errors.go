// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

import "errors"

var (
	// errCheckRequiresOutputPath identifies --check without a file output path.
	errCheckRequiresOutputPath = errors.New("--check requires output file path")

	// errEmptyStdinSnapshot identifies an empty snapshot read from stdin.
	errEmptyStdinSnapshot = errors.New("read stdin: empty input")

	// errInvalidSchemaRefPath identifies unresolved local schema references.
	errInvalidSchemaRefPath = errors.New("invalid schema ref path")
)
