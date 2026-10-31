// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

/*
Package registry exports deterministic snapshots from linked providers.

Call [SnapshotFromProviders] when provider packages are already linked into the application.
It uses the same registration and validation path as the runtime engine,
but does not execute rule checks.
*/
package registry
