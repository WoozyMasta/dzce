// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package ceproject

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/woozymasta/dzce/areaflags"
	maskio "github.com/woozymasta/dzce/areaflags/mask"
	"github.com/woozymasta/dzce/internal/fileio"
	"github.com/woozymasta/dzce/model"
)

// Pipeline configures high-level CEProject forward and restore flows.
type Pipeline struct {
	// ConfigPath is CEProject `zg-config` path (input for Forward, output for Restore).
	ConfigPath string

	// LayersDir is layer mask directory (input for Forward, output for Restore).
	LayersDir string

	// TerritoriesDir is `*_territories.xml` directory (output for Forward, input for Restore).
	TerritoriesDir string

	// AreaFlagsMapPath is `areaflags.map` path (output for Forward, input for Restore).
	AreaFlagsMapPath string
}

// ForwardResult reports forward pipeline output stats.
type ForwardResult struct {
	// LayerMaskCount is number of CEProject layers in config.
	LayerMaskCount int

	// TerritoryFileCount is number of written `*_territories.xml` files.
	TerritoryFileCount int

	// AreaFlagsMapBytes is encoded `areaflags.map` size in bytes.
	AreaFlagsMapBytes int
}

// RestoreOptions controls reverse restoration behavior.
type RestoreOptions struct {
	// TemplateConfigPath preserves layer definitions and editor metadata from a project.
	// Without either explicit path, Restore uses an existing ConfigPath or synthetic names.
	TemplateConfigPath string

	// LimitsDefinitionPath names cfglimitsdefinition.xml for rebuilding active layers.
	// It takes precedence over an existing ConfigPath and excludes TemplateConfigPath.
	LimitsDefinitionPath string

	// LayerImageOptions controls output mask image format and options.
	LayerImageOptions maskio.EncodeOptions

	// RequireTerritories makes restore fail when TerritoriesDir is missing.
	RequireTerritories bool
}

// RestoreResult reports reverse pipeline output stats.
type RestoreResult struct {
	// LayerMaskCount is number of exported layer mask files.
	LayerMaskCount int

	// TerritoryFileCount is number of loaded `*_territories.xml` files.
	TerritoryFileCount int

	// AreaFlagsMapBytes is source `areaflags.map` size in bytes.
	AreaFlagsMapBytes int
}

// Forward builds `areaflags.map` and `*_territories.xml` outputs
// from CEProject `zg-config` and source layer masks.
func (pipeline Pipeline) Forward() (*ForwardResult, error) {
	if err := pipeline.validateForward(); err != nil {
		return nil, err
	}

	configData, err := os.ReadFile(pipeline.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("read CEProject config %q: %w", pipeline.ConfigPath, err)
	}

	config, err := model.DecodeXML[model.CEProjectConfigFile](configData)
	if err != nil {
		return nil, fmt.Errorf("decode CEProject config %q: %w", pipeline.ConfigPath, err)
	}

	// Validate before extraction folds duplicate territory names into a map.
	if pipeline.TerritoriesDir != "" && config.TerritoryTypeList != nil {
		names := make(projectNames)
		for _, item := range config.TerritoryTypeList.Types {
			if err := names.addTerritory(item.Name); err != nil {
				return nil, err
			}
		}
	}

	mapFile, err := BuildFromDir(config, pipeline.LayersDir)
	if err != nil {
		return nil, err
	}

	encodedMap, err := areaflags.Encode(mapFile)
	if err != nil {
		return nil, err
	}

	if err := ensureParentDirForFile(pipeline.AreaFlagsMapPath); err != nil {
		return nil, err
	}

	if err = fileio.WriteAtomic(pipeline.AreaFlagsMapPath, encodedMap); err != nil {
		return nil, fmt.Errorf("write area flags %q: %w", pipeline.AreaFlagsMapPath, err)
	}

	territoryFiles := ExtractTerritories(config)
	if pipeline.TerritoriesDir != "" {
		if err := SaveTerritories(territoryFiles, pipeline.TerritoriesDir); err != nil {
			return nil, err
		}
	}

	layerMaskCount := 0
	if config != nil && config.Layers != nil {
		layerMaskCount = len(config.Layers.Layers)
	}

	return &ForwardResult{
		LayerMaskCount:     layerMaskCount,
		TerritoryFileCount: len(territoryFiles),
		AreaFlagsMapBytes:  len(encodedMap),
	}, nil
}

// Restore reconstructs CEProject `zg-config` and layer masks
// from `areaflags.map` and optional `*_territories.xml` files.
func (pipeline Pipeline) Restore(
	options RestoreOptions,
) (*RestoreResult, error) {
	if err := pipeline.validateRestore(); err != nil {
		return nil, err
	}

	if options.TemplateConfigPath != "" && options.LimitsDefinitionPath != "" {
		return nil, errors.New("specify either TemplateConfigPath or LimitsDefinitionPath, not both")
	}

	mapData, err := os.ReadFile(pipeline.AreaFlagsMapPath)
	if err != nil {
		return nil, fmt.Errorf("read area flags %q: %w", pipeline.AreaFlagsMapPath, err)
	}

	mapFile, err := areaflags.Decode(mapData)
	if err != nil {
		return nil, err
	}

	config, err := loadRestoreConfig(mapFile, options, pipeline.ConfigPath)
	if err != nil {
		return nil, err
	}

	territoryFiles, err := loadTerritoryFilesForRestore(
		pipeline.TerritoriesDir,
		options.RequireTerritories,
	)
	if err != nil {
		return nil, err
	}

	// Without territory exports the template is the only source of zone data.
	if len(territoryFiles) != 0 {
		ApplyTerritories(config, territoryFiles)
	}

	// Only source files can supply pixels for layers with both masks clear.
	layerDir := pipeline.LayersDir
	if _, statErr := os.Stat(layerDir); errors.Is(statErr, os.ErrNotExist) {
		layerDir = ""
	} else if statErr != nil {
		return nil, fmt.Errorf("stat layer directory %q: %w", layerDir, statErr)
	}

	masks, err := ExportMasksWithLayerDir(config, mapFile, layerDir)
	if err != nil {
		return nil, err
	}

	encodedConfig, err := model.EncodeXML(config)
	if err != nil {
		return nil, err
	}

	if err := ensureParentDirForFile(pipeline.ConfigPath); err != nil {
		return nil, err
	}

	if err := SaveMasksWithOptions(
		masks,
		pipeline.LayersDir,
		options.LayerImageOptions,
	); err != nil {
		return nil, err
	}

	if err = fileio.WriteAtomic(pipeline.ConfigPath, encodedConfig); err != nil {
		return nil, fmt.Errorf("write CEProject config %q: %w", pipeline.ConfigPath, err)
	}

	return &RestoreResult{
		LayerMaskCount:     len(masks),
		TerritoryFileCount: len(territoryFiles),
		AreaFlagsMapBytes:  len(mapData),
	}, nil
}

// LoadTerritories loads all `*.xml` files
// as `*_territories.xml` payloads keyed by basename without extension.
func LoadTerritories(dir string) (map[string]*model.TerritoryFile, error) {
	output := map[string]*model.TerritoryFile{}
	if strings.TrimSpace(dir) == "" {
		return output, ErrEmptyTerritoryDirPath
	}

	names, err := fileio.ReadDirNames(dir)
	if err != nil {
		return nil, fmt.Errorf("read territory directory %q: %w", dir, err)
	}

	seen := make(projectNames)

	for _, fileName := range names {
		path := filepath.Join(dir, fileName)

		info, statErr := os.Lstat(path)
		if statErr != nil {
			return nil, fmt.Errorf("stat territory path %q: %w", path, statErr)
		}

		if info.IsDir() {
			continue
		}

		if !strings.EqualFold(filepath.Ext(fileName), ".xml") {
			continue
		}

		base := strings.TrimSpace(strings.TrimSuffix(fileName, filepath.Ext(fileName)))
		if base == "" {
			continue
		}

		if err := seen.add(base); err != nil {
			return nil, err
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, fmt.Errorf("read territory file %q: %w", path, readErr)
		}

		file, decodeErr := model.DecodeXML[model.TerritoryFile](data)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode territory file %q: %w", path, decodeErr)
		}

		output[base] = file
	}

	return output, nil
}

// SaveTerritories writes territory payloads into `<name>.xml` files in deterministic order.
func SaveTerritories(
	files map[string]*model.TerritoryFile,
	dir string,
) error {
	if strings.TrimSpace(dir) == "" {
		return ErrEmptyTerritoryDirPath
	}

	keys := make([]string, 0, len(files))
	for name := range files {
		keys = append(keys, name)
	}

	sort.Strings(keys)

	names := make(projectNames, len(keys))
	for _, key := range keys {
		if files[key] != nil {
			if err := names.addTerritory(key); err != nil {
				return err
			}
		}
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir %q: %w", dir, err)
	}

	for _, key := range keys {
		file := files[key]
		if file == nil {
			continue
		}

		fileName := normalizeTerritoryFileName(key)

		encoded, err := model.EncodeXML(file)
		if err != nil {
			return err
		}

		path := filepath.Join(dir, fileName)
		if err = fileio.WriteAtomic(path, encoded); err != nil {
			return fmt.Errorf("write territory file %q: %w", path, err)
		}
	}

	return nil
}

// validateForward validates required paths for forward flow.
func (pipeline Pipeline) validateForward() error {
	if strings.TrimSpace(pipeline.ConfigPath) == "" {
		return errors.New("empty CEProject config path")
	}

	if strings.TrimSpace(pipeline.LayersDir) == "" {
		return errors.New("empty CEProject layers directory path")
	}

	if strings.TrimSpace(pipeline.AreaFlagsMapPath) == "" {
		return errors.New("empty area flags output path")
	}

	return nil
}

// validateRestore validates required paths for reverse flow.
func (pipeline Pipeline) validateRestore() error {
	if strings.TrimSpace(pipeline.AreaFlagsMapPath) == "" {
		return errors.New("empty area flags input path")
	}

	if strings.TrimSpace(pipeline.ConfigPath) == "" {
		return errors.New("empty CEProject config output path")
	}

	if strings.TrimSpace(pipeline.LayersDir) == "" {
		return errors.New("empty CEProject layers output directory path")
	}

	return nil
}

// ensureParentDirForFile creates parent directory for file path.
func ensureParentDirForFile(path string) error {
	parent := filepath.Dir(path)
	if parent == "." || parent == "" {
		return nil
	}

	if err := os.MkdirAll(parent, 0o700); err != nil {
		return fmt.Errorf("mkdir %q: %w", parent, err)
	}

	return nil
}

// addTerritory compares output stems with or without the optional XML suffix.
func (names projectNames) addTerritory(name string) error {
	file := normalizeTerritoryFileName(name)

	return names.add(strings.TrimSuffix(file, filepath.Ext(file)))
}

// normalizeTerritoryFileName normalizes territory output file name.
func normalizeTerritoryFileName(name string) string {
	base := strings.TrimSpace(name)
	if base == "" {
		return ""
	}

	if strings.EqualFold(filepath.Ext(base), ".xml") {
		return base
	}

	return base + ".xml"
}

// loadRestoreConfig uses an implicit template only when no input path was supplied.
func loadRestoreConfig(
	mapFile *areaflags.Map,
	options RestoreOptions,
	outputPath string,
) (*model.CEProjectConfigFile, error) {
	if path := options.LimitsDefinitionPath; path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read limits definition %q: %w", path, err)
		}

		limits, err := model.DecodeXML[model.LimitsDefinitionFile](data)
		if err != nil {
			return nil, fmt.Errorf("decode limits definition %q: %w", path, err)
		}

		return BuildConfig(mapFile, limits)
	}

	path := options.TemplateConfigPath
	if path == "" {
		path = outputPath
	}

	data, err := os.ReadFile(path)
	if options.TemplateConfigPath == "" && errors.Is(err, os.ErrNotExist) {
		return BuildConfig(mapFile, nil)
	}

	if err != nil {
		return nil, fmt.Errorf("read restore template %q: %w", path, err)
	}

	config, err := model.DecodeXML[model.CEProjectConfigFile](data)
	if err != nil {
		return nil, fmt.Errorf("decode restore template %q: %w", path, err)
	}

	return config, nil
}

// loadTerritoryFilesForRestore loads territory directory for reverse flow.
func loadTerritoryFilesForRestore(
	dir string,
	required bool,
) (map[string]*model.TerritoryFile, error) {
	if strings.TrimSpace(dir) == "" {
		if required {
			return nil, ErrEmptyTerritoryDirPath
		}

		return map[string]*model.TerritoryFile{}, nil
	}

	files, err := LoadTerritories(dir)
	if err == nil {
		return files, nil
	}

	if errors.Is(err, os.ErrNotExist) && !required {
		return map[string]*model.TerritoryFile{}, nil
	}

	return nil, err
}
