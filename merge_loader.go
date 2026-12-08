// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MergeSource describes one included file consumed during merge.
type MergeSource struct {
	// Kind is CE kind used for decoding this source.
	Kind Kind
	// Path is absolute path to source file.
	Path string
}

// MergeOptions configures economycore include processing behavior.
type MergeOptions struct {
	// RelaxedIncludeTypes allows include `type` values outside strict wiki set.
	//
	// When enabled, include kind resolution fallback order is:
	//  1. strict wiki mapping
	//     (`types`, `spawnabletypes`, `globals`, `economy`, `events`, `messages`, plus `economycore`)
	//  2. direct kind names known to registry
	//     (`undergroundtriggers`, `gameplay`, `effectarea`, and so on)
	//  3. kind detection from include file name/path (`DetectKind`)
	RelaxedIncludeTypes bool
}

// MergedConfig contains merged CE payload grouped by kind.
type MergedConfig struct {
	// Values stores merged payload by CE kind.
	Values map[Kind]any
	// Sources stores consumed include sources in load order.
	Sources []MergeSource
}

// economyCoreLoader walks includes in merge order.
// Only tree analysis tracks positions and recovers from individual failures.
type economyCoreLoader struct {
	stack    map[string]struct{}  // stack contains only the active recursion chain.
	result   *MergedConfig        // result accumulates successfully merged documents.
	analysis *economyCoreAnalysis // analysis is nil for ordinary fail-fast loads.
	root     string               // root bounds all includes to the resolved mission directory.
	options  MergeOptions         // options controls include type resolution.
}

// economyCoreDocumentError retains the failing input only during tree analysis.
type economyCoreDocumentError struct {
	error        // error includes the source path and decoder context.
	kind  Kind   // kind selects the XML model used to locate the failure.
	data  []byte // data is the exact snapshot passed to the decoder.
}

// Get returns merged payload for requested kind.
func (config *MergedConfig) Get(kind Kind) (any, bool) {
	if config == nil || config.Values == nil {
		return nil, false
	}

	value, ok := config.Values[kind]

	return value, ok
}

// LoadMergedEconomyCore loads economycore tree and merges included CE files.
//
// Input path can be any economycore XML file name.
// Include entries are resolved relative to each currently processed economycore file
// and its `<ce folder=...>` value.
// Include type is resolved only from `<file type="...">`
// and must match wiki-compatible include set (plus recursive `economycore`).
func LoadMergedEconomyCore(path string) (*MergedConfig, error) {
	return LoadMergedEconomyCoreWithOptions(path, MergeOptions{})
}

// LoadMergedEconomyCoreWithOptions loads economycore tree with custom options.
func LoadMergedEconomyCoreWithOptions(
	path string,
	options MergeOptions,
) (*MergedConfig, error) {
	loader := economyCoreLoader{options: options}

	return loader.load(path)
}

// Unwrap preserves the original decoder error for errors.Is and errors.As.
func (e *economyCoreDocumentError) Unwrap() error {
	return e.error
}

// load resolves the root once for both loading and analysis.
func (loader *economyCoreLoader) load(path string) (*MergedConfig, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve economycore path %q: %w", path, err)
	}

	absPath, err := filepath.EvalSymlinks(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("resolve economycore path symlinks %q: %w", path, err)
	}

	loader.root = filepath.Dir(absPath)
	loader.stack = make(map[string]struct{})
	loader.result = &MergedConfig{Values: make(map[Kind]any)}

	if err := loader.walk(absPath); err != nil {
		return nil, err
	}

	return loader.result, nil
}

// walk follows each occurrence of a core file so later includes retain priority.
func (loader *economyCoreLoader) walk(path string) error {
	if _, exists := loader.stack[path]; exists {
		return fmt.Errorf("%w: %s", ErrEconomyCoreCycle, path)
	}

	loader.stack[path] = struct{}{}
	defer delete(loader.stack, path)

	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read economycore %q: %w", path, err)
	}

	core, err := DecodeEconomyCore(raw)
	if err != nil {
		return loader.documentError(KindEconomyCore, raw, fmt.Errorf("decode economycore %q: %w", path, err))
	}

	baseDir := filepath.Dir(path)

	var references map[*EconomyCoreCEFile]xmlRef

	// Default analysis needs the core index only when an include fails.
	if loader.analysis != nil && loader.analysis.checked != nil {
		references = loader.analysis.indexIncludes(path, raw, core)
	}

	for i := range core.CE {
		group := &core.CE[i]
		folder := strings.TrimSpace(group.Folder)

		for j := range group.Files {
			include := &group.Files[j]
			target := filepath.Join(baseDir, folder, strings.TrimSpace(include.Name))

			if err := loader.include(path, target, *include); err != nil {
				if loader.analysis == nil {
					return err
				}

				if references == nil {
					references = loader.analysis.indexIncludes(path, raw, core)
				}

				loader.analysis.recordFailure(path, target, references[include], err)
			}
		}
	}

	return nil
}

// include validates a reference before descending into a core file or merging a leaf.
func (loader *economyCoreLoader) include(parent, path string, include EconomyCoreCEFile) error {
	if err := ensureEconomyCoreIncludeWithinRoot(loader.root, path); err != nil {
		return fmt.Errorf("validate economycore include %q: %w", path, err)
	}

	kind := resolveIncludeKind(include.Type, path, loader.options)
	switch kind {
	case KindUnknown:
		return fmt.Errorf("%w: type=%q file=%q in %q", ErrUnknownFileKind, include.Type, include.Name, parent)

	case KindEconomyCore:
		return loader.walk(path)
	}

	return loader.loadAndMergeInclude(path, kind)
}

// resolveIncludeKind resolves include kind according to selected mode.
func resolveIncludeKind(
	includeType string,
	includePath string,
	options MergeOptions,
) Kind {
	kind := KindFromEconomyCoreType(includeType)
	if kind != KindUnknown {
		return kind
	}

	if !options.RelaxedIncludeTypes {
		return KindUnknown
	}

	if kind = parseRegisteredKind(includeType); kind != KindUnknown {
		return kind
	}

	return DetectKind(includePath)
}

// parseRegisteredKind resolves raw kind string if registry has such kind.
func parseRegisteredKind(value string) Kind {
	kind := normalizeKindAlias(value)
	if kind == KindUnknown {
		return KindUnknown
	}

	if _, ok := DefaultRegistry().Get(kind); !ok {
		return KindUnknown
	}

	return kind
}

// loadAndMergeInclude reads one include file and merges it into result.
func (loader *economyCoreLoader) loadAndMergeInclude(path string, kind Kind) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read include %q: %w", path, err)
	}

	result := loader.result

	value, err := decodeInclude(kind, raw, result.Values[kind])
	if err != nil {
		return loader.documentError(kind, raw, fmt.Errorf("decode include %q as %q: %w", path, kind, err))
	}

	merged, err := mergeKindValue(kind, result.Values[kind], value)
	if err != nil {
		return loader.documentError(kind, raw, fmt.Errorf("merge include %q as %q: %w", path, kind, err))
	}

	if loader.analysis != nil {
		loader.analysis.recordDocument(path, kind, raw, value, merged)
	}

	result.Values[kind] = merged
	result.Sources = append(result.Sources, MergeSource{
		Kind: kind,
		Path: path,
	})

	return nil
}

// decodeInclude seeds only weather switches. Present sections still replace whole branches.
func decodeInclude(kind Kind, raw []byte, current any) (any, error) {
	if previous, ok := current.(*WeatherFile); kind == KindWeather && ok && previous != nil {
		return decodeXMLWithDefaults(raw, WeatherFile{
			Reset:  previous.Reset,
			Enable: previous.Enable,
		})
	}

	return Decode(kind, raw)
}

// documentError keeps ordinary loader errors independent of the file buffer.
func (loader *economyCoreLoader) documentError(kind Kind, raw []byte, err error) error {
	if loader.analysis == nil {
		return err
	}

	return &economyCoreDocumentError{error: err, kind: kind, data: raw}
}
