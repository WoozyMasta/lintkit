// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

const (
	// SeverityError marks hard lint failures.
	SeverityError Severity = "error"

	// SeverityWarning marks non-fatal findings.
	SeverityWarning Severity = "warning"

	// SeverityInfo marks informational findings.
	SeverityInfo Severity = "info"

	// SeverityNotice marks low-priority notices.
	SeverityNotice Severity = "notice"
)

const (
	// DiagnosticTagDeprecated marks use of a deprecated construct.
	DiagnosticTagDeprecated DiagnosticTag = "deprecated"

	// DiagnosticTagUnnecessary marks an unnecessary construct.
	DiagnosticTagUnnecessary DiagnosticTag = "unnecessary"
)

const (
	// FileKindAny marks wildcard rule support for any target kind.
	FileKindAny FileKind = "*"
)

// Diagnostic stores one normalized lint finding.
type Diagnostic struct {
	// RelatedLocations are secondary locations associated with this finding.
	RelatedLocations []RelatedLocation `json:"related_locations,omitempty" yaml:"related_locations,omitempty"`

	// Tags are stable optional diagnostic classifications.
	Tags []DiagnosticTag `json:"tags,omitempty" yaml:"tags,omitempty"`

	// RuleID is stable machine-readable rule identifier.
	RuleID string `json:"rule_id,omitempty" yaml:"rule_id,omitempty" jsonschema:"minLength=3,example=module_alpha.parse.macro-redefinition"`

	// Code is optional short diagnostic code token.
	Code string `json:"code,omitempty" yaml:"code,omitempty" jsonschema:"example=RVCFG2001,example=LINTKIT1001"`

	// Severity is effective lint level for this finding.
	Severity Severity `json:"severity,omitempty" yaml:"severity,omitempty" jsonschema:"enum=error,enum=warning,enum=info,enum=notice,example=warning"`

	// Message is human-readable finding text.
	Message string `json:"message,omitempty" yaml:"message,omitempty" jsonschema:"minLength=1,example=macro redefinition"`

	// Path is optional file path related to finding.
	Path string `json:"path,omitempty" yaml:"path,omitempty" jsonschema:"example=workspace/main/source.cfg"`

	// Start is optional start position.
	Start Position `json:"start,omitzero" yaml:"start,omitempty"`

	// End is optional end position.
	End Position `json:"end,omitzero" yaml:"end,omitempty"`
}

// RelatedLocation identifies a secondary source location for one finding.
type RelatedLocation struct {
	// Path is the secondary logical or filesystem path.
	Path string `json:"path,omitempty" yaml:"path,omitempty"`

	// Message explains the relation to the primary finding.
	Message string `json:"message,omitempty" yaml:"message,omitempty"`

	// Start is the inclusive secondary range start.
	Start Position `json:"start,omitzero" yaml:"start,omitempty"`

	// End is the exclusive secondary range end.
	End Position `json:"end,omitzero" yaml:"end,omitempty"`
}

// DiagnosticTag is stable optional metadata attached to a finding.
type DiagnosticTag string

// Severity defines normalized lint diagnostic severity.
type Severity string

// Position stores one source position in file-oriented diagnostics.
type Position struct {
	// File is source file path or logical source name.
	File string `json:"file,omitempty" yaml:"file,omitempty" jsonschema:"example=workspace/main/source.cfg"`

	// Line is 1-based source line.
	Line int `json:"line,omitempty" yaml:"line,omitempty" jsonschema:"minimum=1,example=12"`

	// Column is 1-based source column.
	Column int `json:"column,omitempty" yaml:"column,omitempty" jsonschema:"minimum=1,example=5"`

	// Offset is 0-based byte offset from source start.
	Offset int `json:"offset,omitempty" yaml:"offset,omitempty" jsonschema:"minimum=0,example=128"`
}

// RegistrySnapshot is a deterministic export payload of registry rules.
type RegistrySnapshot struct {
	// Modules stores sorted registry module metadata.
	Modules []ModuleSpec `json:"modules,omitempty" yaml:"modules,omitempty"`

	// Rules stores sorted registry rule metadata.
	Rules []RuleSpec `json:"rules,omitempty" yaml:"rules,omitempty"`
}

// ModuleSpec stores one lint module metadata descriptor.
type ModuleSpec struct {
	// ID is stable machine-readable module namespace token.
	ID string `json:"id,omitempty" yaml:"id,omitempty" jsonschema:"required,minLength=1,example=module_alpha,example=module_gamma"`

	// Name is optional human-readable module display name.
	Name string `json:"name,omitempty" yaml:"name,omitempty" jsonschema:"example=Module Alpha Parser"`

	// Description is optional module-level documentation text.
	Description string `json:"description,omitempty" yaml:"description,omitempty" jsonschema:"example=Rules for module_alpha parse and preprocess flows."`

	// DocumentationURL links to general module documentation.
	DocumentationURL string `json:"documentation_url,omitempty" yaml:"documentation_url,omitempty" jsonschema:"format=uri"`
}

// RuleSpec stores one stable lint rule metadata descriptor.
type RuleSpec struct {
	// ID is globally-unique stable rule identifier.
	ID string `json:"id,omitempty" yaml:"id,omitempty" jsonschema:"required,minLength=3,example=module_alpha.parse.macro-redefinition,example=module_gamma.validate.asset-exists"`

	// Module is owner module namespace.
	Module string `json:"module,omitempty" yaml:"module,omitempty" jsonschema:"required,minLength=1,example=module_alpha,example=module_gamma"`

	// Scope is an optional module-defined rule group token.
	Scope string `json:"scope,omitempty" yaml:"scope,omitempty" jsonschema:"example=parse,example=validate"`

	// ScopeDescription is human-readable scope documentation text.
	// It may be omitted when Scope is set.
	ScopeDescription string `json:"scope_description,omitempty" yaml:"scope_description,omitempty" jsonschema:"example=Parser diagnostics.,example=Semantic validation diagnostics."`

	// Code is optional exported lint code token.
	Code string `json:"code,omitempty" yaml:"code,omitempty" jsonschema:"example=RVCFG2001,example=RVMAT2028"`

	// Message is short human-readable diagnostic message.
	Message string `json:"message,omitempty" yaml:"message,omitempty" jsonschema:"required,minLength=1,example=macro redefinition"`

	// Description is detailed rule description.
	Description string `json:"description,omitempty" yaml:"description,omitempty" jsonschema:"example=Warn when macro is redefined."`

	// References are ordered resources associated with this rule.
	References []Reference `json:"references,omitempty" yaml:"references,omitempty"`

	// DefaultSeverity is default lint level when no override is configured.
	DefaultSeverity Severity `json:"default_severity,omitempty" yaml:"default_severity,omitempty" jsonschema:"default=warning,enum=error,enum=warning,enum=info,enum=notice"`

	// DefaultEnabled controls default runtime rule enable state.
	// Nil means enabled by default.
	DefaultEnabled *bool `json:"default_enabled,omitempty" yaml:"default_enabled,omitempty" jsonschema:"default=true,example=true"`

	// DefaultOptions stores optional default rule options payload.
	DefaultOptions any `json:"default_options,omitempty" yaml:"default_options,omitempty" jsonschema:"description=Arbitrary default rule options payload for runner-specific behavior."`

	// FileKinds lists supported file kinds for this rule.
	FileKinds []FileKind `json:"file_kinds,omitempty" yaml:"file_kinds,omitempty" jsonschema:"uniqueItems=true,example=source.cfg,example=module_beta"`

	// Deprecated marks deprecated rule definitions.
	Deprecated bool `json:"deprecated,omitempty" yaml:"deprecated,omitempty" jsonschema:"default=false"`
}

// Reference identifies one resource associated with a lint rule.
type Reference struct {
	// ID is an opaque resource identifier scoped to the owning module.
	ID string `json:"id,omitempty" yaml:"id,omitempty"`

	// URL is an optional address for the resource.
	URL string `json:"url,omitempty" yaml:"url,omitempty"`

	// Title is optional human-readable resource text.
	Title string `json:"title,omitempty" yaml:"title,omitempty"`
}

// CodeSpec stores reusable lint code metadata shared by module catalogs.
type CodeSpec struct {
	// Options stores optional serializable rule settings.
	Options any `json:"options,omitempty" yaml:"options,omitempty" jsonschema:"description=Serializable rule options tree."`

	// Enabled controls the default rule enable state. Nil means enabled by default.
	Enabled *bool `json:"enabled,omitempty" yaml:"enabled,omitempty" jsonschema:"default=true,example=true"`

	// ID sets the complete stable rule identifier when Name is not used.
	ID string `json:"id,omitempty" yaml:"id,omitempty" jsonschema:"example=module_alpha.parse.macro-redefinition"`

	// Name is the stable rule token used to build an ID from module and scope.
	Name string `json:"name,omitempty" yaml:"name,omitempty" jsonschema:"example=macro-redefinition"`

	// Scope is the canonical optional rule group token.
	Scope string `json:"scope,omitempty" yaml:"scope,omitempty"`

	// ScopeDescription documents the scope when set on this row.
	ScopeDescription string `json:"scope_description,omitempty" yaml:"scope_description,omitempty"`

	// Severity is the default lint level.
	Severity Severity `json:"severity,omitempty" yaml:"severity,omitempty"`

	// Message is the short human-readable diagnostic text.
	Message string `json:"message,omitempty" yaml:"message,omitempty"`

	// Description provides detailed rule documentation.
	Description string `json:"description,omitempty" yaml:"description,omitempty"`

	// References are ordered resources associated with this rule.
	References []Reference `json:"references,omitempty" yaml:"references,omitempty"`

	// PublicCode overrides the generated public code token.
	PublicCode string `json:"public_code,omitempty" yaml:"public_code,omitempty"`

	// FileKinds overrides catalog defaults when non-nil; an empty list means unrestricted.
	FileKinds []FileKind `json:"file_kinds" yaml:"file_kinds" jsonschema:"uniqueItems=true"`

	// Code is the stable module-local numeric code.
	Code Code `json:"code,omitempty" yaml:"code,omitempty" jsonschema:"minimum=1,example=2001"`

	// Deprecated marks a rule that should no longer be selected for new use.
	Deprecated bool `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
}

// FileKind defines normalized lint target/rule kind token.
type FileKind string

// Code defines module-local stable numeric lint code token.
type Code uint32
