// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

// serviceDiagnosticsEnabled reports whether service diagnostics are enabled.
func serviceDiagnosticsEnabled(options SnapshotCommandOptions) bool {
	if options.EnableServiceDiagnostics == nil {
		return true
	}

	return *options.EnableServiceDiagnostics
}
