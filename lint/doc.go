// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

/*
Package lint defines downstream diagnostic, rule metadata and provider contracts.

Analyzers can register metadata-only rules through [DiagnosticProvider]
and convert native findings without importing the runtime package.
Executable rules implement [RuleRunner] and register through [ProviderFunc].

Rule catalogs use explicit stable names or full IDs.
Options are serializable trees composed of scalar values, []any and map[string]any;
the package validates and detaches these values at ownership boundaries.
*/
package lint
