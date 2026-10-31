// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

import (
	"context"
	"io"
)

// Runner executes CLI operations with custom IO streams.
type Runner struct {
	Context context.Context // Optional cancellation context; nil uses context.Background.
	Stdin   io.Reader       // Supplies input to commands that read registry snapshots.
	Stdout  io.Writer       // Receives rendered output.
	Stderr  io.Writer       // Receives warnings, diagnostics, and errors.
}

// MarkdownRenderOptions groups markdown template and layout options.
type MarkdownRenderOptions struct {
	TemplateName        string // Selects the built-in markdown template.
	TemplatePath        string // Overrides the built-in template with a file.
	DocumentTitle       string // Replaces the rendered document title.
	DocumentDescription string // Replaces the rendered document description.
	ExampleFormat       string // Adds a policy example in JSON or YAML.
	TOCMode             string // Controls table-of-contents rendering.
	WrapWidth           int    // Sets the wrap width for plain text fields.
}

// ProviderCollectOptions groups provider collection input.
type ProviderCollectOptions struct {
	WorkDir          string   // Root directory used for provider discovery.
	CollectorTempDir string   // Directory for generated collector source; empty uses system temp.
	Modules          []string // Explicit provider package import paths.
	Scopes           []string // Optional provider scope filters.
	KeepCollector    bool     // Retains generated source after collection.
}

// SnapshotCommandOptions groups snapshot output behavior.
type SnapshotCommandOptions struct {
	EnableServiceDiagnostics *bool  // Overrides the default service diagnostics setting when non-nil.
	Format                   string // Selects JSON or YAML output; empty infers from the output path.
	Check                    bool   // Compares rendered output with the existing output file.
}

// DocCommandOptions groups markdown doc behavior.
type DocCommandOptions struct {
	Markdown MarkdownRenderOptions // Controls markdown template and layout.
	Check    bool                  // Compares rendered output with the existing output file.
}

// SchemaCommandOptions groups policy schema output behavior.
type SchemaCommandOptions struct {
	Format   string   // Selects JSON or YAML output; empty infers from the output path.
	Selector []string // Selects which policy selector kinds appear in the schema enum.
	Check    bool     // Compares rendered output with the existing output file.
}

// renderOptions stores normalized render behavior.
type renderOptions struct {
	Format              string // Selects the serialized or rendered output format.
	TemplateName        string // Selects the built-in markdown template.
	TemplatePath        string // Overrides the built-in template with a file.
	DocumentTitle       string // Replaces the rendered document title.
	DocumentDescription string // Replaces the rendered document description.
	ExampleFormat       string // Adds a policy example in JSON or YAML.
	TOCMode             string // Controls table-of-contents rendering.
	WrapWidth           int    // Sets the wrap width for plain text fields.
	Pretty              bool   // Enables indented JSON output.
}
