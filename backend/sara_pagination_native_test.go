package backend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContinuityRecoveryRejectsInvalidCursorCountsAndRepeatedIdentity(t *testing.T) {
	for _, scenario := range []string{"fractional_count", "skipped_cursor", "duplicate_identity", "negative_total", "empty_truncated"} {
		t.Run(scenario, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var b map[string]any
				_ = json.NewDecoder(r.Body).Decode(&b)
				offset := b["offset"].(float64)
				p := map[string]any{"scope": map[string]any{"scope_user": "u", "scope_agent": "a"}, "records": []any{map[string]any{"record_id": "first"}}, "recovered_count": 1, "total_count": 2, "offset": offset, "limit": 100, "snapshot_at": "2026-12-30T06:40:00Z", "truncated": true, "next_offset": 1, "integrity_verified": true}
				if offset > 0 {
					p["truncated"] = false
					p["next_offset"] = nil
					p["records"] = []any{map[string]any{"record_id": "second"}}
				}
				switch scenario {
				case "fractional_count":
					p["recovered_count"] = 1.5
				case "skipped_cursor":
					if offset == 0 {
						p["next_offset"] = 2
					}
				case "duplicate_identity":
					p["records"] = []any{map[string]any{"record_id": "first"}}
				case "negative_total":
					p["total_count"] = -1
				case "empty_truncated":
					if offset == 0 {
						p["records"] = []any{}
						p["recovered_count"] = 0
					}
				}
				_ = json.NewEncoder(w).Encode(p)
			}))
			defer server.Close()
			proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "fixture"})
			if result, err := proxy.ContinuityRecoverAll(context.Background(), "u", "a", false, "", "fixture"); err == nil || result != nil {
				t.Fatalf("invalid page chain accepted: %v %v", result, err)
			}
		})
	}
}
