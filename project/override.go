// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package project

import (
	"bytes"
	"fmt"
	"reflect"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/validate"
)

// BuildOverride generates one native XML include from the desired complete model JSON,
// as returned by [Document.JSON].
//
// It supports the six standard economy include kinds.
// The project and its files remain unchanged.
//
// A successful result reproduces the desired model when merged last.
// Removing inherited values, reordering records or modifying
// an existing append-only message returns [ErrUnrepresentableOverride].
func (p *Project) BuildOverride(kind dzce.Kind, desired []byte) ([]byte, error) {
	if err := p.incomplete[kind]; err != nil {
		return nil, err
	}

	switch kind {
	case dzce.KindTypes,
		dzce.KindEvents,
		dzce.KindEconomy,
		dzce.KindGlobals,
		dzce.KindMessages,
		dzce.KindSpawnableTypes:
	default:
		return nil, fmt.Errorf("%w: override for %s", dzce.ErrUnsupportedKind, kind)
	}

	raw, err := validate.Generate(kind, desired)
	if err != nil {
		return nil, err
	}

	want, err := kind.Decode(raw)
	if err != nil {
		return nil, err
	}

	// Work on an independent decoded base. The merge handlers mutate their left operand.
	value, ok := p.result.Get(kind)
	if !ok {
		return raw, nil
	}

	original, err := kind.Encode(value)
	if err != nil {
		return nil, err
	}

	base, err := kind.Decode(original)
	if err != nil {
		return nil, err
	}

	delta, err := overrideDelta(base, want)
	if err != nil {
		return nil, err
	}

	data, err := kind.Encode(delta)
	if err != nil {
		return nil, err
	}

	// Check the emitted XML, including omitempty behavior, with the actual merge policy.
	incoming, err := kind.Decode(data)
	if err != nil {
		return nil, err
	}

	merged, err := mergeKindValue(kind, base, incoming)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnrepresentableOverride, err)
	}

	got, err := kind.Encode(merged)
	if err != nil {
		return nil, err
	}

	if !bytes.Equal(got, raw) {
		return nil, fmt.Errorf("%w: %s would retain or reorder inherited values", ErrUnrepresentableOverride, kind)
	}

	return data, nil
}

// overrideDelta keeps keys and changed branches.
// Non-keyed lists replace their entire branch except for messages, which are append-only.
func overrideDelta(base, want any) (any, error) {
	switch old := base.(type) {
	case *model.TypesFile:
		rows := changedRows(old.Types, want.(*model.TypesFile).Types)

		return &model.TypesFile{Types: rows}, nil

	case *model.EventsFile:
		rows := changedRows(old.Events, want.(*model.EventsFile).Events)

		return &model.EventsFile{Events: rows}, nil

	case *model.GlobalsFile:
		rows := changedRows(old.Vars, want.(*model.GlobalsFile).Vars)

		return &model.GlobalsFile{Vars: rows}, nil

	case *model.SpawnableTypesFile:
		rows := changedRows(old.Types, want.(*model.SpawnableTypesFile).Types)

		return &model.SpawnableTypesFile{Types: rows}, nil

	case *model.EconomyFile:
		next := *want.(*model.EconomyFile)
		omitInherited(old, &next)

		return &next, nil

	case *model.MessagesFile:
		rows := want.(*model.MessagesFile).Messages
		if len(rows) < len(old.Messages) ||
			len(old.Messages) > 0 && !reflect.DeepEqual(old.Messages, rows[:len(old.Messages)]) {
			return nil, fmt.Errorf("%w: messages can only be appended", ErrUnrepresentableOverride)
		}

		return &model.MessagesFile{Messages: rows[len(old.Messages):]}, nil

	default:
		return nil, dzce.ErrUnsupportedKind
	}
}

// changedRows compares the stable prefix by ordinal.
// CE overlays cannot move a keyed record.
// The final replay rejects renames and deletions.
func changedRows[T any](base, desired []T) []T {
	var out []T

	for i := range desired {
		row := desired[i]
		if i < len(base) {
			old := &base[i]
			if reflect.DeepEqual(old, &row) {
				continue
			}

			omitInherited(old, &row)

			switch next := any(&row).(type) {
			case *model.EventDef:
				previous := any(old).(*model.EventDef)
				if next.Children != nil && previous.Children != nil {
					children := changedRows(previous.Children.Children, next.Children.Children)
					next.Children = &model.EventChildren{Children: children}
				}

			case *model.SpawnableTypeDef:
				// The two presence flags are replaced together.
				original := any(&desired[i]).(*model.SpawnableTypeDef)
				previous := any(old).(*model.SpawnableTypeDef)

				if (previous.Hoarder == nil) != (original.Hoarder == nil) ||
					(previous.Unique == nil) != (original.Unique == nil) {
					next.Hoarder, next.Unique = original.Hoarder, original.Unique
				}
			}
		}

		out = append(out, row)
	}

	return out
}

// omitInherited clears only optional branches.
// Scalar keys and the complete globals tuple stay in the overlay,
// including explicit zero values.
func omitInherited[T any](base, next *T) {
	before, after := reflect.ValueOf(base).Elem(), reflect.ValueOf(next).Elem()
	for i := range after.NumField() {
		field := after.Field(i)
		if field.Kind() != reflect.Pointer && field.Kind() != reflect.Slice {
			continue
		}

		if reflect.DeepEqual(before.Field(i).Interface(), field.Interface()) {
			field.SetZero()
		}
	}
}
