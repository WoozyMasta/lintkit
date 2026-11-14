// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package registry

import (
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// ExampleSnapshotFromProviders demonstrates snapshot from providers usage.
func ExampleSnapshotFromProviders() {
	provider := lint.ProviderFunc(func(registrar lint.Registrar) error {
		if err := registrar.RegisterModule(lint.ModuleSpec{ID: "example"}); err != nil {
			return err
		}

		return registrar.RegisterDiagnostics(lint.RuleSpec{
			ID:      "example.rule",
			Module:  "example",
			Message: "example finding",
		})
	})

	snapshot, err := SnapshotFromProviders(provider)
	if err != nil {
		fmt.Println("error:", err)

		return
	}

	fmt.Println(snapshot.Rules[0].ID)

	// Output: example.rule
}
