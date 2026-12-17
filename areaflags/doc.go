// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package areaflags reads and writes binary areaflags.map files.
Use it to inspect or change the usage and value flags assigned to locations on a map.

[Decode] unpacks the map into a [Map] with one [Layer] per flag.
Usage layers come first, followed by value layers.
[Map.Validate] checks layer dimensions and storage before encoding.

Use [Map.MaskFromLayer] to edit a layer as a grayscale [Mask].
Write the changes back with [Map.SetLayerFromMask], then call [Encode].
For image files, use the mask package.
*/
package areaflags
