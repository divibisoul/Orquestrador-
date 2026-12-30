package backend

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	// Exact, unmodified source extraction from the restored Temporal Gitlink.
	collection "github.com/divibisoul/Orquestrador-/integrations/temporal-pagination/native"
)

const TemporalPagingSourcePin = "d955aa6b97a9b618b7f0bcfd5232964505d42120"

func pageInteger(v any, max int) (int, bool) {
	switch n := v.(type) {
	case int:
		if n >= 0 && n <= max {
			return n, true
		}
	case float64:
		if !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0 && n <= float64(max) && n == math.Trunc(n) {
			return int(n), true
		}
	}
	return 0, false
}
func (p *SARAProxy) ContinuityRecoverAll(ctx context.Context, scopeUser, scopeAgent string, includeClosed bool, query string, correlationID string) (map[string]any, error) {
	const pageSize = 100
	const maxPages = 10
	const ceiling = pageSize * maxPages
	var lastPage map[string]any
	snapshotAt := ""
	totalCount := -1
	pagesFetched := 0
	var durabilityState, snapshotDigest, durabilityProof any
	seen := map[string]bool{}
	var allRecords []any
	// Native Temporal iterator drives the *actual* SARA page transport, not a
	// simulated history. The adapter validates every page and owns the bound.
	iterator := collection.NewPagingIterator(func(token []byte) ([]any, []byte, error) {
		if pagesFetched >= maxPages {
			return nil, nil, fmt.Errorf("CONTINUITY_RECOVERY_INCOMPLETE: more than %d pages remain", maxPages)
		}
		offset := 0
		if len(token) > 0 {
			n, err := strconv.Atoi(string(token))
			if err != nil || n < 1 || n > ceiling {
				return nil, nil, errors.New("CONTINUITY_RECOVERY_CURSOR_INVALID")
			}
			offset = n
		}
		page, err := p.ContinuityRecoverPage(ctx, scopeUser, scopeAgent, includeClosed, query, pageSize, offset, snapshotAt, correlationID)
		if err != nil {
			return nil, nil, err
		}
		pagesFetched++
		pageSnapshot, ok := page["snapshot_at"].(string)
		if !ok || strings.TrimSpace(pageSnapshot) == "" {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: SARA response omitted snapshot_at")
		}
		if _, err := time.Parse(time.RFC3339Nano, pageSnapshot); err != nil {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_SNAPSHOT_INVALID")
		}
		if snapshotAt == "" {
			snapshotAt = pageSnapshot
		} else if snapshotAt != pageSnapshot {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_SNAPSHOT_CHANGED")
		}
		// A multi-page attestation must refer to one exact snapshot, not
		// simply inherit the last page's positive label or proof.
		if pagesFetched == 1 {
			durabilityState = page["durability_state"]
			snapshotDigest = page["snapshot_sha256"]
			durabilityProof = page["durability_proof"]
		} else if !reflect.DeepEqual(durabilityState, page["durability_state"]) || !reflect.DeepEqual(snapshotDigest, page["snapshot_sha256"]) || !reflect.DeepEqual(durabilityProof, page["durability_proof"]) {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_DURABILITY_EVIDENCE_CHANGED")
		}
		if integrity, ok := page["integrity_verified"].(bool); !ok || !integrity {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INTEGRITY_UNVERIFIED")
		}
		scope, ok := page["scope"].(map[string]any)
		if !ok || scope["scope_user"] != scopeUser || scope["scope_agent"] != scopeAgent {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_SCOPE_MISMATCH")
		}
		pageOffset, ok := pageInteger(page["offset"], ceiling)
		if !ok || pageOffset != offset {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_OFFSET_MISMATCH")
		}
		records, ok := page["records"].([]any)
		if !ok || len(records) > pageSize {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_RECORDS_INVALID")
		}
		count, ok := pageInteger(page["recovered_count"], pageSize)
		if !ok || count != len(records) {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_COUNT_MISMATCH")
		}
		total, ok := pageInteger(page["total_count"], ceiling)
		if !ok {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: invalid total_count or safe ceiling exceeded")
		}
		if totalCount < 0 {
			totalCount = total
		} else if total != totalCount {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: total_count changed between pages")
		}
		if offset+count > totalCount {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_COUNT_MISMATCH")
		}
		for _, item := range records {
			record, ok := item.(map[string]any)
			if !ok {
				return nil, nil, errors.New("CONTINUITY_RECOVERY_RECORD_INVALID")
			}
			id, ok := record["record_id"].(string)
			if !ok || strings.TrimSpace(id) == "" || seen[id] {
				return nil, nil, errors.New("CONTINUITY_RECOVERY_RECORD_IDENTITY_INVALID")
			}
			seen[id] = true
			// The current structured scope contract includes each record's scope. Older
			// direct rollback clients may omit it, but conflicting fields never pass.
			for k, expected := range map[string]string{"scope_user": scopeUser, "scope_agent": scopeAgent} {
				v, present := record[k]
				if (present && v != expected) || (!present && p.ProtectedContinuityMode()) {
					return nil, nil, errors.New("CONTINUITY_RECOVERY_RECORD_SCOPE_MISMATCH")
				}
			}
		}
		truncated, ok := page["truncated"].(bool)
		if !ok {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: SARA response omitted truncation state")
		}
		lastPage = page
		if !truncated {
			if offset+count != totalCount || page["next_offset"] != nil {
				return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: terminal page not consistent")
			}
			return records, nil, nil
		}
		next, ok := pageInteger(page["next_offset"], ceiling)
		// Native iterator recursively skips empty pages. Disallow empty nonterminal
		// pages and enforce a strictly contiguous cursor before handing it a token.
		if !ok || count == 0 || next != offset+count || next >= totalCount {
			return nil, nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: pagination cursor not contiguous")
		}
		if pagesFetched >= maxPages {
			return nil, nil, fmt.Errorf("CONTINUITY_RECOVERY_INCOMPLETE: more than %d pages remain", maxPages)
		}
		return records, []byte(strconv.Itoa(next)), nil
	})
	for iterator.HasNext() {
		record, err := iterator.Next()
		if err != nil {
			return nil, err
		}
		allRecords = append(allRecords, record)
	}
	if lastPage == nil {
		return nil, errors.New("CONTINUITY_RECOVERY_EMPTY_RESPONSE")
	}
	if len(allRecords) != totalCount || len(seen) != totalCount {
		return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: recovered count does not match total count")
	}
	// Preserve the previous result's shape. No partially recovered data leaves
	// the boundary after a failed page; successful empty recovery is an array.
	if allRecords == nil {
		allRecords = []any{}
	}
	lastPage["records"] = allRecords
	lastPage["recovered_count"] = len(allRecords)
	lastPage["total_count"] = totalCount
	lastPage["truncated"] = false
	lastPage["next_offset"] = nil
	lastPage["pages_fetched"] = pagesFetched
	lastPage["recovery_complete"] = true
	lastPage["pagination_engine"] = "TEMPORAL_NATIVE_PAGING_ITERATOR"
	lastPage["pagination_source_pin"] = TemporalPagingSourcePin
	return lastPage, nil
}
