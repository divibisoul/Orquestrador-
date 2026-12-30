package learning

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestFedMLNativeWeightedRouteProjection(t *testing.T) {
	a := NewFedMLAnalyticsFromEnv()
	if a == nil {
		t.Skip("native optional bridge required")
	}
	snap := Snapshot{LearnedRoutes: 2, Routes: map[string]RouteState{"a": {Attempts: 3, Successes: 2}, "b": {Attempts: 1, Successes: 1}}}
	r := a.Audit(context.Background(), snap)
	if r.Status != "VERIFIED" || r.WeightedPositiveRate == nil || math.Abs(*r.WeightedPositiveRate-.75) > 1e-12 || r.EqualGroupMean == nil || math.Abs(*r.EqualGroupMean-5.0/6) > 1e-12 || r.Attempts != 4 {
		t.Fatalf("wrong aggregate: %+v", r)
	}
	old := a.digest
	a.digest = "bad"
	defer func() { a.digest = old }()
	q := a.Audit(context.Background(), snap)
	if q.Status != "UNCONFIRMED" || q.WeightedPositiveRate != nil {
		t.Fatalf("invalid bridge reported native proof: %+v", q)
	}
}

func TestFedMLInvalidGroupsAreNotSilentlyAveraged(t *testing.T) {
	a := &FedMLAnalytics{}
	for _, tc := range []struct {
		snap Snapshot
		want string
	}{
		{Snapshot{Routes: map[string]RouteState{}, LearnedRoutes: 0}, "EMPTY_NO_OBSERVATION"},
		{Snapshot{Routes: map[string]RouteState{"a": {Attempts: 2, Successes: 3}}, LearnedRoutes: 1}, "PARTIAL_NO_AGGREGATE"},
		{Snapshot{Routes: map[string]RouteState{"a": {Attempts: 0}}, LearnedRoutes: 1}, "PARTIAL_NO_AGGREGATE"},
		{Snapshot{Routes: map[string]RouteState{"a": {Attempts: 1, Successes: 1}}, LearnedRoutes: 2}, "INCONSISTENT_SNAPSHOT"},
	} {
		r := a.Audit(context.Background(), tc.snap)
		if r.Status != tc.want || r.WeightedPositiveRate != nil {
			t.Fatalf("bad: %+v", r)
		}
	}
}

func TestFedMLNativeOwnerEffectsAndReadOnlyProjection(t *testing.T) {
	a := NewFedMLAnalyticsFromEnv()
	if a == nil {
		t.Skip("native optional bridge required")
	}
	m := guardMachine(t, nil)
	ctx := context.Background()
	for i, v := range []struct {
		cap     string
		success bool
	}{{"a-private-marker", true}, {"a-private-marker", true}, {"a-private-marker", false}, {"b", true}} {
		if err := m.ObserveRoute(ctx, "N07", "N06", v.cap, fmt.Sprintf("fedml-native-%d", i), v.success); err != nil {
			t.Fatal(err)
		}
	}
	before := m.Snapshot()
	report := a.Audit(ctx, before)
	again := a.Audit(ctx, m.Snapshot())
	if !reflect.DeepEqual(before, m.Snapshot()) || !reflect.DeepEqual(report, again) {
		t.Fatal("audit changed owner state or inconsistent repeat")
	}
	if before.Experiences != 4 || report.Attempts != 4 || report.PositiveRewards != 3 || report.GroupCount != 2 || report.Status != "VERIFIED" || report.WeightedPositiveRate == nil || math.Abs(*report.WeightedPositiveRate-.75) > 1e-12 || report.EqualGroupMean == nil || math.Abs(*report.EqualGroupMean-5.0/6) > 1e-12 {
		t.Fatalf("incorrect actual owner projection: %+v", report)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "a-private-marker") {
		t.Fatal("raw route identity leaked")
	}
}
func TestFedMLProjectionBounds(t *testing.T) {
	a := &FedMLAnalytics{}
	routes := map[string]RouteState{}
	for i := 0; i < fedmlMaxGroups+1; i++ {
		routes[fmt.Sprint(i)] = RouteState{Attempts: 1, Successes: 1}
	}
	r := a.Audit(context.Background(), Snapshot{Routes: routes, LearnedRoutes: len(routes)})
	if r.Status != "PARTIAL_NO_AGGREGATE" || r.WeightedPositiveRate != nil || r.OmittedGroups != len(routes) || len(r.Groups) != 0 {
		t.Fatalf("unsafe oversize: %+v", r)
	}
	r = a.Audit(context.Background(), Snapshot{Routes: map[string]RouteState{"a": {Attempts: fedmlMaxCount, Successes: 1}, "b": {Attempts: 1, Successes: 1}}, LearnedRoutes: 2})
	if r.Status != "PARTIAL_NO_AGGREGATE" || r.WeightedPositiveRate != nil {
		t.Fatalf("overflow accepted: %+v", r)
	}
	b := &fedmlOutputBuffer{}
	if _, err := io.Copy(b, strings.NewReader(strings.Repeat("x", fedmlMaxOutput+1))); err == nil || b.buffer.Len() > fedmlMaxOutput {
		t.Fatal("output limit bypassed")
	}
}
