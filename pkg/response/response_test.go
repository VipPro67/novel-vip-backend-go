package response

import (
	"encoding/json"
	"testing"
)

func TestControllerResponseUsesStatusCode(t *testing.T) {
	resp := Success("ok", map[string]string{"hello": "world"})

	payload, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}

	if string(payload) == "" {
		t.Fatal("expected non-empty payload")
	}
	if !jsonContains(payload, `"statusCode":200`) {
		t.Fatalf("expected statusCode field in payload: %s", payload)
	}
	if jsonContains(payload, `"status":200`) {
		t.Fatalf("unexpected legacy status field in payload: %s", payload)
	}
}

func TestPageResponseUsesPageNumber(t *testing.T) {
	page := NewPageResponse([]string{"a", "b"}, 5, 1, 2)

	payload, err := json.Marshal(page)
	if err != nil {
		t.Fatalf("marshal page response: %v", err)
	}

	if !jsonContains(payload, `"pageNumber":1`) {
		t.Fatalf("expected pageNumber field in payload: %s", payload)
	}
	if jsonContains(payload, `"currentPage"`) {
		t.Fatalf("unexpected legacy currentPage field in payload: %s", payload)
	}
	if jsonContains(payload, `"hasNext"`) || jsonContains(payload, `"hasPrevious"`) {
		t.Fatalf("unexpected legacy navigation fields in payload: %s", payload)
	}
}

func jsonContains(payload []byte, needle string) bool {
	return string(payload) != "" && len(payload) >= len(needle) && contains(string(payload), needle)
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
