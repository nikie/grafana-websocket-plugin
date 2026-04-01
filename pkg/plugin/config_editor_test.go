package plugin

import (
	"encoding/json"
	"testing"
)

func TestJSONDataToSettingsMap_mixedTypes(t *testing.T) {
	raw := json.RawMessage(`{
		"headerName1": "X-Api-Key",
		"oauthPassThru": true,
		"port": 443,
		"nested": {"k": "v"}
	}`)
	m, err := jsonDataToSettingsMap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["headerName1"] != "X-Api-Key" {
		t.Fatalf("headerName1: got %q", m["headerName1"])
	}
	if m["oauthPassThru"] != "true" {
		t.Fatalf("oauthPassThru: got %q", m["oauthPassThru"])
	}
	if m["port"] != "443" {
		t.Fatalf("port: got %q", m["port"])
	}
	var nested map[string]interface{}
	if err := json.Unmarshal([]byte(m["nested"]), &nested); err != nil {
		t.Fatalf("nested should be JSON object string: %v", err)
	}
}

func TestJSONDataToSettingsMap_empty(t *testing.T) {
	for _, raw := range []json.RawMessage{
		nil,
		json.RawMessage("{}"),
		json.RawMessage("null"),
		json.RawMessage("   "),
	} {
		m, err := jsonDataToSettingsMap(raw)
		if err != nil {
			t.Fatalf("%q: %v", raw, err)
		}
		if len(m) != 0 {
			t.Fatalf("%q: expected empty map, got %v", raw, m)
		}
	}
}
