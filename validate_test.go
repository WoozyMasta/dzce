// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package dzce

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestValidateContentReportsDecodeFailures checks format-specific diagnostics for malformed data.
func TestValidateContentReportsDecodeFailures(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		data         []byte
		wantDiagCode lint.Code
	}{
		{
			name:         "json",
			path:         "cfggameplay.json",
			data:         []byte(`{"version":`),
			wantDiagCode: CodeParseInvalidJSON,
		},
		{
			name:         "json null root",
			path:         "cfggameplay.json",
			data:         []byte(`null`),
			wantDiagCode: CodeParseInvalidJSON,
		},
		{
			name:         "xml",
			path:         "db/types.xml",
			data:         []byte(`<types>`),
			wantDiagCode: CodeParseInvalidXML,
		},
		{
			name:         "xml multiple roots",
			path:         "db/types.xml",
			data:         []byte(`<types/><types/>`),
			wantDiagCode: CodeParseInvalidXML,
		},
		{
			name:         "binary",
			path:         "areaflags.map",
			data:         []byte("invalid"),
			wantDiagCode: CodeParseInvalidContent,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := Default.Validate(KindUnknown, test.path, test.data)
			if result.Status != AnalysisStatusInvalid {
				t.Fatalf("Default.Validate() status = %q, want %q", result.Status, AnalysisStatusInvalid)
			}

			if result.ErrorCount == 0 {
				t.Fatal("Default.Validate() ErrorCount = 0, want at least one error")
			}

			if !hasCode(result.Diagnostics, test.wantDiagCode) {
				t.Fatalf("diagnostics do not contain code %s", codeToken(test.wantDiagCode))
			}
		})
	}
}

// TestValidateContentAs checks that the supplied kind controls decoding and validation.
func TestValidateContentAs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind Kind
		path string
		data string
		code lint.Code
	}{
		{
			kind: KindGameplay,
			path: "types.xml",
			data: `{`,
			code: CodeParseInvalidJSON,
		},
		{
			kind: KindTypes,
			path: "cfggameplay.json",
			data: `<types><type/></types>`,
			code: CodeValidateMissingRequiredAttr,
		},
		{
			kind: KindAreaFlagsMap,
			path: "custom.xml",
			data: "invalid",
			code: CodeParseInvalidContent,
		},
	}

	for _, test := range tests {
		result := Default.Validate(test.kind, " "+test.path+" ", []byte(test.data))
		if result.Status != AnalysisStatusInvalid ||
			result.ErrorCount == 0 ||
			!hasCode(result.Diagnostics, test.code) {
			t.Fatalf("Default.Validate(%q) = %+v, want invalid with %s", test.kind, result, codeToken(test.code))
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
	result := Default.Validate(KindObjectSpawner, "village.json", data)

	if result.Status != AnalysisStatusOK || result.ErrorCount != 0 {
		t.Fatalf("Default.Validate() = %+v, want ok with no errors", result)
	}

	if len(result.Diagnostics) != 1 ||
		!hasCode(result.Diagnostics, CodeValidateInvalidLength) ||
		result.Diagnostics[0].Path != "village.json" ||
		result.Diagnostics[0].Severity != lint.SeverityWarning {
		t.Fatalf("unexpected diagnostics: %+v", result.Diagnostics)
	}
}

// TestValidateKindDetection reserves automatic detection for KindUnknown.
func TestValidateKindDetection(t *testing.T) {
	t.Parallel()

	if got := Default.Validate(
		KindUnknown, "types.xml", []byte("<types/>"),
	); got.Status != AnalysisStatusOK {
		t.Fatal(got)
	}

	result := Default.Validate("unregistered", "types.xml", []byte(`<types/>`))
	if result.Status != AnalysisStatusUnsupported ||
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
		code    lint.Code
	}{
		{"types.xml", `<types><type Name="A"/></types>`, CodeValidateMissingRequiredAttr},
		{"types.xml", `<types><type name="A" Name="B"/></types>`, CodeValidateXMLNameCase},
		{"types.xml", `<types><Type name="A"/></types>`, CodeValidateXMLNameCase},
		{"types.xml", `<types><type name="A"><Nominal>1</Nominal></type></types>`, CodeValidateXMLNameCase},
		{"cfgweather.xml", `<weather Enable="1"/>`, CodeValidateXMLNameCase},
		{"cfgeconomycore.xml", `<economycore><CE><file/></CE></economycore>`, CodeValidateXMLNameCase},
		{"types.xml", `<types><type name="A" name="B"/></types>`, CodeParseInvalidXML},
		{"types.xml", `<types><other x="1" x="2"/></types>`, CodeParseInvalidXML},
		{"custom.xml", `<custom/><other/>`, CodeParseInvalidXML},
		{"custom.xml", `<custom/>text`, CodeParseInvalidXML},
		{"custom.xml", `<!-- empty -->`, CodeParseInvalidXML},
		{"custom.xml", `<custom xmlns:a="urn:x" xmlns:b="urn:x" a:id="1" b:id="2"/>`, CodeParseInvalidXML},
	}

	for _, test := range tests {
		result := Default.Validate(KindUnknown, test.path, []byte(test.content))
		if result.Status != AnalysisStatusInvalid ||
			result.ErrorCount != 1 ||
			len(result.Diagnostics) != 1 ||
			!hasCode(result.Diagnostics, test.code) {
			t.Errorf("%s: want one %s error, got %+v", test.content, codeToken(test.code), result)
		}
	}
}

// TestXMLReferenceAttributes checks identifiers in their actual parent models.
func TestXMLReferenceAttributes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind     Kind
		attr     string
		document string
	}{
		{
			kind:     KindEconomyCore,
			attr:     "name",
			document: `<economycore><classes><rootclass%s/></classes></economycore>`,
		},
		{
			kind:     KindEventSpawns,
			attr:     "name",
			document: `<eventposdef><event%s/></eventposdef>`,
		},
		{
			kind:     KindEventGroups,
			attr:     "name",
			document: `<eventgroupdef><group%s/></eventgroupdef>`,
		},
		{
			kind:     KindEventGroups,
			attr:     "type",
			document: `<eventgroupdef><group name="G"><child%s/></group></eventgroupdef>`,
		},
		{
			kind:     KindEvents,
			attr:     "type",
			document: `<events><event name="E"><children><child%s/></children></event></events>`,
		},
		{
			kind: KindPlayerSpawnPoints,
			attr: "name",
			document: `<playerspawnpoints><fresh>
				<generator_posbubbles><group%s/></generator_posbubbles>
			</fresh></playerspawnpoints>`,
		},
		{
			kind:     KindMapGroupCluster,
			attr:     "file",
			document: `<map><include%s/></map>`,
		},
		{
			kind:     KindIgnoreList,
			attr:     "name",
			document: `<ignore><type%s/></ignore>`,
		},
		{
			kind:     KindTypes,
			attr:     "name",
			document: `<types><type name="A"><category%s/></type></types>`,
		},
		{
			kind:     KindLimitsDefinition,
			attr:     "name",
			document: `<lists><usageflags><usage%s/></usageflags></lists>`,
		},
		{
			kind:     KindLimitsDefinitionUser,
			attr:     "name",
			document: `<user_lists><valueflags><user%s/></valueflags></user_lists>`,
		},
		{
			kind:     KindCEProjectConfig,
			attr:     "name",
			document: `<zg-config><areas><values><value%s/></values></areas></zg-config>`,
		},
	}

	for _, test := range tests {
		for _, variant := range []struct {
			attribute string
			code      lint.Code
		}{
			{attribute: "", code: CodeValidateMissingRequiredAttr},
			{attribute: " " + test.attr + `="  "`, code: CodeValidateEmptyRequiredAttr},
			{attribute: " " + strings.ToUpper(test.attr) + `="X"`, code: CodeValidateMissingRequiredAttr},
			{attribute: " " + test.attr + `="X"`},
		} {
			content := fmt.Sprintf(test.document, variant.attribute)
			result := Default.Validate(test.kind, "custom.xml", []byte(content))

			if variant.code == 0 {
				if result.Status != AnalysisStatusOK || len(result.Diagnostics) != 0 {
					t.Errorf("%s: unexpected result %+v", content, result)
				}

				continue
			}

			if result.Status != AnalysisStatusInvalid || result.ErrorCount != 1 ||
				len(result.Diagnostics) != 1 || !hasCode(result.Diagnostics, variant.code) ||
				!strings.Contains(result.Diagnostics[0].Message, "@"+test.attr) {
				t.Errorf("%s: want one %s for @%s, got %+v", content, codeToken(variant.code), test.attr, result)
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
		result := Default.Validate(KindUnknown, path, []byte(content))
		if result.Status != AnalysisStatusOK || len(result.Diagnostics) != 0 {
			t.Errorf("%s: unexpected result %+v", path, result)
		}
	}

	content := `<custom xmlns:a="urn:a" xmlns:b="urn:b" a:id="1" b:id="2"/><!-- end -->`

	result := Default.Validate(KindUnknown, "custom.xml", []byte(content))
	if result.Status != AnalysisStatusUnsupported ||
		!hasCode(result.Diagnostics, CodeParseUnknownRoot) {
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

	result := Default.Validate(KindUnknown, "db/globals.xml", content)
	if result.Status != AnalysisStatusInvalid {
		t.Fatalf("Default.Validate() status = %q, want %q", result.Status, AnalysisStatusInvalid)
	}

	if !hasCode(result.Diagnostics, CodeGlobalsInvalidTypeTag) {
		t.Fatalf("diagnostics do not contain %s", codeToken(CodeGlobalsInvalidTypeTag))
	}
}

// TestValidateContentUnknownKind checks that an unidentified format is reported as unsupported.
func TestValidateContentUnknownKind(t *testing.T) {
	result := Default.Validate(KindUnknown, "unknown.bin", []byte{0, 1, 2})
	if result.Status != AnalysisStatusUnsupported {
		t.Fatalf("Default.Validate() status = %q, want %q", result.Status, AnalysisStatusUnsupported)
	}

	if result.ErrorCount != 0 || len(result.Diagnostics) != 0 {
		t.Fatalf("Default.Validate() result = %+v, want unsupported without findings", result)
	}
}

// TestValidateContentUnknownXMLRootIsUnsupported checks that the root diagnostic is retained.
func TestValidateContentUnknownXMLRootIsUnsupported(t *testing.T) {
	result := Default.Validate(KindUnknown, "unknown.xml", []byte(`<unsupported/>`))
	if result.Status != AnalysisStatusUnsupported {
		t.Fatalf("Default.Validate() status = %q, want %q", result.Status, AnalysisStatusUnsupported)
	}

	if !hasCode(result.Diagnostics, CodeParseUnknownRoot) {
		t.Fatalf("diagnostics do not contain %s", codeToken(CodeParseUnknownRoot))
	}
}

// TestAnalyzeLintContentReturnsAnalysisResult checks status and diagnostics for invalid JSON.
func TestAnalyzeLintContentReturnsAnalysisResult(t *testing.T) {
	result := Default.Validate(KindUnknown, "cfggameplay.json", []byte(`{"version":`))
	if result.Status != AnalysisStatusInvalid || result.ErrorCount != 1 {
		t.Fatalf("Default.Validate() = %+v, want invalid with one error", result)
	}

	if !hasCode(result.Diagnostics, CodeParseInvalidJSON) {
		t.Fatalf("diagnostics do not contain %s", codeToken(CodeParseInvalidJSON))
	}
}

// TestValidateContentCountsErrorSeverity checks that warnings alone do not invalidate a result.
func TestValidateContentCountsErrorSeverity(t *testing.T) {
	result := makeAnalysisResult([]Finding{
		{Severity: lint.SeverityWarning},
		{Severity: lint.SeverityInfo},
		{Severity: lint.SeverityNotice},
		{Severity: lint.SeverityError},
	})
	if result.Status != AnalysisStatusInvalid || result.ErrorCount != 1 {
		t.Fatalf("makeAnalysisResult() = %+v, want invalid with one error", result)
	}

	result = makeAnalysisResult([]Finding{
		{Severity: lint.SeverityWarning},
		{Severity: lint.SeverityInfo},
		{Severity: lint.SeverityNotice},
	})
	if result.Status != AnalysisStatusOK || result.ErrorCount != 0 {
		t.Fatalf("makeAnalysisResult() = %+v, want ok with no errors", result)
	}
}

// TestValidateFileAs distinguishes read errors from content diagnostics.
func TestValidateFileAs(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "custom.dat")
	if _, err := Default.ValidateFile(KindTypes, path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Default.ValidateFile() error = %v, want os.ErrNotExist", err)
	}

	if err := os.WriteFile(path, []byte(`<types>`), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Default.ValidateFile(KindTypes, path)
	if err != nil {
		t.Fatal(err)
	}

	if result.Status != AnalysisStatusInvalid || !hasCode(result.Diagnostics, CodeParseInvalidXML) {
		t.Fatalf("Default.ValidateFile() = %+v, want invalid XML", result)
	}
}

// TestValidateFile checks a valid catalog and propagation of a missing file error.
func TestValidateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "types.xml")
	if err := os.WriteFile(path, []byte(`<types/>`), 0o600); err != nil {
		t.Fatalf("WriteFile() error: %v", err)
	}

	result, err := Default.ValidateFile(KindUnknown, path)
	if err != nil {
		t.Fatalf("Default.ValidateFile() error: %v", err)
	}

	if result.Status != AnalysisStatusOK || result.ErrorCount != 0 {
		t.Fatalf("Default.ValidateFile() result = %+v, want ok", result)
	}

	if _, err = Default.ValidateFile(
		KindUnknown,
		filepath.Join(t.TempDir(), "missing.xml"),
	); !errors.Is(
		err,
		os.ErrNotExist,
	) {
		t.Fatalf("Default.ValidateFile() missing file error = %v, want os.ErrNotExist", err)
	}
}
