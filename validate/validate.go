// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package validate

import (
	"fmt"
	"os"
	"strings"

	"github.com/woozymasta/dzce"
	"github.com/woozymasta/dzce/diagnostic"
	"github.com/woozymasta/dzce/editor"
	"github.com/woozymasta/dzce/internal/jsonindex"
	"github.com/woozymasta/dzce/internal/revision"
	"github.com/woozymasta/dzce/internal/source"
	"github.com/woozymasta/dzce/internal/xmlindex"
)

const (
	// Default applies CE checks while allowing extensions.
	Default Mode = 0

	// StrictXML reports unknown or repeated fields, unexpected text and empty numbers.
	StrictXML Mode = 1

	// StrictJSON checks key spelling, duplicates and nulls in typed fields.
	StrictJSON Mode = 2

	// Strict enables both format-specific checks.
	Strict = StrictXML | StrictJSON
)

const (
	// OK means the content was checked without error-severity findings.
	OK Status = "ok"

	// Invalid means parsing or checks produced an error-severity finding.
	Invalid Status = "invalid"

	// Unsupported means the kind could not be identified or is not registered.
	Unsupported Status = "unsupported"
)

// Status reports whether content was recognized and passed CE checks.
type Status string

// Result contains the status, error count, and diagnostics for CE content.
type Result struct {
	// Status reports whether the content was recognized and passed checks.
	Status Status `json:"status"`

	// Diagnostics contains parse, structural, and semantic findings.
	Diagnostics []diagnostic.Finding `json:"diagnostics"`

	// ErrorCount is the number of diagnostics with error severity.
	ErrorCount int `json:"errorCount"`
}

// Mode controls how unknown or ignored input is handled.
type Mode uint8

// Bytes checks a buffer, including malformed input. Pass [dzce.KindUnknown]
// to detect the kind from path and content. An explicit kind wins.
func (m Mode) Bytes(kind dzce.Kind, path string, data []byte) Result {
	path = strings.TrimSpace(path)
	if kind == dzce.KindUnknown {
		kind = dzce.DetectContent(path, data)
	}

	f, known := kind.Format()
	buf := source.New(data)

	var (
		x        *xmlindex.Index
		findings []diagnostic.Finding
	)

	if f.Encoding == "xml" ||
		(kind == dzce.KindUnknown && strings.EqualFold(fileExt(path), ".xml")) {
		var shape *xmlindex.Shape

		if known {
			shape = xmlindex.Describe(f.Model)
		}

		var err error

		x, findings, err = xmlindex.Parse(buf, path, shape, m&StrictXML != 0, false)
		if err != nil {
			findings = append(
				findings,
				diagnostic.New(
					diagnostic.ParseInvalidXML, path,
					fmt.Sprintf("failed to parse XML payload: %v", err),
				),
			)
			x.LocateToken(findings[len(findings)-1:])

			return makeAnalysisResult(findings)
		}
	}

	if !known {
		result := makeAnalysisResult(findings)
		result.Status = Unsupported

		return result
	}

	value, err := kind.Decode(data)

	return m.check(f, path, x, jsonindex.Index{Buffer: buf}, findings, value, err)
}

// Document reuses the source index and decoded model for every validation of this revision.
func (m Mode) Document(doc *editor.Document) Result {
	s := (*revision.Snapshot)(doc)
	f, _ := doc.Kind().Format()
	value, err := s.Decoded()

	return m.check(f, doc.Path(), s.XML(), s.JSON(), s.Findings(m&StrictXML != 0), value, err)
}

// File reads a file and checks it with [Mode.Bytes].
// Only read failures return a non-nil error.
func (m Mode) File(kind dzce.Kind, path string) (Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Result{}, fmt.Errorf("read CE file %q: %w", path, err)
	}

	return m.Bytes(kind, path, data), nil
}

// check runs the same rules for a standalone buffer and a cached revision.
func (m Mode) check(
	format dzce.Format,
	normalizedPath string,
	x *xmlindex.Index,
	s jsonindex.Index,
	diagnostics []diagnostic.Finding,
	value any,
	err error,
) Result {
	isJSON := format.Encoding == "json"

	var strict *jsonindex.Shape

	if isJSON && m&StrictJSON != 0 {
		strict = schemaFor(format).strict
	}

	if err != nil {
		kind := format.Kind

		switch {
		case isJSON:
			diagnostics = append(diagnostics, diagnostic.New(
				diagnostic.ParseInvalidJSON, normalizedPath,
				fmt.Sprintf("failed to decode JSON kind %s: %v", kind, err),
			))

		case x != nil:
			diagnostics = append(diagnostics, diagnostic.New(
				diagnostic.ParseInvalidXML, normalizedPath,
				fmt.Sprintf("failed to decode XML kind %s: %v", kind, err),
			))

		default:
			diagnostics = append(diagnostics, diagnostic.New(
				diagnostic.ParseInvalidContent, normalizedPath,
				fmt.Sprintf("failed to decode content kind %s: %v", kind, err),
			))
		}

		failure := diagnostics[len(diagnostics)-1:]
		if isJSON {
			extra := s.LocateError(normalizedPath, failure, err, strict)
			diagnostics = append(diagnostics, extra...)
		} else if x != nil {
			x.LocateError(failure, err)
		}

		return makeAnalysisResult(diagnostics)
	}

	var findings []diagnostic.Finding

	if isJSON {
		findings = analyzeJSON(&s, normalizedPath, value, schemaFor(format))
		if len(findings) > 0 || strict != nil {
			diagnostics = s.LocateFields(normalizedPath, findings, strict)
		}
	} else if x != nil {
		findings = analyzeDecodedValue(x.Root(), normalizedPath, value)
	}

	return makeAnalysisResult(append(diagnostics, findings...))
}

// makeAnalysisResult derives the result status and error count from finding severities.
func makeAnalysisResult(diagnostics []diagnostic.Finding) Result {
	diagnostic.Sort(diagnostics)

	result := Result{
		Status:      OK,
		Diagnostics: diagnostics,
	}

	for i := range diagnostics {
		if diagnostics[i].Severity == diagnostic.Error {
			result.ErrorCount++
		}
	}

	if result.ErrorCount > 0 {
		result.Status = Invalid
	}

	return result
}

// fileExt recognizes both slash styles on every host.
func fileExt(path string) string {
	for index := len(path) - 1; index >= 0; index-- {
		char := path[index]
		if char == '.' {
			return path[index:]
		}

		if char == '\\' || char == '/' {
			break
		}
	}

	return ""
}
