//go:build integration

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package integration_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/testutil"
	"github.com/woozymasta/dzce/model"
	"github.com/woozymasta/dzce/project"
	"github.com/woozymasta/dzce/validate"
)

// missionDirEnv overrides the official corpus with a local directory.
const missionDirEnv = "DZCE_EXTERNAL_MPMISSION_DIR"

// missionXMLNode stores XML element names, attributes, and child elements.
type missionXMLNode struct {
	name     string
	attrs    []xml.Attr
	children []*missionXMLNode
}

// TestRealMissionPatchXML checks scalar and record edits against the original catalog bytes.
func TestRealMissionPatchXML(t *testing.T) {
	for _, root := range missionRoots(t) {
		t.Run(filepath.Base(root), func(t *testing.T) {
			path := missionFile(root, filepath.Join("db", "types.xml"))

			data, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				t.Skip("mission has no types catalog")
			}

			if err != nil {
				t.Fatal(err)
			}

			catalog, err := dzce.Decode[model.TypesFile](data)
			if err != nil {
				t.Fatal(err)
			}

			checkCatalogEdits(t, data, catalog)

			for i := range catalog.Types {
				nominal := catalog.Types[i].Nominal
				if nominal == nil {
					continue
				}

				// Pick a marker absent from the source so the byte comparison is unambiguous.
				marker := 123456789
				for bytes.Contains(data, []byte(strconv.Itoa(marker))) {
					marker++
				}

				edit := editor.Edit{
					Path:  fmt.Sprintf("/type/%d/nominal", i),
					Value: json.RawMessage(strconv.Itoa(marker)),
				}

				got, err := patchTypes(data, edit)
				if err != nil {
					t.Fatal(err)
				}

				patched, err := dzce.Decode[model.TypesFile](got)
				if err != nil {
					t.Fatal(err)
				}

				if patched.Types[i].Nominal == nil || *patched.Types[i].Nominal != marker {
					t.Fatalf("wrong replacement at %s", edit.Path)
				}

				before, after, found := bytes.Cut(got, []byte(edit.Value))
				if !found || !bytes.HasPrefix(data, before) || !bytes.HasSuffix(data, after) {
					t.Fatalf("unexpected changes outside %s", edit.Path)
				}

				return
			}

			t.Skip("catalog has no nominal values")
		})
	}
}

// TestDecodeRealWorldFixtures validates codec compatibility
// for recognized files present in each mission.
func TestDecodeRealWorldFixtures(t *testing.T) {
	roots := missionRoots(t)

	kinds := []struct {
		kind dzce.Kind
		rel  string
	}{
		{kind: dzce.KindTypes, rel: filepath.Join("db", "types.xml")},
		{kind: dzce.KindEvents, rel: filepath.Join("db", "events.xml")},
		{kind: dzce.KindEconomy, rel: filepath.Join("db", "economy.xml")},
		{kind: dzce.KindGlobals, rel: filepath.Join("db", "globals.xml")},
		{kind: dzce.KindSpawnableTypes, rel: "cfgspawnabletypes.xml"},
		{kind: dzce.KindRandomPresets, rel: "cfgrandompresets.xml"},
		{kind: dzce.KindEconomyCore, rel: "cfgeconomycore.xml"},
		{kind: dzce.KindEnvironment, rel: "cfgenvironment.xml"},
		{kind: dzce.KindEventSpawns, rel: "cfgeventspawns.xml"},
		{kind: dzce.KindEventGroups, rel: "cfgeventgroups.xml"},
		{kind: dzce.KindPlayerSpawnPoints, rel: "cfgplayerspawnpoints.xml"},
		{kind: dzce.KindWeather, rel: "cfgweather.xml"},
		{kind: dzce.KindLimitsDefinition, rel: "cfglimitsdefinition.xml"},
		{kind: dzce.KindLimitsDefinitionUser, rel: "cfglimitsdefinitionuser.xml"},
		{kind: dzce.KindIgnoreList, rel: "cfgignorelist.xml"},
		{kind: dzce.KindTerritories, rel: filepath.Join("env", "hare_territories.xml")},
		{kind: dzce.KindUndergroundTriggers, rel: "cfgundergroundtriggers.json"},
		{kind: dzce.KindEffectArea, rel: "cfgeffectarea.json"},
		{kind: dzce.KindGameplay, rel: "cfggameplay.json"},
		{kind: dzce.KindMapGroupProto, rel: "mapgroupproto.xml"},
		{kind: dzce.KindMapClusterProto, rel: "mapclusterproto.xml"},
		{kind: dzce.KindMapGroupPos, rel: "mapgrouppos.xml"},
		{kind: dzce.KindMapGroupDirt, rel: "mapgroupdirt.xml"},
		{kind: dzce.KindMapGroupCluster, rel: "mapgroupcluster.xml"},
	}

	for _, root := range roots {
		for _, target := range kinds {
			path := missionFile(root, target.rel)
			if !fileExists(path) {
				continue
			}

			t.Run(path, func(t *testing.T) {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("ReadFile(%s) error: %v", path, err)
				}

				value, err := target.kind.Decode(data)
				if negativeMissionFixture(t, path, target.kind, data, err) {
					return
				}

				if err != nil {
					t.Fatalf("Decode(%s) error: %v", path, err)
				}

				if _, err = target.kind.Encode(value); err != nil {
					t.Fatalf("Encode(%s) error: %v", path, err)
				}
			})
		}
	}
}

// TestRealMissionJSONModelCoverage detects unmodeled JSON files and fields.
func TestRealMissionJSONModelCoverage(t *testing.T) {
	checkMissionFiles(t, ".json")
}

// TestRealMissionXMLModelCoverage detects unmodeled XML elements and attributes.
func TestRealMissionXMLModelCoverage(t *testing.T) {
	checkMissionFiles(t, ".xml")
}

// TestRealMissionAreaFlagsModelCoverage validates areaflags.map in each mission.
func TestRealMissionAreaFlagsModelCoverage(t *testing.T) {
	roots := missionRoots(t)

	for _, root := range roots {
		t.Run(filepath.Base(root), func(t *testing.T) {
			path := filepath.Join(root, "areaflags.map")
			if !fileExists(path) {
				t.Skip("mission has no area flags")
			}

			if kind := dzce.DetectKind(path); kind != dzce.KindAreaFlagsMap {
				t.Fatalf("DetectKind(%s) = %s, want %s", path, kind, dzce.KindAreaFlagsMap)
			}

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}

			decoded, err := dzce.KindAreaFlagsMap.Decode(data)
			if err != nil {
				t.Fatalf("decode %s: %v", path, err)
			}

			encoded, err := dzce.KindAreaFlagsMap.Encode(decoded)
			if err != nil {
				t.Fatalf("encode %s: %v", path, err)
			}

			roundTripped, err := dzce.KindAreaFlagsMap.Decode(encoded)
			if err != nil {
				t.Fatalf("decode encoded %s: %v", path, err)
			}

			if !reflect.DeepEqual(decoded, roundTripped) {
				t.Fatalf("round-trip changed decoded data in %s", path)
			}
		})
	}
}

// TestRealMissionProject replays a sparse override against every available types catalog.
// The stock core need not register the base catalog.
func TestRealMissionProject(t *testing.T) {
	for _, root := range missionRoots(t) {
		t.Run(filepath.Base(root), func(t *testing.T) {
			name := missionFile(root, filepath.Join("db", "types.xml"))
			if !fileExists(name) {
				t.Skip("no types catalog")
			}

			rel, err := filepath.Rel(root, name)
			if err != nil {
				t.Fatal(err)
			}

			opts := project.Options{Root: root, Baseline: []project.MergeSource{{Kind: dzce.KindTypes, Path: rel}}}

			p, err := project.Open(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}

			doc, ok := p.Document(rel)
			if !ok {
				t.Fatal(p.Validate(validate.Default))
			}

			file, err := dzce.Decode[model.TypesFile](doc.Bytes())
			if err != nil {
				t.Fatal(err)
			}

			for i := range file.Types {
				row := &file.Types[i]
				if row.Nominal == nil {
					continue
				}

				row.Nominal = new(*row.Nominal + 1)

				desired, err := json.Marshal(file)
				if err != nil {
					t.Fatal(err)
				}

				delta, err := p.BuildOverride(dzce.KindTypes, desired)
				if err != nil {
					t.Fatal(err)
				}

				override, err := dzce.Decode[model.TypesFile](delta)
				if err != nil || len(override.Types) != 1 || override.Types[0].Name != row.Name {
					t.Fatalf("unexpected override for %q: %v", row.Name, err)
				}

				opts.Core = "preview.xml"
				opts.Drafts = map[string][]byte{
					"preview.xml": []byte(`<economycore>
  <ce folder=""><file name="delta.xml" type="types"/></ce>
</economycore>`),
					"delta.xml": delta,
				}

				preview, err := project.Open(t.Context(), opts)
				if err != nil {
					t.Fatal(err)
				}

				view, err := preview.Merged(dzce.KindTypes)
				if err != nil {
					t.Fatal(err)
				}

				got, err := view.JSON()
				if err != nil || !bytes.Equal(got, desired) {
					t.Fatalf("merged catalog differs: %v", err)
				}

				source, ok := preview.Origin(dzce.KindTypes, fmt.Sprintf("/type/%d/nominal", i))
				if !ok || source.Path != "delta.xml" {
					t.Fatal(source)
				}

				return
			}

			t.Skip("no nominal value")
		})
	}
}

// patchTypes applies a batch against a complete catalog revision.
func patchTypes(data []byte, edits ...editor.Edit) ([]byte, error) {
	doc, err := editor.Parse(dzce.KindTypes, "types.xml", data)
	if err != nil {
		return nil, err
	}

	return doc.Patch(edits...)
}

// checkCatalogEdits requires byte-identical restoration after adding and removing records.
func checkCatalogEdits(t *testing.T, data []byte, catalog *model.TypesFile) {
	t.Helper()

	for i := range catalog.Types {
		if len(catalog.Types[i].Usages) == 0 {
			continue
		}

		prefix := fmt.Sprintf("/type/%d/usage/", i)
		add := editor.Edit{
			Op:    editor.Add,
			Path:  prefix + "-",
			Value: json.RawMessage(`{"name":"TestUsage"}`),
		}
		remove := editor.Edit{
			Op:   editor.Remove,
			Path: prefix + strconv.Itoa(len(catalog.Types[i].Usages)),
		}
		checkRecordRoundTrip(t, data, add, remove)

		break
	}

	add := editor.Edit{
		Op:    editor.Add,
		Path:  "/type/-",
		Value: json.RawMessage(`{"name":"TestType","nominal":1}`),
	}
	remove := editor.Edit{
		Op:   editor.Remove,
		Path: "/type/" + strconv.Itoa(len(catalog.Types)),
	}

	// The Halloween Enoch catalog contains a stray character between records.
	if bytes.Contains(data, []byte("</type>¨")) {
		if got, err := patchTypes(data, add); got != nil || !errors.Is(err, editor.ErrPatchConflict) {
			t.Fatalf("expected mixed content conflict, got %v", err)
		}

		return
	}

	checkRecordRoundTrip(t, data, add, remove)
}

// checkRecordRoundTrip resolves the removal against the newly patched document.
func checkRecordRoundTrip(t *testing.T, data []byte, add, remove editor.Edit) {
	t.Helper()

	patched, err := patchTypes(data, add)
	if err != nil {
		t.Fatal(err)
	}

	got, err := patchTypes(patched, remove)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("round trip at %s changed the catalog: %v", add.Path, err)
	}
}

// checkMissionFiles checks all documents, including nonstandard names and seasonal overlays.
func checkMissionFiles(t *testing.T, ext string) {
	t.Helper()

	for _, root := range missionRoots(t) {
		t.Run(filepath.Base(root), func(t *testing.T) {
			var references map[string]dzce.Kind

			inspect := unknownXMLFields

			if ext == ".json" {
				references = missionJSONReferences(t, root)
				inspect = unknownJSONFields
			}

			dir, err := os.OpenRoot(root)
			if err != nil {
				t.Fatal(err)
			}

			defer func() {
				if err := dir.Close(); err != nil {
					t.Error(err)
				}
			}()

			err = fs.WalkDir(dir.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}

				if entry.IsDir() || !strings.EqualFold(filepath.Ext(name), ext) ||
					strings.EqualFold(entry.Name(), "build.xml") {
					return nil
				}

				data, readErr := dir.ReadFile(filepath.FromSlash(name))
				if readErr != nil {
					return readErr
				}

				path := filepath.Join(root, name)
				kind := dzce.DetectKind(path)

				if kind == dzce.KindUnknown {
					if ext == ".json" {
						kind = references[missionPathKey(root, path)]
					} else {
						kind = dzce.DetectContent(path, data)
					}
				}

				if kind == dzce.KindUnknown {
					t.Errorf("unmodeled file: %s", path)

					return nil
				}

				value, decodeErr := kind.Decode(data)
				if negativeMissionFixture(t, path, kind, data, decodeErr) {
					return nil
				}

				if decodeErr != nil {
					t.Errorf("decode %s as %s: %v", path, kind, decodeErr)

					return nil
				}

				if _, encodeErr := kind.Encode(value); encodeErr != nil {
					t.Errorf("encode %s as %s: %v", path, kind, encodeErr)
				}

				testutil.CheckDocumentRoundTrip(t, validate.Generate, kind, path, data)

				unknown, inspectErr := inspect(data, reflect.TypeOf(value))
				if inspectErr != nil {
					t.Errorf("inspect %s: %v", path, inspectErr)

					return nil
				}

				for _, field := range unknown {
					t.Errorf("unmodeled field in %s: %s", path, field)
				}

				return nil
			})
			if err != nil {
				t.Fatalf("walk mission %s: %v", root, err)
			}
		})
	}
}

// negativeMissionFixture checks specific invalid upstream inputs from 7d5a029.
// Normalize Git line endings for identification only.
// Changed files undergo the usual checks.
func negativeMissionFixture(t *testing.T, path string, kind dzce.Kind, data []byte, err error) bool {
	t.Helper()

	if kind != dzce.KindSpawnableTypes && kind != dzce.KindEffectArea {
		return false
	}

	sum := sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	switch hex.EncodeToString(sum[:]) {
	case "331cbc77ca6cdb0ae5e5379392c6363abb2e29ae1fa9d7d0c1f01c820c126df6",
		"fe02b07ce5c7945e71dce0175cc932ed16955ec486c12ec38c7931c6eba8f388":
		// Walpurgis Night and Halloween on Enoch contain "--" inside XML comments.
		syntax, ok := errors.AsType[*xml.SyntaxError](err)
		if !ok || !strings.Contains(syntax.Msg, "--") {
			t.Errorf("%s: expected an invalid XML comment, got %v", path, err)
		}

	case "168870c061eca19760cb70783c23990c37116f0db3f0e960c6e3ce7da22edf92",
		"0e2708616792f2769ec2303cc3038aceeb9be28157319d0c4c99d4c1ca3fac4a",
		"5758276e20bc4b1c8faf756f103c31b475d7fd07870a16ca7bc2faf3e1b66e4f":
		// Three Halloween variants supply a number for a boolean field.
		mismatch, ok := errors.AsType[*json.UnmarshalTypeError](err)
		if !ok || mismatch.Value != "number" || !strings.HasSuffix(mismatch.Field, ".OuterRingToggle") {
			t.Errorf("%s: expected numeric OuterRingToggle, got %v", path, err)
		}

	default:
		return false
	}

	t.Logf("negative fixture %s: %v", path, err)

	return true
}

// missionDirFromDotEnv reads the mission root only when the environment omits it.
func missionDirFromDotEnv() (string, error) {
	data, err := os.ReadFile(filepath.Join(moduleRoot, ".env"))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}

		return "", err
	}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != missionDirEnv {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 &&
			(value[0] == '\'' && value[len(value)-1] == '\'' ||
				value[0] == '"' && value[len(value)-1] == '"') {
			value = value[1 : len(value)-1]
		}

		return strings.TrimSpace(value), nil
	}

	return "", nil
}

// fileExists reports whether path names an existing regular file.
func fileExists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}

// missionJSONReferences maps gameplay-listed JSON files to their model kinds.
func missionJSONReferences(t *testing.T, root string) map[string]dzce.Kind {
	t.Helper()

	path := missionFile(root, "cfggameplay.json")
	if !fileExists(path) {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read gameplay config %s: %v", path, err)
	}

	gameplay, err := dzce.Decode[model.GameplayFile](data)
	if err != nil {
		t.Fatalf("decode gameplay config %s: %v", path, err)
	}

	references := make(map[string]dzce.Kind)

	if gameplay.PlayerData != nil {
		for _, name := range gameplay.PlayerData.SpawnGearPresetFiles {
			addMissionJSONReference(t, root, references, name, dzce.KindGameplayGearPresets)
		}
	}

	if gameplay.WorldsData != nil {
		for _, name := range gameplay.WorldsData.ObjectSpawnersArr {
			addMissionJSONReference(t, root, references, name, dzce.KindObjectSpawner)
		}

		for _, name := range gameplay.WorldsData.PlayerRestrictedAreaFiles {
			addMissionJSONReference(t, root, references, name, dzce.KindPlayerRestrictedArea)
		}
	}

	return references
}

// addMissionJSONReference adds one safe path referenced by cfggameplay.json.
func addMissionJSONReference(
	t *testing.T,
	root string,
	references map[string]dzce.Kind,
	name string,
	kind dzce.Kind,
) {
	t.Helper()

	if !filepath.IsLocal(name) {
		t.Errorf("mission JSON reference escapes mission root: %q", name)

		return
	}

	path := filepath.Join(root, name)
	references[missionPathKey(root, path)] = kind
}

// missionPathKey returns a case-insensitive normalized relative path key.
func missionPathKey(root string, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return strings.ToLower(filepath.Clean(path))
	}

	return strings.ToLower(filepath.Clean(rel))
}

// unknownJSONFields reports object keys absent from the decoded Go model type.
func unknownJSONFields(data []byte, shape reflect.Type) ([]string, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var value any

	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode JSON for model inspection: %w", err)
	}

	unknown := make([]string, 0)
	collectUnknownJSONFields(value, shape, "$", &unknown)

	unknown = uniqueSorted(unknown)

	return unknown, nil
}

// unknownXMLFields reports XML elements and attributes absent from a model.
func unknownXMLFields(data []byte, shape reflect.Type) ([]string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))

	var root *missionXMLNode

	stack := make([]*missionXMLNode, 0)

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("parse XML for model inspection: %w", err)
		}

		switch element := token.(type) {
		case xml.StartElement:
			node := &missionXMLNode{name: element.Name.Local, attrs: element.Attr}
			if len(stack) == 0 {
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}

			stack = append(stack, node)

		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}

	if root == nil {
		return nil, errors.New("XML document has no root element")
	}

	unknown := make([]string, 0)
	collectUnknownXMLFields(root, shape, "$", &unknown)

	unknown = uniqueSorted(unknown)

	return unknown, nil
}

// uniqueSorted returns stable unique strings for readable schema failures.
func uniqueSorted(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))

	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}

		seen[value] = struct{}{}
		unique = append(unique, value)
	}

	sort.Strings(unique)

	return unique
}

// collectUnknownXMLFields walks XML nodes using model XML tags.
func collectUnknownXMLFields(node *missionXMLNode, shape reflect.Type, path string, unknown *[]string) {
	for shape.Kind() == reflect.Pointer {
		shape = shape.Elem()
	}

	if shape.Kind() == reflect.Slice || shape.Kind() == reflect.Array {
		shape = shape.Elem()
	}

	if shape.Kind() != reflect.Struct {
		return
	}

	elements := make(map[string]reflect.Type)
	attributes := make(map[string]struct{})
	allowAnyElement := false
	allowAnyAttribute := false

	for field := range shape.Fields() {
		if !field.IsExported() || field.Name == "XMLName" {
			continue
		}

		parts := strings.Split(field.Tag.Get("xml"), ",")
		name := parts[0]

		if name == "-" {
			continue
		}

		isAttribute := false
		isAny := false
		isText := false

		for _, option := range parts[1:] {
			switch option {
			case "attr":
				isAttribute = true

			case "any":
				isAny = true

			case "chardata", "innerxml", "comment":
				isText = true
			}
		}

		if isAny {
			if isAttribute {
				allowAnyAttribute = true
			} else {
				allowAnyElement = true
			}

			continue
		}

		if isText {
			continue
		}

		if name == "" {
			name = field.Name
		}

		if isAttribute {
			attributes[name] = struct{}{}

			continue
		}

		elements[name] = field.Type
	}

	for _, attribute := range node.attrs {
		if attribute.Name.Space == "xmlns" || attribute.Name.Local == "xmlns" {
			continue
		}

		if _, ok := attributes[attribute.Name.Local]; !ok && !allowAnyAttribute {
			*unknown = append(*unknown, path+".@"+attribute.Name.Local)
		}
	}

	for _, child := range node.children {
		fieldType, ok := elements[child.name]
		childPath := path + "." + child.name

		if !ok {
			if !allowAnyElement {
				*unknown = append(*unknown, childPath)
			}

			continue
		}

		collectUnknownXMLFields(child, fieldType, childPath, unknown)
	}
}

// collectUnknownJSONFields walks JSON objects using model JSON tags.
func collectUnknownJSONFields(value any, shape reflect.Type, path string, unknown *[]string) {
	for shape.Kind() == reflect.Pointer {
		shape = shape.Elem()
	}

	switch typed := value.(type) {
	case map[string]any:
		if shape.Kind() != reflect.Struct {
			return
		}

		fields := jsonFields(shape)
		for name, child := range typed {
			fieldType, ok := fields[name]
			childPath := path + "." + name

			if !ok {
				*unknown = append(*unknown, childPath)

				continue
			}

			collectUnknownJSONFields(child, fieldType, childPath, unknown)
		}

	case []any:
		if shape.Kind() != reflect.Slice && shape.Kind() != reflect.Array {
			return
		}

		shape = shape.Elem()
		for index, child := range typed {
			collectUnknownJSONFields(child, shape, fmt.Sprintf("%s[%d]", path, index), unknown)
		}
	}
}

// jsonFields indexes exported struct fields by their JSON property names.
func jsonFields(shape reflect.Type) map[string]reflect.Type {
	fields := make(map[string]reflect.Type, shape.NumField())
	for field := range shape.Fields() {
		if !field.IsExported() {
			continue
		}

		tag, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if tag == "-" {
			continue
		}

		if tag == "" {
			tag = field.Name
		}

		fields[tag] = field.Type
	}

	return fields
}
