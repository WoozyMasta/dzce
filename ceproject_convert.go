// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const (
	// ceProjectUsageRasterXOffset aligns usage mask pixels with areaflags raster.
	ceProjectUsageRasterXOffset = 0
	// ceProjectValueOnlyRasterXOffset aligns value-only mask pixels.
	ceProjectValueOnlyRasterXOffset = 0
)

// maskPaths groups candidate paths by case-insensitive layer name.
type maskPaths map[string][]string

// territoryZoneKey identifies a zone by all exported attributes within a territory type.
type territoryZoneKey struct {
	color string                 // Parent color, which may repeat across territories.
	zone  CEProjectTerritoryZone // Exported attributes only, with D cleared.
}

// territoryZoneSource retains the original owner and the editor-only zone attribute.
type territoryZoneSource struct {
	owner *CEProjectTerritory // Nil for an ambiguous match.
	d     string              // Original attribute, including absence.
}

// BuildAreaFlagsFromCEProjectLayerDir builds `areaflags.map` from CEProject config
// and `layers/*.tga` masks (mapped by `<layer name>.tga`).
func BuildAreaFlagsFromCEProjectLayerDir(
	config *CEProjectConfigFile,
	layerDir string,
) (*AreaFlagsMapFile, error) {
	if config == nil {
		return nil, ErrNilCEProjectConfig
	}

	if config.Layers == nil {
		return nil, ErrMissingCEProjectLayers
	}

	masks, err := loadCEProjectLayerMasksFromDir(config, layerDir)
	if err != nil {
		return nil, err
	}

	return BuildAreaFlagsFromCEProjectMasks(config, masks)
}

// BuildAreaFlagsFromCEProjectMasks builds `areaflags.map` from CEProject config
// and already loaded masks keyed by layer name.
func BuildAreaFlagsFromCEProjectMasks(
	config *CEProjectConfigFile,
	masks map[string]*MaskImage,
) (*AreaFlagsMapFile, error) {
	if config == nil {
		return nil, ErrNilCEProjectConfig
	}

	if config.Layers == nil {
		return nil, ErrMissingCEProjectLayers
	}

	if err := validateLayerNames(config.Layers.Layers); err != nil {
		return nil, err
	}

	layerSize, worldSize, err := projectDimensions(config)
	if err != nil {
		return nil, err
	}

	usageBits, valueBits, err := projectDepths(config.Areas)
	if err != nil {
		return nil, err
	}

	layerByteSize, err := (AreaFlagsHeader{
		LayerWidth:  layerSize,
		LayerHeight: layerSize,
	}).LayerByteSize()
	if err != nil {
		return nil, err
	}

	layerCount := int(usageBits + valueBits)
	file := &AreaFlagsMapFile{
		Header: AreaFlagsHeader{
			LayerWidth:  layerSize,
			LayerHeight: layerSize,
			WorldWidth:  worldSize,
			WorldHeight: worldSize,
			UsageBits:   usageBits,
			Reserved:    0,
		},
		Layers: make([]AreaFlagsLayer, layerCount),
	}

	for index := range file.Layers {
		file.Layers[index].Bits = make([]byte, layerByteSize)
	}

	for _, layer := range config.Layers.Layers {
		name := strings.TrimSpace(layer.Name)

		usageFlags, valueFlags, parseErr := projectLayerFlags(layer, usageBits, valueBits)
		if parseErr != nil {
			return nil, parseErr
		}

		mask, ok := masks[name]
		if !ok {
			continue
		}

		if mask == nil {
			return nil, fmt.Errorf("nil mask for layer %q", name)
		}

		if mask.Width != layerSize || mask.Height != layerSize {
			return nil, fmt.Errorf(
				"mask size mismatch for layer %q: %dx%d, want %dx%d",
				name,
				mask.Width,
				mask.Height,
				layerSize,
				layerSize,
			)
		}

		usageOffset, valueOffset := ceProjectRasterOffsets(usageFlags, valueFlags)

		for y := range layerSize {
			for x := range layerSize {
				pixel, readErr := mask.At(x, y)
				if readErr != nil {
					return nil, readErr
				}

				if pixel == 0 {
					continue
				}

				mapXUsage, usageOK := ceProjectMaskXToAreaFlagsX(
					x,
					layerSize,
					usageOffset,
				)
				mapXValue, valueOK := ceProjectMaskXToAreaFlagsX(
					x,
					layerSize,
					valueOffset,
				)

				mapY := layerSize - 1 - y

				for bit := range usageBits {
					if usageFlags&(uint32(1)<<bit) == 0 {
						continue
					}

					if !usageOK {
						continue
					}

					if setErr := setPackedBit(
						file.Layers[bit].Bits,
						layerSize,
						mapXUsage,
						mapY,
					); setErr != nil {
						return nil, setErr
					}
				}

				for bit := range valueBits {
					if valueFlags&(uint32(1)<<bit) == 0 {
						continue
					}

					if !valueOK {
						continue
					}

					index := usageBits + bit
					if setErr := setPackedBit(
						file.Layers[index].Bits,
						layerSize,
						mapXValue,
						mapY,
					); setErr != nil {
						return nil, setErr
					}
				}
			}
		}
	}

	return file, nil
}

// ExportAreaFlagsBitMasksToTGADir exports all usage/value bit-planes into individual `.tga` files.
func ExportAreaFlagsBitMasksToTGADir(
	file *AreaFlagsMapFile,
	dir string,
) error {
	if file == nil {
		return ErrNilAreaFlagsFile
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir %q: %w", dir, err)
	}

	valueBits, err := file.ValueBits()
	if err != nil {
		return err
	}

	for bit := uint32(0); bit < file.Header.UsageBits; bit++ {
		mask, maskErr := file.MaskFromLayer(int(bit))
		if maskErr != nil {
			return maskErr
		}

		name := fmt.Sprintf("usage_bit_%02d.tga", bit)
		if writeErr := SaveTGAMaskFile(filepath.Join(dir, name), mask); writeErr != nil {
			return writeErr
		}
	}

	for bit := range valueBits {
		mask, maskErr := file.MaskFromLayer(int(file.Header.UsageBits + bit))
		if maskErr != nil {
			return maskErr
		}

		name := fmt.Sprintf("value_bit_%02d.tga", bit)
		if writeErr := SaveTGAMaskFile(filepath.Join(dir, name), mask); writeErr != nil {
			return writeErr
		}
	}

	return nil
}

// ExportCEProjectLayerMasksFromAreaFlags projects bit-planes back
// into masks by layer `usage_flags`/`value_flags` definitions from CEProject config.
//
// It rejects templates that cannot reproduce all active flags at every pixel.
func ExportCEProjectLayerMasksFromAreaFlags(
	config *CEProjectConfigFile,
	file *AreaFlagsMapFile,
) (map[string]*MaskImage, error) {
	if config == nil {
		return nil, ErrNilCEProjectConfig
	}

	if config.Layers == nil {
		return nil, ErrMissingCEProjectLayers
	}

	if err := file.Validate(); err != nil {
		return nil, err
	}

	valueBits, err := file.ValueBits()
	if err != nil {
		return nil, err
	}

	if err := validateProjectTemplate(config, file.Header, valueBits); err != nil {
		return nil, err
	}

	layers := config.Layers.Layers
	if err := validateLayerNames(layers); err != nil {
		return nil, err
	}

	groups := make([]uint64, len(layers))
	for i, layer := range layers {
		usageFlags, valueFlags, parseErr := projectLayerFlags(layer, file.Header.UsageBits, valueBits)
		if parseErr != nil {
			return nil, parseErr
		}

		groups[i] = uint64(usageFlags) | uint64(valueFlags)<<file.Header.UsageBits
	}

	if err := validatePlaneCoverage(file, groups); err != nil {
		return nil, err
	}

	output := make(map[string]*MaskImage, len(layers))
	for i, layer := range layers {
		name := strings.TrimSpace(layer.Name)
		usageFlags := uint32(groups[i]&math.MaxUint32) & ((1 << file.Header.UsageBits) - 1)
		valueFlags := uint32((groups[i] >> file.Header.UsageBits) & math.MaxUint32)

		mask, maskErr := NewMaskImage(file.Header.LayerWidth, file.Header.LayerHeight)
		if maskErr != nil {
			return nil, maskErr
		}

		// CEProject does not store zero/zero layers in areaflags payload.
		// Keep them empty on projection.
		if usageFlags == 0 && valueFlags == 0 {
			output[name] = mask

			continue
		}

		usageOffset, valueOffset := ceProjectRasterOffsets(usageFlags, valueFlags)

		for y := range file.Header.LayerHeight {
			for x := range file.Header.LayerWidth {
				usageOK := usageFlags == 0
				valueOK := valueFlags == 0

				mapXUsage, usageXOK := ceProjectMaskXToAreaFlagsX(
					x,
					file.Header.LayerWidth,
					usageOffset,
				)
				mapXValue, valueXOK := ceProjectMaskXToAreaFlagsX(
					x,
					file.Header.LayerWidth,
					valueOffset,
				)

				mapY := file.Header.LayerHeight - 1 - y

				if usageFlags != 0 {
					if !usageXOK {
						usageOK = false
					} else {
						for bit := range file.Header.UsageBits {
							if usageFlags&(uint32(1)<<bit) == 0 {
								continue
							}

							set, readErr := getPackedBit(
								file.Layers[bit].Bits,
								file.Header.LayerWidth,
								mapXUsage,
								mapY,
							)
							if readErr != nil {
								return nil, readErr
							}

							if !set {
								usageOK = false

								break
							}

							usageOK = true
						}
					}
				}

				if valueFlags != 0 {
					if !valueXOK {
						valueOK = false
					} else {
						for bit := range valueBits {
							if valueFlags&(uint32(1)<<bit) == 0 {
								continue
							}

							index := file.Header.UsageBits + bit

							set, readErr := getPackedBit(
								file.Layers[index].Bits,
								file.Header.LayerWidth,
								mapXValue,
								mapY,
							)
							if readErr != nil {
								return nil, readErr
							}

							if !set {
								valueOK = false

								break
							}

							valueOK = true
						}
					}
				}

				if usageOK && valueOK {
					if setErr := mask.Set(x, y, 255); setErr != nil {
						return nil, setErr
					}
				}
			}
		}

		output[name] = mask
	}

	return output, nil
}

// ExportCEProjectLayerMasksFromAreaFlagsWithLayerDir projects masks from `areaflags.map`
// and restores zero/zero layers from CEProject source layer directory when available.
func ExportCEProjectLayerMasksFromAreaFlagsWithLayerDir(
	config *CEProjectConfigFile,
	file *AreaFlagsMapFile,
	layerDir string,
) (map[string]*MaskImage, error) {
	output, err := ExportCEProjectLayerMasksFromAreaFlags(config, file)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(layerDir) == "" {
		return output, nil
	}

	paths, err := indexMaskFilesByBaseName(layerDir)
	if err != nil {
		return nil, err
	}

	for _, layer := range config.Layers.Layers {
		usage, value, parseErr := projectLayerFlags(layer, 32, 32)
		if parseErr != nil {
			return nil, parseErr
		}

		if usage != 0 || value != 0 {
			continue
		}

		name := strings.TrimSpace(layer.Name)

		path, err := paths.lookup(name)
		if err != nil {
			return nil, err
		}

		if path == "" {
			continue
		}

		mask, _, loadErr := LoadMaskImageFile(path)
		if loadErr != nil {
			return nil, fmt.Errorf("load source overlay %q: %w", path, loadErr)
		}

		if mask.Width != file.Header.LayerWidth || mask.Height != file.Header.LayerHeight {
			return nil, fmt.Errorf(
				"zero/zero layer mask size mismatch for layer %q: %dx%d, want %dx%d",
				name,
				mask.Width,
				mask.Height,
				file.Header.LayerWidth,
				file.Header.LayerHeight,
			)
		}

		output[name] = mask
	}

	return output, nil
}

// SaveCEProjectLayerMasksToDir writes projected CEProject masks to directory.
func SaveCEProjectLayerMasksToDir(
	masks map[string]*MaskImage,
	dir string,
) error {
	return SaveCEProjectLayerMasksToDirWithOptions(
		masks,
		dir,
		MaskImageEncodeOptions{Format: MaskImageFormatTGA},
	)
}

// SaveCEProjectLayerMasksToDirWithOptions writes projected CEProject masks
// to directory using selected image format.
func SaveCEProjectLayerMasksToDirWithOptions(
	masks map[string]*MaskImage,
	dir string,
	options MaskImageEncodeOptions,
) error {
	names := make([]string, 0, len(masks))
	for name := range masks {
		names = append(names, name)
	}

	sort.Strings(names)

	format := normalizeMaskImageFormat(options.Format)
	if format == "" {
		format = MaskImageFormatTGA
	}

	if !validProjectLayerName(format) {
		return fmt.Errorf("invalid layer extension %q", format)
	}

	options.Format = format
	extension := "." + format
	reserved := make(projectNames, len(names))

	for _, name := range names {
		if err := reserved.add(name); err != nil {
			return err
		}

		mask := masks[name]
		if mask == nil {
			return fmt.Errorf("mask %q: %w", name, ErrNilMaskImage)
		}

		if err := validateMaskPixelBuffer(mask); err != nil {
			return fmt.Errorf("mask %q: %w", name, err)
		}
	}

	blankName := strings.TrimSpace(options.BlankLayerFileName)
	if blankName == "" {
		blankName = "_blank"
	}

	if options.ReuseBlankLayerFile && !validProjectLayerName(blankName) {
		return fmt.Errorf("invalid blank layer name %q", blankName)
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir %q: %w", dir, err)
	}

	sources := make(map[[2]uint32]string)

	for _, name := range names {
		path := filepath.Join(dir, name+extension)
		mask := masks[name]

		if !options.ReuseBlankLayerFile || !isMaskImageBlank(mask) {
			if err := SaveMaskImageFileWithOptions(path, mask, options); err != nil {
				return err
			}

			continue
		}

		size := [2]uint32{mask.Width, mask.Height}
		source := sources[size]

		if source == "" {
			base := reserved.reserveBlank(blankName)
			source = filepath.Join(dir, base+extension)

			if err := SaveMaskImageFileWithOptions(source, mask, options); err != nil {
				return err
			}

			sources[size] = source
		}

		if err := linkOrCopyFile(source, path); err != nil {
			return err
		}
	}

	return nil
}

// ExtractTerritoryFilesFromCEProjectConfig converts CEProject territory list
// to `*_territories.xml` payloads keyed by territory type name.
func ExtractTerritoryFilesFromCEProjectConfig(
	config *CEProjectConfigFile,
) map[string]*TerritoryFile {
	output := map[string]*TerritoryFile{}
	if config == nil || config.TerritoryTypeList == nil {
		return output
	}

	for _, item := range config.TerritoryTypeList.Types {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}

		file := &TerritoryFile{}

		for _, territory := range item.Territories {
			block := TerritoryBlock{
				Color: strings.TrimSpace(territory.Color),
			}

			for i := range territory.Zones {
				zone := &territory.Zones[i]
				block.Zones = append(block.Zones, TerritoryZone{
					Name: zone.Name,
					SMin: zone.SMin,
					SMax: zone.SMax,
					DMin: zone.DMin,
					DMax: zone.DMax,
					X:    zone.X,
					Z:    zone.Z,
					R:    zone.R,
				})
			}

			file.Territories = append(file.Territories, block)
		}

		output[name] = file
	}

	return output
}

// ApplyTerritoryFilesToCEProjectConfig writes `*_territories.xml` payloads
// into the CEProject territory list. Unambiguous template matches retain
// their editor-only name, visibility and zone attributes.
func ApplyTerritoryFilesToCEProjectConfig(
	config *CEProjectConfigFile,
	files map[string]*TerritoryFile,
) {
	if config == nil {
		return
	}

	if config.TerritoryTypeList == nil {
		config.TerritoryTypeList = &CEProjectTerritoryTypeList{}
	}

	keys := make([]string, 0, len(files))
	for name := range files {
		keys = append(keys, name)
	}

	sort.Strings(keys)

	templates := make(map[string][]CEProjectTerritory)

	for _, item := range config.TerritoryTypeList.Types {
		name := strings.TrimSpace(item.Name)
		templates[name] = append(templates[name], item.Territories...)
	}

	config.TerritoryTypeList.Types = make([]CEProjectTerritoryType, 0, len(keys))

	for _, key := range keys {
		name := strings.TrimSuffix(strings.TrimSpace(key), ".xml")
		if name == "" {
			continue
		}

		source := files[key]
		if source == nil {
			continue
		}

		item := CEProjectTerritoryType{Name: name}

		for territoryIndex, block := range source.Territories {
			color := strings.TrimSpace(block.Color)
			if color == "" {
				color = syntheticTerritoryColor(name, territoryIndex)
			}

			territory := CEProjectTerritory{
				Name:    inferCEProjectTerritoryName(block, territoryIndex),
				Visible: "0",
				Color:   color,
			}

			for i := range block.Zones {
				zone := &block.Zones[i]
				territory.Zones = append(territory.Zones, CEProjectTerritoryZone{
					Name: zone.Name,
					SMin: zone.SMin,
					SMax: zone.SMax,
					DMin: zone.DMin,
					DMax: zone.DMax,
					X:    zone.X,
					Z:    zone.Z,
					R:    zone.R,
				})
			}

			item.Territories = append(item.Territories, territory)
		}

		restoreTerritoryMetadata(item.Territories, templates[name])

		config.TerritoryTypeList.Types = append(config.TerritoryTypeList.Types, item)
	}
}

// indexTerritoryZones marks duplicate tuples as ambiguous instead of picking an arbitrary owner.
func indexTerritoryZones(territories []CEProjectTerritory) map[territoryZoneKey]territoryZoneSource {
	index := make(map[territoryZoneKey]territoryZoneSource)

	for i := range territories {
		owner := &territories[i]
		color := strings.TrimSpace(owner.Color)

		for j := range owner.Zones {
			key := territoryZoneKey{color: color, zone: owner.Zones[j]}
			source := territoryZoneSource{owner: owner, d: key.zone.D}
			key.zone.D = ""

			if _, duplicate := index[key]; duplicate {
				source = territoryZoneSource{}
			}

			index[key] = source
		}
	}

	return index
}

// sameTerritoryExport compares the ordered attributes that survive a territory export.
func sameTerritoryExport(a, b CEProjectTerritory) bool {
	if strings.TrimSpace(a.Color) != strings.TrimSpace(b.Color) || len(a.Zones) != len(b.Zones) {
		return false
	}

	for i := range a.Zones {
		left, right := a.Zones[i], b.Zones[i]
		left.D, right.D = "", ""

		if left != right {
			return false
		}
	}

	return true
}

// uniqueTerritory finds an intact block even when individual zones repeat.
func uniqueTerritory(block CEProjectTerritory, candidates []CEProjectTerritory) *CEProjectTerritory {
	var match *CEProjectTerritory

	for i := range candidates {
		if !sameTerritoryExport(block, candidates[i]) {
			continue
		}

		if match != nil {
			return nil
		}

		match = &candidates[i]
	}

	return match
}

// copyTerritoryMetadata keeps the imported zones independent of the original project.
func copyTerritoryMetadata(dst, src *CEProjectTerritory) {
	dst.Name = src.Name
	dst.Visible = src.Visible

	for i := range dst.Zones {
		dst.Zones[i].D = src.Zones[i].D
	}
}

// restoreTerritoryMetadata matches full exported tuples in both directions.
// A reordered zone keeps D. A split or merged territory cannot inherit a label.
func restoreTerritoryMetadata(current, template []CEProjectTerritory) {
	if len(template) == 0 || len(current) == 0 {
		return
	}

	// With the original order intact, even indistinguishable blocks keep their metadata.
	if slices.EqualFunc(current, template, sameTerritoryExport) {
		for i := range current {
			copyTerritoryMetadata(&current[i], &template[i])
		}

		return
	}

	previous := indexTerritoryZones(template)
	incoming := indexTerritoryZones(current)

	for i := range current {
		var owner *CEProjectTerritory

		territory := &current[i]
		matched := 0

		for j := range territory.Zones {
			key := territoryZoneKey{color: territory.Color, zone: territory.Zones[j]}
			source := previous[key]

			if source.owner == nil || incoming[key].owner == nil {
				continue
			}

			territory.Zones[j].D = source.d
			if owner == nil {
				owner = source.owner
			}

			if source.owner == owner {
				matched++
			}
		}

		if owner != nil && matched == len(territory.Zones) && matched == len(owner.Zones) {
			territory.Name = owner.Name
			territory.Visible = owner.Visible

			continue
		}

		// Empty territories and repeated zones cannot be identified by single zones.
		source := uniqueTerritory(*territory, template)
		if source != nil && uniqueTerritory(*territory, current) == territory {
			copyTerritoryMetadata(territory, source)
		}
	}
}

// inferCEProjectTerritoryName picks a stable territory name when not preserved.
func inferCEProjectTerritoryName(block TerritoryBlock, index int) string {
	if len(block.Zones) > 0 && strings.TrimSpace(block.Zones[0].Name) != "" {
		return block.Zones[0].Name
	}

	return fmt.Sprintf("Territory_%02d", index+1)
}

// isMaskImageBlank reports whether mask has no non-zero pixels.
func isMaskImageBlank(mask *MaskImage) bool {
	for _, pixel := range mask.Pixels {
		if pixel != 0 {
			return false
		}
	}

	return true
}

// linkOrCopyFile links destination to source, copying when hard links are unavailable.
func linkOrCopyFile(source string, destination string) error {
	if source == destination {
		return nil
	}

	if err := os.Link(source, destination); err == nil {
		return nil
	}

	// Stage a replacement link without removing the current layer first.
	dir, err := os.MkdirTemp(filepath.Dir(destination), ".dzce-link-*")
	if err == nil {
		staged := filepath.Join(dir, "layer")
		defer func() {
			_ = os.Remove(staged)
			_ = os.Remove(dir)
		}()

		if err := os.Link(source, staged); err == nil {
			return replaceFileAtomic(staged, destination)
		}
	}

	data, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read blank layer %q: %w", source, err)
	}

	if err = writeFileAtomic(destination, data); err != nil {
		return fmt.Errorf("write blank layer %q: %w", destination, err)
	}

	return nil
}

// loadCEProjectLayerMasksFromDir loads mask files mapped by CEProject layer names.
// Mask file extension is arbitrary and resolved by registered image codecs.
func loadCEProjectLayerMasksFromDir(
	config *CEProjectConfigFile,
	layerDir string,
) (map[string]*MaskImage, error) {
	layerFiles, err := indexMaskFilesByBaseName(layerDir)
	if err != nil {
		return nil, err
	}

	output := make(map[string]*MaskImage, len(config.Layers.Layers))
	for _, layer := range config.Layers.Layers {
		name := strings.TrimSpace(layer.Name)
		if name == "" {
			return nil, ErrEmptyLayerName
		}

		path, err := layerFiles.lookup(name)
		if err != nil {
			return nil, err
		}

		if path == "" {
			// Missing layer file is treated as empty mask.
			continue
		}

		mask, _, loadErr := LoadMaskImageFile(path)
		if loadErr != nil {
			return nil, fmt.Errorf("load layer mask %q from %q: %w", name, path, loadErr)
		}

		output[name] = mask
	}

	return output, nil
}

// lookup checks ambiguity only for requested layers, ignoring unrelated files.
func (paths maskPaths) lookup(name string) (string, error) {
	matches := paths[strings.ToLower(name)]
	switch len(matches) {
	case 0:
		return "", nil

	case 1:
		return matches[0], nil

	default:
		return "", fmt.Errorf("ambiguous masks for layer %q: %v", name, matches)
	}
}

// indexMaskFilesByBaseName retains only the best candidates for each name.
// TGA takes precedence over other extensions regardless of directory order.
func indexMaskFilesByBaseName(dir string) (maskPaths, error) {
	names, err := readDirNamesSorted(dir)
	if err != nil {
		return nil, fmt.Errorf("read CEProject layer directory %q: %w", dir, err)
	}

	output := make(maskPaths, len(names))
	for _, name := range names {
		path := filepath.Join(dir, name)

		info, statErr := os.Lstat(path)
		if statErr != nil {
			return nil, fmt.Errorf("stat CEProject layer path %q: %w", path, statErr)
		}

		if info.IsDir() {
			continue
		}

		ext := filepath.Ext(name)
		if ext == "" {
			continue
		}

		base := strings.TrimSuffix(name, ext)
		base = strings.TrimSpace(base)

		if base == "" {
			continue
		}

		key := strings.ToLower(base)
		matches := output[key]

		if len(matches) != 0 {
			currentTGA := strings.EqualFold(filepath.Ext(matches[0]), ".tga")
			newTGA := strings.EqualFold(ext, ".tga")

			if currentTGA && !newTGA {
				continue
			}

			if newTGA && !currentTGA {
				matches = nil
			}
		}

		output[key] = append(matches, path)
	}

	return output, nil
}

// ceProjectRasterOffsets returns X offsets for usage and value sections.
func ceProjectRasterOffsets(usageFlags uint32, valueFlags uint32) (int, int) {
	usageOffset := ceProjectUsageRasterXOffset
	valueOffset := ceProjectUsageRasterXOffset

	// Value-only layers align directly with value section coordinates.
	if usageFlags == 0 && valueFlags != 0 {
		valueOffset = ceProjectValueOnlyRasterXOffset
	}

	return usageOffset, valueOffset
}

// ceProjectMaskXToAreaFlagsX maps CEProject mask X coordinate to areaflags X.
func ceProjectMaskXToAreaFlagsX(maskX uint32, width uint32, offset int) (uint32, bool) {
	const maxUint32Int64 = int64(^uint32(0))

	if offset < 0 {
		shift64 := -int64(offset)
		if shift64 > maxUint32Int64 {
			return 0, false
		}

		shift := uint32(shift64)
		if maskX < shift {
			return 0, false
		}

		mapped := maskX - shift
		if mapped >= width {
			return 0, false
		}

		return mapped, true
	}

	shift64 := int64(offset)
	if shift64 > maxUint32Int64 {
		return 0, false
	}

	shift := uint32(shift64)
	if maskX > ^uint32(0)-shift {
		return 0, false
	}

	mapped := maskX + shift
	if mapped >= width {
		return 0, false
	}

	return mapped, true
}
