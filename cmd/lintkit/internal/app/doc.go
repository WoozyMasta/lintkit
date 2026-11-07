// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

// Package app runs lintkit CLI workflows for provider collection,
// snapshot rendering, documentation, and schema generation.
package app

import (
	"fmt"
	"strings"

	"github.com/woozymasta/lintkit/cmd/lintkit/internal/registryio"
)

// RunDoc renders markdown documentation from one registry snapshot input.
func (runner *Runner) RunDoc(
	inputPath string,
	outputPath string,
	flags DocCommandOptions,
) error {
	snapshot, err := registryio.ReadSnapshot(
		inputPath,
		runner.Stdin,
		errEmptyStdinSnapshot,
	)
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}

	rendered, warnings, err := renderSnapshot(snapshot, renderOptions{
		Format:              "markdown",
		TemplateName:        strings.TrimSpace(flags.Markdown.TemplateName),
		TemplatePath:        strings.TrimSpace(flags.Markdown.TemplatePath),
		DocumentTitle:       strings.TrimSpace(flags.Markdown.DocumentTitle),
		DocumentDescription: strings.TrimSpace(flags.Markdown.DocumentDescription),
		ExampleFormat:       strings.ToLower(strings.TrimSpace(flags.Markdown.ExampleFormat)),
		TOCMode:             strings.ToLower(strings.TrimSpace(flags.Markdown.TOCMode)),
		WrapWidth:           flags.Markdown.WrapWidth,
	})
	if err != nil {
		return err
	}

	for _, warning := range warnings {
		_, _ = fmt.Fprintf(runner.Stderr, "warning: %s\n", warning)
	}

	outputPath = strings.TrimSpace(outputPath)
	if flags.Check {
		if outputPath == "" || outputPath == "-" {
			return errCheckRequiresOutputPath
		}

		return checkOutput(rendered, outputPath)
	}

	if outputPath == "" || outputPath == "-" {
		if _, err := runner.Stdout.Write(rendered); err != nil {
			return fmt.Errorf("write rendered output to stdout: %w", err)
		}

		return nil
	}

	if err := writeOutput(outputPath, rendered); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(runner.Stderr, "written %s (%d bytes)\n", outputPath, len(rendered))

	return nil
}
