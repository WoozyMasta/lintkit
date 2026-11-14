// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/woozymasta/flags"
	"github.com/woozymasta/lintkit/cmd/lintkit/internal/app"
)

var (
	// Version is the CLI version; linker flags replace the default for releases.
	Version = "dev"
	// Commit identifies the source revision used to build the CLI.
	Commit = "unknown"
	// BuildTime is the UTC build time, or zero when build metadata is absent.
	BuildTime time.Time
	// URL is the project page shown in CLI version information.
	URL = "https://github.com/woozymasta/lintkit"
	// _buildTime holds the linker-provided RFC3339 build time before parsing.
	_buildTime string
)

// cliRunner executes CLI operations with custom IO streams.
type cliRunner struct {
	app         *app.Runner // Provides command execution and stream configuration.
	stdout      io.Writer   // Receives help and successful command output.
	stderr      io.Writer   // Receives errors and diagnostics.
	programName string      // Names the command in parser-generated help.
}

// init applies valid linker-provided build metadata.
func init() {
	if _buildTime == "" {
		return
	}

	parsed, err := time.Parse(time.RFC3339, _buildTime)
	if err != nil {
		return
	}

	BuildTime = parsed.UTC()
}

// main runs the CLI with the process arguments and standard streams.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes CLI logic and returns process exit code.
func run(args []string, stdout io.Writer, stderr io.Writer) int {
	return runWithIO(args, os.Stdin, stdout, stderr)
}

// runWithIO executes CLI logic with custom stdin, for tests.
func runWithIO(
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) int {
	programName := filepath.Base(strings.TrimSpace(os.Args[0]))
	if programName == "" {
		programName = "lintkit"
	}

	// Propagate Ctrl+C cancellation to commands that support context shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	runner := &cliRunner{
		app: &app.Runner{
			Context: ctx,
			Stdin:   stdin,
			Stdout:  stdout,
			Stderr:  stderr,
		},
		stdout:      stdout,
		stderr:      stderr,
		programName: programName,
	}

	return runner.run(args)
}

// run parses CLI args and maps errors to process exit codes.
func (runner *cliRunner) run(args []string) int {
	err := parseCLIArgs(args, runner)
	if err == nil {
		return 0
	}

	var flagsErr *flags.Error

	if errors.As(err, &flagsErr) {
		if flagsErr.Type == flags.ErrHelp || flagsErr.Type == flags.ErrVersion {
			writeCLIError(runner.stdout, err)

			return 0
		}

		writeCLIError(runner.stderr, err)

		return 2
	}

	writeCLIError(runner.stderr, err)

	return 1
}
