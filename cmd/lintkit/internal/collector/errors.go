// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import "errors"

var (
	// ErrNoProviderPackages indicates empty provider package resolution.
	ErrNoProviderPackages = errors.New("no provider packages resolved")

	// errProviderDiscovery identifies failures while listing provider packages.
	errProviderDiscovery = errors.New("provider discovery failed")

	// errProviderCollection identifies failures while collecting provider data.
	errProviderCollection = errors.New("provider collection failed")

	// errInvalidCollectorTempDir identifies an unusable collector temp directory.
	errInvalidCollectorTempDir = errors.New("invalid collector temporary directory")
)
