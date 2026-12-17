// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package mask

import (
	"sync"

	"github.com/woozymasta/dzce/areaflags"
	"github.com/woozymasta/tga"
)

const (
	// TGA is the TGA image format label.
	TGA = "tga"
)

var (
	// defaultTGAMaskEncodeOptions keeps TGA output compact for mostly binary masks.
	defaultTGAMaskEncodeOptions = tga.EncodeOptions{
		RLE: true,
	}

	// maskImageCodecs stores optional user-defined image codecs.
	maskImageCodecs = map[string]Codec{}
	// maskImageCodecOrder keeps deterministic decoder trial order.
	maskImageCodecOrder []string
	// maskImageCodecsMu protects mask image codec registry.
	maskImageCodecsMu sync.RWMutex
)

// DecodeFunc decodes raw image bytes into a CE mask.
type DecodeFunc func(data []byte) (*areaflags.Mask, error)

// EncodeFunc encodes CE mask payload into raw image bytes.
type EncodeFunc func(mask *areaflags.Mask, options EncodeOptions) ([]byte, error)

// Codec describes optional custom format codec.
type Codec struct {
	// Decode decodes image bytes into a mask.
	Decode DecodeFunc

	// Encode encodes mask payload into image bytes.
	Encode EncodeFunc
}

// EncodeOptions defines optional mask image encoding behavior.
type EncodeOptions struct {
	// CodecOptions is optional payload passed through to custom encoders.
	CodecOptions any

	// TGAOptions controls TGA-specific encode behavior.
	// Nil value uses package defaults (RLE on).
	TGAOptions *tga.EncodeOptions

	// Format selects target format.
	// Empty value means auto from output path extension in file helpers and TGA in byte helpers.
	Format string

	// BlankLayerFileName is optional base name (without extension)
	// for shared blank layer file used when ReuseBlankLayerFile is enabled.
	BlankLayerFileName string

	// ReuseBlankLayerFile enables deduplicated output
	// for fully empty masks in CEProject layer directory writers
	// by linking masks of the same dimensions to a shared file when possible.
	ReuseBlankLayerFile bool
}
