// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/internal/testutil"
)

// TestValidateContentReportsDecodeFailures checks format-specific diagnostics for malformed data.
func TestValidateContentReportsDecodeFailures(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		data         []byte
		wantDiagCode diagnostic.Code
	}{
		{
			name:         "json",
			path:         "cfggameplay.json",
			data:         []byte(`{"version":`),
			wantDiagCode: diagnostic.ParseInvalidJSON,
		},
		{
			name:         "json null root",
			path:         "cfggameplay.json",
			data:         []byte(`null`),
			wantDiagCode: diagnostic.ParseInvalidJSON,
		},
		{
			name:         "xml",
			path:         "db/types.xml",
			data:         []byte(`<types>`),
			wantDiagCode: diagnostic.ParseInvalidXML,
		},
		{
			name:         "xml multiple roots",
			path:         "db/types.xml",
			data:         []byte(`<types/><types/>`),
			wantDiagCode: diagnostic.ParseInvalidXML,
		},
		{
			name:         "binary",
			path:         "areaflags.map",
			data:         []byte("invalid"),
			wantDiagCode: diagnostic.ParseInvalidContent,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Default.Bytes(dzce.KindUnknown, test.path, test.data)
			if result.Status != Invalid {
				t.Fatalf("Default.Bytes() status = %q, want %q", result.Status, Invalid)
			}

			if result.ErrorCount == 0 {
				t.Fatal("Default.Bytes() ErrorCount = 0, want at least one error")
			}

			if !testutil.HasCode(result.Diagnostics, test.wantDiagCode) {
				t.Fatalf("diagnostics do not contain code %s", diagnostic.Token(test.wantDiagCode))
			}
		})
	}
}

// TestValidateContentAs checks that the supplied kind controls decoding and validation.
func TestValidateContentAs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind dzce.Kind
		path string
		data string
		code diagnostic.Code
	}{
		{
			kind: dzce.KindGameplay,
			path: "types.xml",
			data: `{`,
			code: diagnostic.ParseInvalidJSON,
		},
		{
			kind: dzce.KindTypes,
			path: "cfggameplay.json",
			data: `<types><type/></types>`,
			code: diagnostic.ValidateMissingRequiredAttr,
		},
		{
			kind: dzce.KindAreaFlagsMap,
			path: "custom.xml",
			data: "invalid",
			code: diagnostic.ParseInvalidContent,
		},
	}

	for _, test := range tests {
		result := Default.Bytes(test.kind, " "+test.path+" ", []byte(test.data))
		if result.Status != Invalid ||
			result.ErrorCount == 0 ||
			!testutil.HasCode(result.Diagnostics, test.code) {
			t.Fatalf(
				"Default.Bytes(%q) = %+v, want invalid with %s",
				test.kind, result, diagnostic.Token(test.code),
			)
		}

		for _, diagnostic := range result.Diagnostics {
			if diagnostic.Path != test.path {
				t.Fatalf("diagnostic path = %q, want %q", diagnostic.Path, test.path)
			}
		}
	}
}

// TestValidateContentAsCustomJSON checks semantic warnings for arbitrary filenames.
func TestValidateContentAsCustomJSON(t *testing.T) {
	t.Parallel()

	data := []byte(`{"Objects":[{"pos":[1,2]}]}`)
	result := Default.Bytes(dzce.KindObjectSpawner, "village.json", data)

	if result.Status != OK || result.ErrorCount != 0 {
		t.Fatalf("Default.Bytes() = %+v, want ok with no errors", result)
	}

	if len(result.Diagnostics) != 1 ||
		!testutil.HasCode(result.Diagnostics, diagnostic.ValidateInvalidLength) ||
		result.Diagnostics[0].Path != "village.json" ||
		result.Diagnostics[0].Severity != diagnostic.Warning {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
}

// TestValidateKindDetection reserves automatic detection for KindUnknown.
func TestValidateKindDetection(t *testing.T) {
	t.Parallel()

	if got := Default.Bytes(
		dzce.KindUnknown, "types.xml", []byte("<types/>"),
	); got.Status != OK {
		t.Fatal(got)
	}

	result := Default.Bytes("unregistered", "types.xml", []byte(`<types/>`))
	if result.Status != Unsupported ||
		result.ErrorCount != 0 ||
		len(result.Diagnostics) != 0 {
		t.Fatalf("unregistered kind: %+v, want unsupported without findings", result)
	}
}

// TestValidateXMLStructure checks the full document even when the root is unsupported.
func TestValidateXMLStructure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path    string
		content string
		code    diagnostic.Code
	}{
		{
			path:    "types.xml",
			content: `<types><type Name="A"/></types>`,
			code:    diagnostic.ValidateMissingRequiredAttr,
		},
		{
			path:    "types.xml",
			content: `<types><type name="A" Name="B"/></types>`,
			code:    diagnostic.ValidateXMLNameCase,
		},
		{
			path:    "types.xml",
			content: `<types><Type name="A"/></types>`,
			code:    diagnostic.ValidateXMLNameCase,
		},
		{
			path:    "types.xml",
			content: `<types><type name="A"><Nominal>1</Nominal></type></types>`,
			code:    diagnostic.ValidateXMLNameCase,
		},
		{
			path:    "cfgweather.xml",
			content: `<weather Enable="1"/>`,
			code:    diagnostic.ValidateXMLNameCase,
		},
		{
			path:    "cfgeconomycore.xml",
			content: `<economycore><CE><file/></CE></economycore>`,
			code:    diagnostic.ValidateXMLNameCase,
		},
		{
			path:    "types.xml",
			content: `<types><type name="A" name="B"/></types>`,
			code:    diagnostic.ParseInvalidXML,
		},
		{
			path:    "types.xml",
			content: `<types><other x="1" x="2"/></types>`,
			code:    diagnostic.ParseInvalidXML,
		},
		{
			path:    "custom.xml",
			content: `<custom/><other/>`,
			code:    diagnostic.ParseInvalidXML,
		},
		{
			path:    "custom.xml",
			content: `<custom/>text`,
			code:    diagnostic.ParseInvalidXML,
		},
		{
			path:    "custom.xml",
			content: `<!-- empty -->`,
			code:    diagnostic.ParseInvalidXML,
		},
		{
			path:    "custom.xml",
			content: `<custom xmlns:a="urn:x" xmlns:b="urn:x" a:id="1" b:id="2"/>`,
			code:    diagnostic.ParseInvalidXML,
		},
	}

	for _, test := range tests {
		result := Default.Bytes(dzce.KindUnknown, test.path, []byte(test.content))
		if result.Status != Invalid ||
			result.ErrorCount != 1 ||
			len(result.Diagnostics) != 1 ||
			!testutil.HasCode(result.Diagnostics, test.code) {
			t.Errorf(
				"%s: want one %s error, got %+v",
				test.content, diagnostic.Token(test.code), result,
			)
		}
	}
}

// TestXMLReferenceAttributes checks identifiers in their actual parent models.
func TestXMLReferenceAttributes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind     dzce.Kind
		attr     string
		document string
	}{
		{
			kind:     dzce.KindEconomyCore,
			attr:     "name",
			document: `<economycore><classes><rootclass%s/></classes></economycore>`,
		},
		{
			kind:     dzce.KindEventSpawns,
			attr:     "name",
			document: `<eventposdef><event%s/></eventposdef>`,
		},
		{
			kind:     dzce.KindEventGroups,
			attr:     "name",
			document: `<eventgroupdef><group%s/></eventgroupdef>`,
		},
		{
			kind:     dzce.KindEventGroups,
			attr:     "type",
			document: `<eventgroupdef><group name="G"><child%s/></group></eventgroupdef>`,
		},
		{
			kind:     dzce.KindEvents,
			attr:     "type",
			document: `<events><event name="E"><children><child%s/></children></event></events>`,
		},
		{
			kind: dzce.KindPlayerSpawnPoints,
			attr: "name",
			document: `<playerspawnpoints><fresh>
				<generator_posbubbles><group%s/></generator_posbubbles>
			</fresh></playerspawnpoints>`,
		},
		{
			kind:     dzce.KindMapGroupCluster,
			attr:     "file",
			document: `<map><include%s/></map>`,
		},
		{
			kind:     dzce.KindIgnoreList,
			attr:     "name",
			document: `<ignore><type%s/></ignore>`,
		},
		{
			kind:     dzce.KindTypes,
			attr:     "name",
			document: `<types><type name="A"><category%s/></type></types>`,
		},
		{
			kind:     dzce.KindLimitsDefinition,
			attr:     "name",
			document: `<lists><usageflags><usage%s/></usageflags></lists>`,
		},
		{
			kind:     dzce.KindLimitsDefinitionUser,
			attr:     "name",
			document: `<user_lists><valueflags><user%s/></valueflags></user_lists>`,
		},
		{
			kind:     dzce.KindCEProjectConfig,
			attr:     "name",
			document: `<zg-config><areas><values><value%s/></values></areas></zg-config>`,
		},
	}

	for _, test := range tests {
		for _, variant := range []struct {
			attribute string
			code      diagnostic.Code
		}{
			{attribute: "", code: diagnostic.ValidateMissingRequiredAttr},
			{attribute: " " + test.attr + `="  "`, code: diagnostic.ValidateEmptyRequiredAttr},
			{attribute: " " + strings.ToUpper(test.attr) + `="X"`, code: diagnostic.ValidateMissingRequiredAttr},
			{attribute: " " + test.attr + `="X"`},
		} {
			content := fmt.Sprintf(test.document, variant.attribute)
			result := Default.Bytes(test.kind, "custom.xml", []byte(content))

			if variant.code == 0 {
				if result.Status != OK || len(result.Diagnostics) != 0 {
					t.Errorf("%s: unexpected result %+v", content, result)
				}

				continue
			}

			if result.Status != Invalid || result.ErrorCount != 1 ||
				len(result.Diagnostics) != 1 ||
				!testutil.HasCode(result.Diagnostics, variant.code) ||
				!strings.Contains(result.Diagnostics[0].Message, "@"+test.attr) {
				t.Errorf(
					"%s: want one %s for @%s, got %+v",
					content, diagnostic.Token(variant.code), test.attr, result,
				)
			}
		}
	}
}

// TestValidateXMLContext checks that only fields of the current model get CE checks.
func TestValidateXMLContext(t *testing.T) {
	t.Parallel()

	for path, content := range map[string]string{
		"types.xml":           `<types><extension><type/></extension><type name="A" extra="1" Extra="2"/></types>`,
		"cfgweather.xml":      `<weather><windMagnitude/></weather>`,
		"cfgeconomycore.xml":  `<economycore><ce><file name="extra.xml" type="types"/></ce></economycore>`,
		"cfgenvironment.xml":  `<env><territories><file path="env/a.xml"/></territories></env>`,
		"mapgroupcluster.xml": `<map><extension><include/></extension></map>`,
		"cfgrandompresets.xml": `<randompresets><cargo name="p"><item name="A">
			<cargo chance="1"><item name="B"/></cargo>
		</item></cargo></randompresets>`,
	} {
		result := Default.Bytes(dzce.KindUnknown, path, []byte(content))
		if result.Status != OK || len(result.Diagnostics) != 0 {
			t.Errorf("%s: unexpected result %+v", path, result)
		}
	}

	content := `<custom xmlns:a="urn:a" xmlns:b="urn:b" a:id="1" b:id="2"/><!-- end -->`

	result := Default.Bytes(dzce.KindUnknown, "custom.xml", []byte(content))
	if result.Status != Unsupported ||
		!testutil.HasCode(result.Diagnostics, diagnostic.ParseUnknownRoot) {
		t.Fatalf("unexpected result for distinct namespaces: %+v", result)
	}
}

// TestValidateContentInvalidGlobalsType checks semantic diagnostics after successful XML decoding.
func TestValidateContentInvalidGlobalsType(t *testing.T) {
	content := []byte(
		`<?xml version="1.0"?><variables>` +
			`<var name="RespawnLimit" type="8" value="10"/>` +
			`</variables>`,
	)

	result := Default.Bytes(dzce.KindUnknown, "db/globals.xml", content)
	if result.Status != Invalid {
		t.Fatalf(
			"Default.Bytes() status = %q, want %q",
			result.Status, Invalid,
		)
	}

	if !testutil.HasCode(result.Diagnostics, diagnostic.GlobalsInvalidTypeTag) {
		t.Fatalf(
			"diagnostics do not contain %s",
			diagnostic.Token(diagnostic.GlobalsInvalidTypeTag),
		)
	}
}

// TestValidateContentUnknownKind checks that an unidentified format is reported as unsupported.
func TestValidateContentUnknownKind(t *testing.T) {
	result := Default.Bytes(dzce.KindUnknown, "unknown.bin", []byte{0, 1, 2})
	if result.Status != Unsupported {
		t.Fatalf(
			"Default.Bytes() status = %q, want %q",
			result.Status, Unsupported,
		)
	}

	if result.ErrorCount != 0 || len(result.Diagnostics) != 0 {
		t.Fatalf(
			"Default.Bytes() result = %+v, want unsupported without findings", result,
		)
	}
}

// TestValidateContentUnknownXMLRootIsUnsupported checks that the root diagnostic is retained.
func TestValidateContentUnknownXMLRootIsUnsupported(t *testing.T) {
	result := Default.Bytes(dzce.KindUnknown, "unknown.xml", []byte(`<unsupported/>`))
	if result.Status != Unsupported {
		t.Fatalf(
			"Default.Bytes() status = %q, want %q",
			result.Status, Unsupported,
		)
	}

	if !testutil.HasCode(result.Diagnostics, diagnostic.ParseUnknownRoot) {
		t.Fatalf(
			"diagnostics do not contain %s",
			diagnostic.Token(diagnostic.ParseUnknownRoot),
		)
	}
}

// TestAnalyzeLintContentReturnsAnalysisResult checks status and diagnostics for invalid JSON.
func TestAnalyzeLintContentReturnsAnalysisResult(t *testing.T) {
	result := Default.Bytes(dzce.KindUnknown, "cfggameplay.json", []byte(`{"version":`))
	if result.Status != Invalid || result.ErrorCount != 1 {
		t.Fatalf(
			"Default.Bytes() = %+v, want invalid with one error", result,
		)
	}

	if !testutil.HasCode(result.Diagnostics, diagnostic.ParseInvalidJSON) {
		t.Fatalf(
			"diagnostics do not contain %s",
			diagnostic.Token(diagnostic.ParseInvalidJSON),
		)
	}
}

// TestValidateContentCountsErrorSeverity checks that warnings alone do not invalidate a result.
func TestValidateContentCountsErrorSeverity(t *testing.T) {
	result := makeAnalysisResult([]diagnostic.Finding{
		{Severity: diagnostic.Warning},
		{Severity: diagnostic.Info},
		{Severity: diagnostic.Notice},
		{Severity: diagnostic.Error},
	})
	if result.Status != Invalid || result.ErrorCount != 1 {
		t.Fatalf("makeAnalysisResult() = %+v, want invalid with one error", result)
	}

	result = makeAnalysisResult([]diagnostic.Finding{
		{Severity: diagnostic.Warning},
		{Severity: diagnostic.Info},
		{Severity: diagnostic.Notice},
	})
	if result.Status != OK || result.ErrorCount != 0 {
		t.Fatalf("makeAnalysisResult() = %+v, want ok with no errors", result)
	}
}

// TestValidateFileAs distinguishes read errors from content diagnostics.
func TestValidateFileAs(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "custom.dat")
	if _, err := Default.File(
		dzce.KindTypes, path,
	); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Default.File() error = %v, want os.ErrNotExist", err)
	}

	if err := os.WriteFile(path, []byte(`<types>`), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Default.File(dzce.KindTypes, path)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != Invalid ||
		!testutil.HasCode(result.Diagnostics, diagnostic.ParseInvalidXML) {
		t.Fatalf("Default.File() = %+v, want invalid XML", result)
	}
}

// TestValidateFile checks a valid catalog and propagation of a missing file error.
func TestValidateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "types.xml")
	if err := os.WriteFile(path, []byte(`<types/>`), 0o600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	result, err := Default.File(dzce.KindUnknown, path)
	if err != nil {
		t.Fatalf("Default.File() error: %v", err)
	}

	if result.Status != OK || result.ErrorCount != 0 {
		t.Fatalf("Default.File() result = %+v, want ok", result)
	}

	if _, err = Default.File(
		dzce.KindUnknown,
		filepath.Join(t.TempDir(), "missing.xml"),
	); !errors.Is(
		err,
		os.ErrNotExist,
	) {
		t.Fatalf("Default.File() missing file error = %v, want os.ErrNotExist", err)
	}
}
