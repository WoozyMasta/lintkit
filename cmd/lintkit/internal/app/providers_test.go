// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/woozymasta/lintkit/cmd/lintkit/internal/collector"
)

// TestCollectRegistrySnapshotNoProviders checks the empty-discovery error mapping.
func TestCollectRegistrySnapshotNoProviders(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	goModPath := filepath.Join(workDir, "go.mod")
	goModText := "module example.com/test\n\ngo 1.25.0\n"

	if err := os.WriteFile(goModPath, []byte(goModText), 0o600); err != nil {
		t.Fatalf("WriteFile(go.mod) error: %v", err)
	}

	writeFixtureWorkspace(t, workDir)

	_, err := collectRegistrySnapshot(context.Background(), ProviderCollectOptions{
		WorkDir: workDir,
	})
	if !errors.Is(err, collector.ErrNoProviderPackages) {
		t.Fatalf("collectRegistrySnapshot() error=%v, want collector.ErrNoProviderPackages", err)
	}
}

// TestCollectRegistrySnapshotProviderCollectionFailure checks the collection error mapping.
func TestCollectRegistrySnapshotProviderCollectionFailure(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	goModPath := filepath.Join(workDir, "go.mod")
	goModText := "module example.com/test\n\ngo 1.25.0\n"

	if err := os.WriteFile(goModPath, []byte(goModText), 0o600); err != nil {
		t.Fatalf("WriteFile(go.mod) error: %v", err)
	}

	writeFixtureWorkspace(t, workDir)

	_, err := collectRegistrySnapshot(context.Background(), ProviderCollectOptions{
		WorkDir: workDir,
		Modules: []string{"not a valid import"},
	})
	if err == nil {
		t.Fatal("collectRegistrySnapshot(invalid module) error=nil, want collection error")
	}
}

// writeFixtureWorkspace keeps temporary fixture modules independent of parent go.work files.
func writeFixtureWorkspace(t *testing.T, root string) {
	t.Helper()

	path := filepath.Join(root, "go.work")
	contents := "go 1.25.0\n\nuse .\n"

	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("WriteFile(go.work) error: %v", err)
	}
}
