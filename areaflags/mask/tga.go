// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package mask

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/tga"
)

// DecodeTGA decodes TGA grayscale/truecolor payload into 8-bit mask.
func DecodeTGA(data []byte) (*areaflags.Mask, error) {
	decoded, err := tga.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode tga image: %w", err)
	}

	mask, err := areaflags.MaskFromImage(decoded)
	if err != nil {
		return nil, fmt.Errorf("convert tga to mask: %w", err)
	}

	return mask, nil
}

// EncodeTGA encodes 8-bit mask into RLE-compressed grayscale TGA.
func EncodeTGA(mask *areaflags.Mask) ([]byte, error) {
	return encodeTGAMaskWithOptions(mask, EncodeOptions{
		Format: TGA,
	})
}

// encodeTGAMaskWithOptions encodes mask with built-in TGA codec.
func encodeTGAMaskWithOptions(
	mask *areaflags.Mask,
	options EncodeOptions,
) ([]byte, error) {
	if err := mask.Validate(); err != nil {
		return nil, err
	}

	if mask.Width > 0xFFFF || mask.Height > 0xFFFF {
		return nil, errors.New("mask dimensions exceed tga uint16 bounds")
	}

	gray, err := mask.ToGrayImage()
	if err != nil {
		return nil, err
	}

	tgaOptions := defaultTGAMaskEncodeOptions
	if options.TGAOptions != nil {
		tgaOptions = *options.TGAOptions
	}

	var output bytes.Buffer

	if err = tga.EncodeWithOptions(&output, gray, &tgaOptions); err != nil {
		return nil, fmt.Errorf("encode tga image: %w", err)
	}

	return output.Bytes(), nil
}
