// SPDX-License-Identifier: MIT
// Copyright (c) 2026 WoozyMasta
// Source: github.com/woozymasta/lintkit

package lint

import "testing"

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
