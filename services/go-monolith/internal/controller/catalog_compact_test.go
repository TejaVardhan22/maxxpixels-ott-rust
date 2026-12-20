package controller

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestPublicCatalogCompactResponse(t *testing.T) {
	rows := []map[string]interface{}{{"id": 1, "title": "Example"}}
	for _, tc := range []struct {
		query string
		keys  int
	}{
		{"", 3},
		{"?compact=1", 1},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/api/v1/cms/sections"+tc.query, nil)
		writePublicCatalogList(w, r, rows, "sections", "items")
		var result map[string]json.RawMessage
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if len(result) != tc.keys || result["data"] == nil {
			t.Fatalf("unexpected response keys: %s", w.Body.String())
		}
	}
}

func TestPublicCatalogCompactEmptyList(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/v1/cms/sections?compact=1", nil)
	writePublicCatalogList(w, r, nil, "sections", "items")
	var result map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || string(result["data"]) != "[]" {
		t.Fatalf("expected an empty array: %s", w.Body.String())
	}
}
