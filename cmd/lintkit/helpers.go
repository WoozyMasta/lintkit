// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package main

import (
	"fmt"
	"io"
	"os"

	"github.com/woozymasta/flags"
)

// parseCLIArgs parses CLI args and triggers selected subcommand execution.
func parseCLIArgs(args []string, runner *cliRunner) error {
	options := &cliOptions{}
	options.Snapshot.runner = runner
	options.Doc.runner = runner
	options.Schema.runner = runner
	options.Template.runner = runner

	parser := flags.NewParser(
		options,
		flags.HelpFlag|
			flags.VersionFlag|
			flags.HelpCommand|
			flags.VersionCommand|
			flags.CompletionCommand|
			flags.DocsCommand|
			flags.KeepDescriptionWhitespace|
			flags.PrintHelpOnInputErrors|
			flags.ShowRepeatableInHelp|
			flags.DetectShellFlagStyle|
			flags.DetectShellEnvStyle,
	)
	parser.Name = runner.programName
	fields := flags.VersionFieldsCore

	if BuildTime.IsZero() {
		fields &^= flags.VersionFieldBuilt
	}

	parser.SetVersionFields(fields)
	parser.SetVersionInfo(flags.VersionInfo{
		File:         os.Args[0],
		Version:      Version,
		Revision:     Commit,
		RevisionTime: BuildTime,
		URL:          URL,
	})

	if err := parser.EnsureBuiltinCommands(); err != nil {
		return err
	}

	if err := parser.SetBuiltinCommandHidden("docs", true); err != nil {
		return err
	}

	applyCommandLongDescriptions(parser)

	if err := setCommandExamples(parser, options); err != nil {
		return err
	}

	_, err := parser.ParseArgs(args)
	if err != nil {
		return err
	}

	return nil
}

// applyCommandLongDescriptions configures detailed command help text.
func applyCommandLongDescriptions(parser *flags.Parser) {
	descriptions := commandLongDescriptions()
	for commandName, description := range descriptions {
		command := parser.Find(commandName)
		if command == nil {
			continue
		}

		command.LongDescription = description
	}
}

// setCommandExamples configures structured examples for CLI help and docs.
func setCommandExamples(parser *flags.Parser, options *cliOptions) error {
	return parser.SetCommandExamples(map[string][]*flags.CommandExample{
		"template": {
			flags.Example().
				Raw("> list.gotmpl"),
			flags.Example().
				Option(&options.Template.TemplateType, "html").
				Arg("docs.html.gotmpl"),
		},

		"snapshot": {
			flags.Example().
				Option(&options.Snapshot.SnapshotFlags.Modules, "github.com/woozymasta/rvcfg").
				Arg("rules.snapshot.json"),
			flags.Example().
				Option(&options.Snapshot.SnapshotFlags.Scopes, "parse").
				Option(&options.Snapshot.SnapshotFlags.Scopes, "validate").
				Arg("rules.snapshot.json"),
			flags.Example().
				Option(&options.Snapshot.SnapshotFlags.CollectorTempDir, ".tmp").
				Option(&options.Snapshot.SnapshotFlags.KeepCollector).
				Arg("rules.snapshot.json"),
			flags.Example().
				Option(&options.Snapshot.SnapshotFlags.IncludeLintkitRules).
				Arg("rules.snapshot.json"),
		},

		"doc": {
			flags.Example().
				Arg("rules.snapshot.json").
				Arg("docs/lint-rules.md"),
			flags.Example().
				Option(&options.Doc.DocFlags.Markdown.TemplateName, "html").
				Arg("rules.snapshot.json").
				Arg("docs/lint-rules.html"),
			flags.Example().
				Arg("rules.snapshot.json").
				Arg("docs/lint-rules.md").
				Option(&options.Doc.DocFlags.Check.Check),
		},

		"schema": {
			flags.Example().
				Arg("rules.snapshot.yaml").
				Arg("docs/lint-policy.schema.json"),
			flags.Example().
				ShortOption(&options.Schema.SchemaFlags.Selector, "none").
				Arg("rules.snapshot.yaml").
				Arg("docs/lint-policy.schema.json"),
			flags.Example().
				ShortOption(&options.Schema.SchemaFlags.Selector, "module").
				ShortOption(&options.Schema.SchemaFlags.Selector, "code").
				Arg("rules.snapshot.yaml").
				Arg("docs/lint-policy.schema.json"),
		},
	})
}

// commandLongDescriptions returns details that do not fit in short descriptions.
func commandLongDescriptions() map[string]string {
	return map[string]string{
		"template": "Exports a bundled documentation template as a starting point for a customized rule catalog.",

		"snapshot": "Collects lint rule metadata into a registry snapshot. " +
			"The snapshot is shared input for documentation and schema generation.",

		"doc": "Generates a rule catalog from the registry snapshot, " +
			"keeping project documentation in sync with the rules its providers expose.",

		"schema": "Generates a schema for lint policy files from the registry, " +
			"so editors and CI can validate policies against the rules in the project.",
	}
}

// writeCLIError writes plain CLI error text to selected stream.
func writeCLIError(output io.Writer, err error) {
	if err == nil {
		return
	}

	_, _ = fmt.Fprintln(output, err.Error())
}
