// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"strings"
)

// recordKey identifies an authored type or spawnable record before reindexing.
type recordKey struct {
	path    string // path is the declaring document.
	pointer string // pointer addresses the original row.
}

// missingNames checks only namespaces supplied by the caller.
// Missing or invalid catalogs must not cause a cascade of unresolved references.
func (p *Project) missingNames(invalid map[Kind]bool) []Finding {
	limits := p.result.Values[KindLimitsDefinition] != nil &&
		!invalid[KindLimitsDefinition] &&
		!invalid[KindLimitsDefinitionUser]
	presets := p.result.Values[KindRandomPresets] != nil && !invalid[KindRandomPresets]
	territories := p.result.Values[KindEnvironment] != nil && !invalid[KindEnvironment]

	if !limits && !presets && !territories {
		return nil
	}

	index := p.symbols()

	var slots map[recordKey]string

	byPath := make(map[string][]Finding)

	for key, refs := range index.refs {
		switch key.domain {
		case "usage", "value", "category", "tag":
			if !limits {
				continue
			}

		case "cargo", "attachments":
			if !presets {
				continue
			}

		case "territory":
			if !territories {
				continue
			}

		default:
			continue
		}

		if len(index.defs[key]) != 0 {
			continue
		}

		for _, ref := range refs {
			kind := p.files[ref.Path].kind
			if p.incomplete[kind] != nil {
				continue
			}

			if kind == KindTypes || kind == KindSpawnableTypes {
				if slots == nil {
					slots = p.origins.recordSlots()
				}

				if !p.activeReference(kind, slots, ref) {
					continue
				}
			}

			d := newDiagnostic(
				CodeCrossRefMissingName,
				ref.Path,
				fmt.Sprintf("unknown %s name %q", key.domain, key.name),
			)
			d.Pointer = ref.Pointer
			d.Start.Offset, d.End.Offset = ref.Span.Start, ref.Span.End
			byPath[ref.Path] = append(byPath[ref.Path], d)
		}
	}

	var out []Finding

	for _, file := range p.order {
		findings := byPath[file.Path]
		if len(findings) == 0 {
			continue
		}

		source := p.files[file.Path].doc.source

		for i := range findings {
			f := &findings[i]
			f.Start = source.position(file.Path, f.Start.Offset)
			f.End = source.position(file.Path, f.End.Offset)
		}

		sortSourceFindings(findings)

		out = append(out, findings...)
	}

	return out
}

// recordSlots reverses the origin index only when a potential error needs
// to be distinguished from a reference replaced by a later overlay.
func (index originIndex) recordSlots() map[recordKey]string {
	slots := make(map[recordKey]string)

	for _, kind := range []Kind{KindTypes, KindSpawnableTypes} {
		for key, rows := range index[kind] {
			for _, src := range rows {
				slots[recordKey{src.doc.path, src.row.pointer("")}] = key
			}
		}
	}

	return slots
}

// activeReference checks the actual winning branch at its merged position.
func (p *Project) activeReference(kind Kind, slots map[recordKey]string, ref Location) bool {
	path, ok := strings.CutPrefix(ref.Pointer, "/type/")
	if !ok {
		return false
	}

	row, tail, ok := strings.Cut(path, "/")
	if !ok {
		return false
	}

	key := slots[recordKey{ref.Path, "/type/" + row}]
	loc, ok := p.Origin(kind, key+"/"+tail)

	return ok && loc == ref
}
