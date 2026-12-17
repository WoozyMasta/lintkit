// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// listDependencyPackages lists build-selected packages in the work directory.
func listDependencyPackages(ctx context.Context, workDir string) ([]listedPackage, error) {
	command := exec.CommandContext(
		ctx, "go", "list", "-deps", "-json=ImportPath,Dir,GoFiles,CgoFiles,Standard", "./...",
	)
	command.Dir = workDir

	var (
		stdout bytes.Buffer
		stderr bytes.Buffer
	)

	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		if contextErr := ctx.Err(); contextErr != nil {
			// Preserve cancellation identity instead of returning a generic go list error.
			return nil, fmt.Errorf("%w: %w", errProviderDiscovery, contextErr)
		}

		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}

		return nil, fmt.Errorf("%w: go list packages from %q: %s", errProviderDiscovery, workDir, detail)
	}

	decoder := json.NewDecoder(&stdout)
	packages := make([]listedPackage, 0, 64)

	for {
		var item listedPackage

		//nolint:musttag // go list JSON keys match the exported field names.
		if err := decoder.Decode(&item); err != nil {
			if err == io.EOF {
				break
			}

			return nil, fmt.Errorf("%w: decode go list package stream: %w", errProviderDiscovery, err)
		}

		if item.Dir == "" || len(item.GoFiles)+len(item.CgoFiles) == 0 {
			continue
		}

		packages = append(packages, item)

		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return packages, nil
}

// resolveExplicitPackagePaths converts workdir-relative package paths to import paths.
func resolveExplicitPackagePaths(ctx context.Context, workDir string, values []string) ([]string, error) {
	packages := make([]string, 0, len(values))
	for _, value := range values {
		packagePath := strings.TrimSpace(value)
		if !isRelativePackagePath(packagePath) {
			packages = append(packages, packagePath)

			continue
		}

		importPath, err := resolveRelativePackagePath(ctx, workDir, packagePath)
		if err != nil {
			return nil, err
		}

		packages = append(packages, importPath)
	}

	return normalizeModuleImportPaths(packages), nil
}

// isRelativePackagePath reports whether value uses a workdir-relative Go path.
func isRelativePackagePath(value string) bool {
	return strings.HasPrefix(value, "./") || strings.HasPrefix(value, ".\\")
}

// resolveRelativePackagePath asks go list for one package's canonical import path.
func resolveRelativePackagePath(ctx context.Context, workDir string, packagePath string) (string, error) {
	pattern := strings.ReplaceAll(packagePath, "\\", "/")
	command := exec.CommandContext(ctx, "go", "list", "-f", "{{.ImportPath}}", pattern)
	command.Dir = workDir

	var (
		stdout bytes.Buffer
		stderr bytes.Buffer
	)

	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		if contextErr := ctx.Err(); contextErr != nil {
			return "", fmt.Errorf("resolve relative provider package %q: %w", packagePath, contextErr)
		}

		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}

		return "", fmt.Errorf("resolve relative provider package %q: %s", packagePath, detail)
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 1 || strings.TrimSpace(lines[0]) == "" {
		return "", fmt.Errorf(
			"resolve relative provider package %q: expected one package, got %d",
			packagePath,
			len(lines),
		)
	}

	return strings.TrimSpace(lines[0]), nil
}

// detectProviderImportPaths finds packages exposing NewLintProvider factories.
func detectProviderImportPaths(ctx context.Context, packages []listedPackage) ([]string, error) {
	fileSet := token.NewFileSet()
	imports := make([]string, 0, len(packages))

	for packageIndex := range packages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		item := packages[packageIndex]
		if item.Standard || strings.TrimSpace(item.ImportPath) == "" ||
			strings.TrimSpace(item.Dir) == "" || len(item.GoFiles)+len(item.CgoFiles) == 0 {
			continue
		}

		found := false

		files := append(slices.Clone(item.GoFiles), item.CgoFiles...)

		for fileIndex := range files {
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			filePath := filepath.Join(item.Dir, files[fileIndex])

			parsed, err := parser.ParseFile(
				fileSet,
				filePath,
				nil,
				parser.SkipObjectResolution,
			)
			if err != nil {
				return nil, fmt.Errorf("parse provider candidate %q (%s): %w", item.ImportPath, filePath, err)
			}

			if parsed == nil {
				return nil, fmt.Errorf(
					"parse provider candidate %q (%s): parser returned no file",
					item.ImportPath, filePath,
				)
			}

			for _, declaration := range parsed.Decls {
				if err := ctx.Err(); err != nil {
					return nil, err
				}

				function, ok := declaration.(*ast.FuncDecl)
				if ok && isProviderFactory(function) {
					found = true

					break
				}
			}

			if found {
				break
			}
		}

		if found {
			imports = append(imports, item.ImportPath)
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return normalizeModuleImportPaths(imports), nil
}

// isProviderFactory identifies a syntactic candidate; generated assignment checks its actual types.
func isProviderFactory(function *ast.FuncDecl) bool {
	if function == nil ||
		function.Recv != nil ||
		function.Name == nil ||
		function.Name.Name != "NewLintProvider" ||
		function.Type == nil ||
		function.Type.TypeParams != nil {
		return false
	}

	if fieldListItemCount(function.Type.Params) != 0 ||
		fieldListItemCount(function.Type.Results) != 2 {
		return false
	}

	return true
}

// fieldListItemCount returns expanded item count for one AST field list.
func fieldListItemCount(list *ast.FieldList) int {
	if list == nil {
		return 0
	}

	count := 0

	for _, field := range list.List {
		if len(field.Names) == 0 {
			count++

			continue
		}

		count += len(field.Names)
	}

	return count
}

// ensureGoModuleInWorkDir validates presence of go.mod in workdir.
func ensureGoModuleInWorkDir(workDir string) error {
	modulePath := filepath.Join(workDir, "go.mod")
	info, err := os.Stat(modulePath)

	if err != nil || info.IsDir() {
		return fmt.Errorf("workdir has no go.mod: %q", workDir)
	}

	return nil
}

// normalizeModuleImportPaths trims, deduplicates and sorts import paths.
func normalizeModuleImportPaths(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))

	for _, value := range values {
		item := strings.TrimSpace(value)
		if item == "" {
			continue
		}

		if _, exists := seen[item]; exists {
			continue
		}

		seen[item] = struct{}{}
		out = append(out, item)
	}

	slices.Sort(out)

	return out
}
