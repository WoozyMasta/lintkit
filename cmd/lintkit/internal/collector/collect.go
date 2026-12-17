// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// CollectSnapshot resolves providers
// and collects their rule metadata into a registry snapshot.
//
// It returns a cancellation error if ctx ends during collection.
func CollectSnapshot(ctx context.Context, options Options) (lint.RegistrySnapshot, error) {
	if ctx == nil {
		return lint.RegistrySnapshot{}, fmt.Errorf("%w: nil context", errProviderCollection)
	}

	if err := ctx.Err(); err != nil {
		return lint.RegistrySnapshot{}, err
	}

	resolvedOptions, err := normalizeOptions(options)
	if err != nil {
		return lint.RegistrySnapshot{}, err
	}

	packages, err := resolvePackages(ctx, resolvedOptions.WorkDir, resolvedOptions.Modules)
	if err != nil {
		return lint.RegistrySnapshot{}, fmt.Errorf("%w: %w", errProviderDiscovery, err)
	}

	payload, err := RunCollector(
		ctx,
		resolvedOptions.WorkDir,
		resolvedOptions.CollectorTempDir,
		resolvedOptions.KeepCollector,
		packages,
	)
	if err != nil {
		return lint.RegistrySnapshot{}, fmt.Errorf("%w: %w", errProviderCollection, err)
	}

	var snapshot lint.RegistrySnapshot

	if err := json.Unmarshal(payload, &snapshot); err != nil {
		return lint.RegistrySnapshot{}, fmt.Errorf(
			"decode collected snapshot: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return lint.RegistrySnapshot{}, err
	}

	return filterSnapshot(snapshot, resolvedOptions.Scopes), nil
}

// ResolvePackages returns unique sorted provider package import paths.
func ResolvePackages(
	workDir string,
	modules []string,
) ([]string, error) {
	return resolvePackages(context.Background(), workDir, modules)
}

// filterSnapshot retains matching rules and their module descriptors in registry order.
func filterSnapshot(snapshot lint.RegistrySnapshot, scopes []string) lint.RegistrySnapshot {
	if len(scopes) == 0 {
		return snapshot
	}

	var filtered lint.RegistrySnapshot

	selected := make(map[string]struct{}, len(scopes))
	for _, scope := range scopes {
		selected[scope] = struct{}{}
	}

	modules := make(map[string]struct{}, len(snapshot.Modules))
	for i := range snapshot.Rules {
		rule := &snapshot.Rules[i]
		if _, ok := selected[rule.Scope]; ok {
			filtered.Rules = append(filtered.Rules, *rule)
			modules[rule.Module] = struct{}{}
		}
	}

	for i := range snapshot.Modules {
		module := &snapshot.Modules[i]
		if _, ok := modules[module.ID]; ok {
			filtered.Modules = append(filtered.Modules, *module)
		}
	}

	return filtered
}

// resolvePackages resolves explicit or build-selected provider package paths.
func resolvePackages(ctx context.Context, workDir string, modules []string) ([]string, error) {
	packages, err := resolveExplicitPackagePaths(ctx, workDir, modules)
	if err != nil {
		return nil, err
	}

	if len(packages) > 0 {
		return packages, nil
	}

	if err := ensureGoModuleInWorkDir(workDir); err != nil {
		return nil, err
	}

	discovered, err := discoverImportPaths(ctx, workDir)
	if err != nil {
		return nil, err
	}

	packages = append(packages, discovered...)
	packages = normalizeModuleImportPaths(packages)

	if len(packages) == 0 {
		return nil, ErrNoProviderPackages
	}

	return packages, nil
}

// discoverImportPaths resolves provider packages from dependency graph.
func discoverImportPaths(ctx context.Context, workDir string) ([]string, error) {
	dependencyPackages, err := listDependencyPackages(ctx, workDir)
	if err != nil {
		return nil, err
	}

	return detectProviderImportPaths(ctx, dependencyPackages)
}
