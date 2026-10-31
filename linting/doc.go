// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

/*
Package linting builds immutable policy profiles and executes lint engines.

Pass explicit [lint.Provider] values to [NewEngine].
The engine validates and snapshots provider metadata before returning.
Compile policy once with [Engine.Compile] or [Engine.CompileConfig], prepare one target,
convert analyzer findings, and apply policy through the engine-owned profile.

Configuration diagnostics belong to the profile
and are read separately from source findings.
Applications own target discovery,
analyzer coverage and concurrency across independent prepared runs.
*/
package linting
