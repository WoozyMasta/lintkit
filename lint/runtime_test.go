// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "testing"

// TestIndexByCode covers index by code behavior.
func TestIndexByCode(t *testing.T) {
	items := []struct {
		Code int
		Name string
	}{{2, "first"}, {1, "other"}, {2, "second"}}
	indexed := IndexByCode(items, func(item struct {
		Code int
		Name string
	}) int {
		return item.Code
	})

	if len(indexed[2]) != 2 || indexed[2][0].Name != "first" || indexed[2][1].Name != "second" {
		t.Fatalf("index=%v", indexed)
	}
}
