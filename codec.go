// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"os"
	"reflect"

	"github.com/woozymasta/dzce/internal/fileio"
	"github.com/woozymasta/dzce/model"
)

// Decode reads a native file into the registered root model T.
func Decode[T any](data []byte) (*T, error) {
	kind, ok := modelKinds[reflect.TypeFor[T]()]
	if !ok {
		return nil, fmt.Errorf("%w: %v", model.ErrUnsupportedValue, reflect.TypeFor[T]())
	}

	value, err := kind.Decode(data)
	if err != nil {
		return nil, err
	}

	return value.(*T), nil
}

// Encode generates a complete native file from a registered model.
func Encode[T any](value *T) ([]byte, error) {
	kind, ok := modelKinds[reflect.TypeFor[T]()]
	if !ok {
		return nil, fmt.Errorf("%w: %T", model.ErrUnsupportedValue, value)
	}

	return kind.Encode(value)
}

// Decode reads a file whose kind is selected at runtime.
func (k Kind) Decode(data []byte) (any, error) {
	c, ok := formats[k]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedKind, k)
	}

	return c.decode(data)
}

// Encode generates a native file after checking the model against k.
func (k Kind) Encode(value any) ([]byte, error) {
	c, ok := formats[k]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedKind, k)
	}

	return c.encode(value)
}

// LoadFile loads CE file by detected kind.
func LoadFile(path string) (Kind, any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return KindUnknown, nil, fmt.Errorf("read ce file %q: %w", path, err)
	}

	kind := DetectContent(path, data)

	if kind == KindUnknown {
		return KindUnknown, nil, fmt.Errorf("%w: %s", ErrUnknownFileKind, path)
	}

	value, err := kind.Decode(data)
	if err != nil {
		return KindUnknown, nil, fmt.Errorf("decode ce file %q: %w", path, err)
	}

	return kind, value, nil
}

// LoadFileAs loads CE file using explicit kind.
//
// This is useful for JSON files with arbitrary names,
// such as `spawnGearPresetFiles` and `objectSpawnersArr` entries.
func LoadFileAs(kind Kind, path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ce file %q: %w", path, err)
	}

	value, err := kind.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("decode ce file %q: %w", path, err)
	}

	return value, nil
}

// SaveFile stores CE file by detected kind.
func SaveFile(path string, value any) error {
	kind := DetectKind(path)
	if kind == KindUnknown {
		if typ := reflect.TypeOf(value); typ != nil {
			if typ.Kind() == reflect.Pointer {
				typ = typ.Elem()
			}

			kind = modelKinds[typ]
		}
	}

	if kind == KindUnknown {
		return fmt.Errorf("%w: %s", ErrUnknownFileKind, path)
	}

	return SaveFileAs(kind, path, value)
}

// SaveFileAs stores CE file using explicit kind.
//
// This is useful for JSON files with arbitrary names,
// such as `spawnGearPresetFiles` and `objectSpawnersArr` entries.
func SaveFileAs(kind Kind, path string, value any) error {
	data, err := kind.Encode(value)
	if err != nil {
		return fmt.Errorf("encode ce file %q: %w", path, err)
	}

	if err := fileio.WriteAtomic(path, data); err != nil {
		return fmt.Errorf("write ce file %q: %w", path, err)
	}

	return nil
}
