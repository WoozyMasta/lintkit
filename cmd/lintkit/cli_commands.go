// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package main

import (
	"github.com/woozymasta/lintkit/cmd/lintkit/internal/app"
)

// cliOptions describes lintkit CLI flags and subcommands.
type cliOptions struct {
	Doc      docCommand      `command:"doc"      description:"Render documentation from registry snapshot"`
	Schema   schemaCommand   `command:"schema"   description:"Render JSON Schema from registry snapshot"`
	Template templateCommand `command:"template" description:"Print built-in documentation template"`
	Snapshot snapshotCommand `command:"snapshot" description:"Collect rules from modules or dependency graph and render registry snapshot"`
}

// markdownRenderFlags groups markdown template and layout flags.
type markdownRenderFlags struct {
	TemplateName  string `short:"t" long:"template"       description:"Built-in documentation template style" default:"list" choices:"list;table;html"`
	TemplatePath  string `short:"p" long:"template-file"  description:"Path to external template file (.gotmpl), overrides built-in template"`
	Title         string `short:"T" long:"title"          description:"Custom document title in rendered output"`
	Description   string `short:"D" long:"description"    description:"Custom document description in rendered output"`
	ExampleFormat string `short:"e" long:"example-format" description:"Append policy example block to markdown output" choices:"json;yaml"`
	TOCMode       string `short:"o" long:"toc"            description:"TOC mode for markdown output" default:"auto" choices:"auto;always;off"`
	WrapWidth     int    `short:"w" long:"wrap"           description:"Wrap width for plain text fields in markdown output" default:"80"`
}

// checkFlags groups diff-only output validation flag.
type checkFlags struct {
	Check bool `short:"c" long:"check" description:"Check rendered output against output file and exit non-zero on diff"`
}

// docFlags groups markdown doc render options.
type docFlags struct {
	Markdown markdownRenderFlags `group:"Markdown Render"` // Controls markdown rendering.
	Check    checkFlags          `group:"Output Check"`    // Controls output comparison.
}

// snapshotFlags groups registry snapshot render and provider collect options.
type snapshotFlags struct {
	Format              string   `short:"f" long:"format"                description:"Infer from extension" choices:"json;yaml"`
	WorkDir             string   `short:"r" long:"workdir"               description:"Provider collection working directory" default:"."`
	CollectorTempDir    string   `short:"t" long:"temp-dir"              description:"Generated collector directory (default: system temp)"`
	Modules             []string `short:"m" long:"module"                description:"Provider import path or workdir-relative package path"`
	Scopes              []string `short:"p" long:"scope"                 description:"Filter providers by scope"`
	IncludeLintkitRules bool     `short:"i" long:"include-lintkit-rules" description:"Include built-in service diagnostics in the snapshot"`
	KeepCollector       bool     `short:"k" long:"keep-collector"        description:"Keep generated collector source file for diagnostics"`

	Check checkFlags `group:"Output Check"` // Controls snapshot output comparison.
}

// schemaFlags groups policy schema rendering options.
type schemaFlags struct {
	Format   string   `short:"f" long:"format"   choices:"json;yaml"               description:"Infer schema format from extension"`
	Selector []string `short:"s" long:"selector" choices:"all;none;module;id;code" description:"Selector kinds"`

	Check checkFlags `group:"Output Check"` // Controls schema output comparison.
}

// snapshotCommand collects providers and renders registry snapshot.
type snapshotCommand struct {
	runner *cliRunner // Executes the command with configured IO and dependencies.

	Args struct {
		Output string `positional-arg-name:"output" description:"Output snapshot path (optional; stdout when omitted)"`
	} `positional-args:"yes"`
	SnapshotFlags snapshotFlags `group:"Snapshot"` // Holds snapshot and collection flags.
}

// Execute runs snapshot subcommand.
func (command *snapshotCommand) Execute(_ []string) error {
	includeLintkitRules := command.SnapshotFlags.IncludeLintkitRules

	return command.runner.app.RunSnapshot(
		command.Args.Output,
		app.ProviderCollectOptions{
			WorkDir:          command.SnapshotFlags.WorkDir,
			CollectorTempDir: command.SnapshotFlags.CollectorTempDir,
			KeepCollector:    command.SnapshotFlags.KeepCollector,
			Modules:          command.SnapshotFlags.Modules,
			Scopes:           command.SnapshotFlags.Scopes,
		},
		app.SnapshotCommandOptions{
			EnableServiceDiagnostics: &includeLintkitRules,
			Format:                   command.SnapshotFlags.Format,
			Check:                    command.SnapshotFlags.Check.Check,
		},
	)
}

// docCommand renders documentation from snapshot input.
type docCommand struct {
	runner *cliRunner // Executes the command with configured IO and dependencies.

	Args struct {
		Input  string `positional-arg-name:"input"  description:"Input registry snapshot path (optional; stdin when omitted)"`
		Output string `positional-arg-name:"output" description:"Output documentation path (optional; stdout when omitted)"`
	} `positional-args:"yes"`

	DocFlags docFlags `group:"Doc Render"` // Holds documentation rendering flags.
}

// Execute runs doc subcommand.
func (command *docCommand) Execute(_ []string) error {
	return command.runner.app.RunDoc(
		command.Args.Input,
		command.Args.Output,
		app.DocCommandOptions{
			Markdown: app.MarkdownRenderOptions{
				TemplateName:        command.DocFlags.Markdown.TemplateName,
				TemplatePath:        command.DocFlags.Markdown.TemplatePath,
				DocumentTitle:       command.DocFlags.Markdown.Title,
				DocumentDescription: command.DocFlags.Markdown.Description,
				ExampleFormat:       command.DocFlags.Markdown.ExampleFormat,
				TOCMode:             command.DocFlags.Markdown.TOCMode,
				WrapWidth:           command.DocFlags.Markdown.WrapWidth,
			},
			Check: command.DocFlags.Check.Check,
		},
	)
}

// schemaCommand renders policy JSON Schema from snapshot input.
type schemaCommand struct {
	runner *cliRunner // Executes the command with configured IO and dependencies.

	Args struct {
		Input  string `positional-arg-name:"input"  description:"Input registry snapshot path (optional; stdin when omitted)"`
		Output string `positional-arg-name:"output" description:"Output schema path (optional; stdout when omitted)"`
	} `positional-args:"yes"`

	SchemaFlags schemaFlags `group:"Schema Render"` // Holds schema rendering flags.
}

// Execute runs schema subcommand.
func (command *schemaCommand) Execute(_ []string) error {
	return command.runner.app.RunSchema(
		command.Args.Input,
		command.Args.Output,
		app.SchemaCommandOptions{
			Format:   command.SchemaFlags.Format,
			Selector: command.SchemaFlags.Selector,
			Check:    command.SchemaFlags.Check.Check,
		},
	)
}

// templateCommand writes selected built-in documentation template.
type templateCommand struct {
	runner *cliRunner // Executes the command with configured IO and dependencies.

	Args struct {
		Output string `description:"Output template file path (optional; stdout when omitted)" positional-arg-name:"output"`
	} `positional-args:"yes"`

	TemplateType string `description:"Built-in documentation template style" short:"t" default:"list" long:"template" choices:"list;table;html"`
}

// Execute runs template subcommand.
func (command *templateCommand) Execute(_ []string) error {
	return command.runner.app.RunTemplate(command.TemplateType, command.Args.Output)
}
