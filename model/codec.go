// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
)

// XMLDecodeError retains the decoder cursor for typed conversion failures.
type XMLDecodeError struct {
	err    error // err is the underlying XML or conversion failure.
	Offset int   // offset is the decoder cursor after the last token.
}

// Error preserves the public decoder's error text.
func (e *XMLDecodeError) Error() string {
	return "decode xml: " + e.err.Error()
}

// Unwrap exposes the original decoder error.
func (e *XMLDecodeError) Unwrap() error {
	return e.err
}

// DecodeXML decodes XML payload into type T.
func DecodeXML[T any](data []byte) (*T, error) {
	var value T

	return DecodeXMLWithDefaults(data, value)
}

// DecodeXMLWithDefaults retains initial values for omitted XML fields.
func DecodeXMLWithDefaults[T any](data []byte, value T) (*T, error) {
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
			return nil, &XMLDecodeError{err: err, Offset: int(decoder.InputOffset())}
		}
	}
}

// DecodeJSON decodes a non-null JSON payload into type T.
func DecodeJSON[T any](data []byte) (*T, error) {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil, ErrInvalidJSONRoot
	}

	var value T

	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	return &value, nil
}

// EncodeJSON encodes type T into indented JSON payload.
func EncodeJSON[T any](value *T) ([]byte, error) {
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

// EncodeXML encodes type T into XML payload with header and indentation.
func EncodeXML[T any](value *T) ([]byte, error) {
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
