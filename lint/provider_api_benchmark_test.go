// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"context"
	"fmt"
	"testing"
)

// BenchmarkDiagnosticProviderConvert compares conversion
// with rule references present and absent across sparse
// and larger native finding batches.
func BenchmarkDiagnosticProviderConvert(b *testing.B) {
	for _, referenceCount := range []int{0, 2} {
		for _, itemCount := range []int{0, 1, 128} {
			name := fmt.Sprintf("references_%d/items_%d", referenceCount, itemCount)
			b.Run(name, func(b *testing.B) {
				references := make([]Reference, referenceCount)
				for index := range references {
					references[index] = Reference{
						ID:    fmt.Sprintf("reference.%d", index),
						URL:   fmt.Sprintf("https://example.test/reference/%d", index),
						Title: fmt.Sprintf("Reference %d", index),
					}
				}

				provider, err := NewDiagnosticProvider(
					CodeCatalogConfig{Module: "benchmark", CodePrefix: "BENCH"},
					[]CodeSpec{{
						Code:       1,
						Name:       "issue",
						Message:    "issue",
						References: references,
					}},
					func(int) (Code, Diagnostic) {
						return 1, Diagnostic{Message: "issue"}
					},
				)
				if err != nil {
					b.Fatal(err)
				}

				items := make([]int, itemCount)
				ctx := context.Background()

				b.ReportAllocs()
				b.ResetTimer()

				for range b.N {
					if _, err := provider.Convert(ctx, items); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
