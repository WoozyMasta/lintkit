// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package registry

import (
	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// SnapshotFromProviders builds a deterministic snapshot through the engine registrar.
func SnapshotFromProviders(providers ...lint.Provider) (lint.RegistrySnapshot, error) {
	engine, err := linting.NewEngine(providers...)
	if err != nil {
		return lint.RegistrySnapshot{}, err
	}

	return SnapshotFromEngine(engine)
}

// SnapshotFromEngine exports one engine registry snapshot.
func SnapshotFromEngine(engine *linting.Engine) (lint.RegistrySnapshot, error) {
	if engine == nil {
		return lint.RegistrySnapshot{}, linting.ErrNilEngine
	}

	return engine.Snapshot(), nil
}
