package protocol

import (
	"reflect"
	"testing"
)

func TestExecutableCapabilityEvidenceIsDirect(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   map[string]any
		want []string
		ok   bool
	}{
		{"nested provider excluded", map[string]any{"payload": map[string]any{"executableCapabilities": []any{"real@1.0.0", map[string]any{"id": "other@1.0.0", "name": "not-an-alias"}}, "agents": []any{map[string]any{"executableCapabilities": []any{"foreign"}}}}}, []string{"real@1.0.0", "other@1.0.0"}, true},
		{"explicit empty", map[string]any{"payload": map[string]any{"executableCapabilities": []any{}, "capabilities": []any{"declared"}}}, []string{}, true},
		{"envelope cannot override payload", map[string]any{"executableCapabilities": []any{"foreign"}, "payload": map[string]any{"capabilities": []any{"declared"}}}, nil, false},
		{"invalid", map[string]any{"executableCapabilities": "declared"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ExecutableCapabilities(tc.in)
			if ok != tc.ok || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v %v", got, ok)
			}
		})
	}
}

func TestExecutableEvidenceRejectsUnsignedWrapperAndMalformedExplicitField(t *testing.T) {
	wrapper := map[string]any{"protocol": "soul-mesh/1", "executableCapabilities": []any{"foreign"}}
	if _, ok := ExecutableCapabilities(wrapper); ok {
		t.Fatal("wrapper extras became executable authority")
	}
	malformed := map[string]any{"payload": map[string]any{"executableCapabilities": "wrong", "capabilities": []any{"mesh.discovery"}}}
	if _, ok := ExecutableCapabilities(malformed); ok || !ExecutableCapabilityFieldPresent(malformed) {
		t.Fatal("malformed explicit confused with absent")
	}
}
