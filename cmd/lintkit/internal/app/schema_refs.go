// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package app

import (
	"errors"
	"fmt"
	"strings"
)

// setSchemaSelectorEnum writes selector enum into rules[].rule schema node.
func setSchemaSelectorEnum(root map[string]any, selectorEnum []string) error {
	ruleNode, err := resolveRuleSchemaNode(root)
	if err != nil {
		return err
	}

	enum := make([]any, 0, len(selectorEnum))
	for index := range selectorEnum {
		enum = append(enum, selectorEnum[index])
	}

	ruleNode["enum"] = enum

	return nil
}

// clearSchemaSelectorEnum removes selector enum from rules[].rule schema node.
func clearSchemaSelectorEnum(root map[string]any) error {
	ruleNode, err := resolveRuleSchemaNode(root)
	if err != nil {
		return err
	}

	delete(ruleNode, "enum")

	return nil
}

// resolveRuleSchemaNode returns mutable schema node for rules rule.
func resolveRuleSchemaNode(root map[string]any) (map[string]any, error) {
	rootObjectNode, err := resolveSchemaNodeRef(root, root)
	if err != nil {
		return nil, err
	}

	rulesNode, err := resolveObjectProperty(rootObjectNode, "rules")
	if err != nil {
		return nil, err
	}

	itemsNode, ok := rulesNode["items"].(map[string]any)
	if !ok {
		return nil, errors.New("invalid policy schema: rules.items is not an object")
	}

	ruleNode, err := resolveSchemaNodeRef(root, itemsNode)
	if err != nil {
		return nil, err
	}

	// Resolve the array item first because its ref may wrap the rule property.
	ruleNode, err = resolveObjectProperty(ruleNode, "rule")
	if err != nil {
		return nil, err
	}

	return ruleNode, nil
}

// resolveObjectProperty returns a mutable property schema object.
func resolveObjectProperty(node map[string]any, name string) (map[string]any, error) {
	propertiesNode, ok := node["properties"].(map[string]any)
	if !ok {
		return nil, errors.New("invalid policy schema: missing object properties")
	}

	propertyNode, ok := propertiesNode[name].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid policy schema: missing object property: %s", name)
	}

	return propertyNode, nil
}

// resolveSchemaNodeRef resolves an optional local $ref to an object node.
func resolveSchemaNodeRef(
	root map[string]any,
	node map[string]any,
) (map[string]any, error) {
	ref, ok := node["$ref"].(string)
	if !ok || strings.TrimSpace(ref) == "" {
		return node, nil
	}

	resolved, err := resolveSchemaRef(root, ref)
	if err != nil {
		return nil, err
	}

	return resolved, nil
}

// resolveSchemaRef resolves a local JSON pointer to an object node.
func resolveSchemaRef(root map[string]any, ref string) (map[string]any, error) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf("unsupported schema ref: %s", ref)
	}

	current := any(root)
	segments := strings.Split(strings.TrimPrefix(ref, "#/"), "/")

	for index := range segments {
		// Decode slash escapes before tilde escapes so `~01` remains `~1`.
		segment := strings.ReplaceAll(segments[index], "~1", "/")
		segment = strings.ReplaceAll(segment, "~0", "~")

		nodeMap, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: %s", errInvalidSchemaRefPath, ref)
		}

		next, ok := nodeMap[segment]
		if !ok {
			return nil, fmt.Errorf("%w: %s", errInvalidSchemaRefPath, ref)
		}

		current = next
	}

	resolved, ok := current.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w: %s", errInvalidSchemaRefPath, ref)
	}

	return resolved, nil
}
