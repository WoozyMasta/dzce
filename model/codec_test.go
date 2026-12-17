// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/dzce

package model

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestXMLRootMetadata keeps XML root enforcement out of the public JSON payload.
func TestXMLRootMetadata(t *testing.T) {
	file, err := DecodeXML[TypesFile]([]byte(`<types/>`))
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(file)
	if err != nil || string(data) != "{}" {
		t.Fatalf("marshal empty catalog = %s, %v", data, err)
	}

	if _, err := DecodeXML[TypesFile]([]byte(`<events/>`)); err == nil {
		t.Fatal("accepted a different XML root")
	}
}

// TestWeatherToggleRoundTrip checks numeric JSON and the XML text aliases.
func TestWeatherToggleRoundTrip(t *testing.T) {
	t.Parallel()

	file, err := DecodeXML[WeatherFile]([]byte(`<weather reset="YES" enable="off"/>`))
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage

	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}

	if string(fields["reset"]) != "1" || string(fields["enable"]) != "0" {
		t.Fatalf("expected numeric weather toggles, got %s", data)
	}

	var decoded WeatherFile

	if err := json.Unmarshal([]byte(`{"reset":0,"enable":1}`), &decoded); err != nil {
		t.Fatal(err)
	}

	xmlData, err := EncodeXML(&decoded)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := DecodeXML[WeatherFile](xmlData)
	if err != nil {
		t.Fatal(err)
	}

	if restored.Reset != 0 || restored.Enable != 1 {
		t.Fatalf("weather toggles changed during XML round trip: %s", xmlData)
	}
}

// TestWeatherToggleJSON checks legacy strings and rejects invalid input without changing the value.
func TestWeatherToggleJSON(t *testing.T) {
	t.Parallel()

	var file WeatherFile

	if err := json.Unmarshal([]byte(`{"reset":"1","enable":"0"}`), &file); err != nil {
		t.Fatal(err)
	}

	if file.Reset != 1 || file.Enable != 0 {
		t.Fatalf("legacy toggles decoded as reset=%d enable=%d", file.Reset, file.Enable)
	}

	for _, input := range []string{"-1", "2", "0.5", "true", "null", `"invalid"`} {
		toggle := WeatherToggle(1)
		if err := json.Unmarshal([]byte(input), &toggle); err == nil || toggle != 1 {
			t.Errorf("unmarshal %s: got toggle=%d, err=%v", input, toggle, err)
		}
	}
}

// TestEffectAreaSettings preserves explicit false and zero through the JSON codec.
func TestEffectAreaSettings(t *testing.T) {
	data := []byte(`{
	"Areas": [{
		"Data": {
			"InnerRingCount": 2,
			"InnerPartDist": 40,
			"OuterRingToggle": false,
			"OuterPartDist": 10,
			"OuterOffset": -5,
			"VerticalLayers": 0,
			"VerticalOffset": 10,
			"EffectModifier": true,
			"EffectInterval": 600,
			"EffectDuration": 30
		}
	}]
}`)

	file, err := DecodeJSON[EffectAreaFile](data)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := EncodeJSON(file)
	if err != nil {
		t.Fatal(err)
	}

	var want, got any

	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("area settings changed: %s", encoded)
	}
}
