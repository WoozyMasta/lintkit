// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/woozymasta/lintkit/cmd/lintkit/internal/collector"
	"github.com/woozymasta/lintkit/lint"
)

// collectRegistrySnapshot resolves provider packages and collects rule snapshot.
func collectRegistrySnapshot(
	ctx context.Context,
	options ProviderCollectOptions,
) (lint.RegistrySnapshot, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	snapshot, err := collector.CollectSnapshot(ctx, collector.Options{
		WorkDir:          options.WorkDir,
		CollectorTempDir: options.CollectorTempDir,
		KeepCollector:    options.KeepCollector,
		Modules:          options.Modules,
		Scopes:           options.Scopes,
	})
	if err == nil {
		return snapshot, nil
	}

	if errors.Is(err, collector.ErrNoProviderPackages) {
		return lint.RegistrySnapshot{}, fmt.Errorf(
			"%w; use --module and/or set --workdir to project root",
			err,
		)
	}

	return lint.RegistrySnapshot{}, err
}
