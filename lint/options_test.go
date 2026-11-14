// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"errors"
	"strconv"
	"testing"
)

// TestCloneOptionsRejectsOversizedContainersAndCycles
// covers cloning of options rejects oversized containers and cycles.
func TestCloneOptionsRejectsOversizedContainersAndCycles(t *testing.T) {
	if _, err := CloneOptions(make([]any, maxOptionsNodes+1)); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("CloneOptions(oversized list) error=%v, want ErrInvalidOptions", err)
	}

	oversizedMap := make(map[string]any, maxOptionsNodes+1)
	for index := range maxOptionsNodes + 1 {
		oversizedMap[strconv.Itoa(index)] = nil
	}

	if _, err := CloneOptions(oversizedMap); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("CloneOptions(oversized map) error=%v, want ErrInvalidOptions", err)
	}

	cycle := make([]any, 1)
	cycle[0] = cycle

	if _, err := CloneOptions(cycle); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("CloneOptions(cycle) error=%v, want ErrInvalidOptions", err)
	}
}
