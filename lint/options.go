// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

const (
	// maxOptionsDepth bounds nested policy payloads.
	maxOptionsDepth = 128

	// maxOptionsNodes bounds traversal even when input contains cycles.
	maxOptionsNodes = 100000
)

// CloneOptions validates and detaches a serialization-compatible options tree.
func CloneOptions(value any) (any, error) {
	budget := maxOptionsNodes

	return cloneOptionsValue(value, 0, &budget)
}

// cloneOptionsValue recursively clones one supported options value.
func cloneOptionsValue(value any, depth int, budget *int) (any, error) {
	(*budget)--
	if *budget < 0 || depth > maxOptionsDepth {
		return nil, fmt.Errorf("%w: nested tree exceeds limits", ErrInvalidOptions)
	}

	switch item := value.(type) {
	case nil, bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return item, nil

	case float32:
		if math.IsNaN(float64(item)) || math.IsInf(float64(item), 0) {
			return nil, fmt.Errorf("%w: non-finite float", ErrInvalidOptions)
		}

		return item, nil

	case float64:
		if math.IsNaN(item) || math.IsInf(item, 0) {
			return nil, fmt.Errorf("%w: non-finite float", ErrInvalidOptions)
		}

		return item, nil

	case json.Number:
		if !json.Valid([]byte(item)) {
			return nil, fmt.Errorf("%w: malformed json.Number %q", ErrInvalidOptions, item)
		}

		if _, err := parseOptionsNumber(item); err != nil {
			return nil, err
		}

		return item, nil

	case []any:
		if item == nil {
			return []any(nil), nil
		}

		if len(item) > *budget {
			return nil, fmt.Errorf("%w: list exceeds limits", ErrInvalidOptions)
		}

		out := make([]any, len(item))
		for index := range item {
			child, err := cloneOptionsValue(item[index], depth+1, budget)
			if err != nil {
				return nil, fmt.Errorf("index %d: %w", index, err)
			}

			out[index] = child
		}

		return out, nil

	case map[string]any:
		if item == nil {
			return map[string]any(nil), nil
		}

		if len(item) > *budget {
			return nil, fmt.Errorf("%w: object exceeds limits", ErrInvalidOptions)
		}

		out := make(map[string]any, len(item))
		for key, childValue := range item {
			child, err := cloneOptionsValue(childValue, depth+1, budget)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}

			out[key] = child
		}

		return out, nil

	default:
		return nil, fmt.Errorf("%w: unsupported value %T", ErrInvalidOptions, value)
	}
}

// parseOptionsNumber validates a JSON number for callers decoding typed options.
func parseOptionsNumber(value json.Number) (float64, error) {
	parsed, err := strconv.ParseFloat(string(value), 64)
	if err != nil || math.IsInf(parsed, 0) || math.IsNaN(parsed) {
		return 0, fmt.Errorf("%w: malformed json.Number %q", ErrInvalidOptions, value)
	}

	return parsed, nil
}
