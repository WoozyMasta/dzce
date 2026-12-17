// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

/*
Package mask reads and writes grayscale images for DayZ area flag layers.
Use it to exchange masks between image editors and binary map tools.

[Load] and [Save] work with files. [Decode] detects the format of a byte slice,
while [Encode] takes an explicit format.
The resulting masks can be applied to a map with Map.SetLayerFromMask.

TGA support is built in.
Use [Register] to add a [Codec] for another format and [Unregister] to remove it.
*/
package mask
