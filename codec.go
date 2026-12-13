// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// xmlDecodeError retains the decoder cursor for typed conversion failures.
type xmlDecodeError struct {
	err    error // err is the underlying XML or conversion failure.
	offset int   // offset is the decoder cursor after the last token.
}

// Decode reads a native file into the registered root model T.
func Decode[T any](data []byte) (*T, error) {
	kind, ok := modelKinds[reflect.TypeFor[T]()]
	if !ok {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedValue, reflect.TypeFor[T]())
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
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedValue, value)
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

	if err := writeFileAtomic(path, data); err != nil {
		return fmt.Errorf("write ce file %q: %w", path, err)
	}

	return nil
}

// Error preserves the public decoder's error text.
func (e *xmlDecodeError) Error() string { return "decode xml: " + e.err.Error() }

// Unwrap exposes the original decoder error.
func (e *xmlDecodeError) Unwrap() error { return e.err }

// decodeXML decodes XML payload into type T.
func decodeXML[T any](data []byte) (*T, error) {
	var value T

	return decodeXMLWithDefaults(data, value)
}

// decodeXMLWithDefaults retains initial values for omitted XML fields.
func decodeXMLWithDefaults[T any](data []byte, value T) (*T, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	root := false

	// DecodeElement stops at the closing tag. Check both sides of the root
	// without building a second index for callers that only need the model.
	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()

		if errors.Is(err, io.EOF) {
			if root {
				return &value, nil
			}

			err = ErrXMLRootCount
		}

		switch t := token.(type) {
		case xml.StartElement:
			if root {
				err = ErrXMLMultipleRootElements
			} else {
				root = true
				err = decoder.DecodeElement(&value, &t)
			}

		case xml.CharData:
			if start == 0 && bytes.HasPrefix(data, []byte("\uFEFF")) {
				t = bytes.TrimPrefix(t, []byte("\uFEFF"))
			}

			if len(bytes.Trim(t, " \t\r\n")) != 0 {
				err = ErrXMLTextOutsideRoot
			}
		}

		if err != nil {
			return nil, &xmlDecodeError{err: err, offset: int(decoder.InputOffset())}
		}
	}
}

// decodeJSON decodes a non-null JSON payload into type T.
func decodeJSON[T any](data []byte) (*T, error) {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil, ErrInvalidJSONRoot
	}

	var value T

	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	return &value, nil
}

// encodeJSON encodes type T into indented JSON payload.
func encodeJSON[T any](value *T) ([]byte, error) {
	if value == nil {
		return nil, fmt.Errorf("%w: nil", ErrUnsupportedValue)
	}

	data, err := json.MarshalIndent(value, "", "    ")
	if err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}

	if len(data) == 0 || data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}

	return data, nil
}

// encodeXML encodes type T into XML payload with header and indentation.
func encodeXML[T any](value *T) ([]byte, error) {
	if value == nil {
		return nil, fmt.Errorf("%w: nil", ErrUnsupportedValue)
	}

	buffer := bytes.NewBufferString(xml.Header)
	encoder := xml.NewEncoder(buffer)
	encoder.Indent("", "    ")

	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("encode xml: %w", err)
	}

	if err := encoder.Flush(); err != nil {
		return nil, fmt.Errorf("flush xml: %w", err)
	}

	if buffer.Len() == 0 || buffer.Bytes()[buffer.Len()-1] != '\n' {
		buffer.WriteByte('\n')
	}

	return buffer.Bytes(), nil
}

// castValue casts incoming value to `*T` or creates pointer from `T`.
func castValue[T any](value any) (*T, bool) {
	if pointer, ok := value.(*T); ok {
		return pointer, true
	}

	if direct, ok := value.(T); ok {
		return &direct, true
	}

	return nil, false
}
