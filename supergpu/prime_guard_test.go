package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

func TestPrimeGuardNative(t *testing.T) {
	receipt, source := os.Getenv("N07_PRIME_TEST_RECEIPT"), os.Getenv("N07_PRIME_TEST_SOURCE")
	if receipt == "" || source == "" {
		t.Skip("native build receipt not configured")
	}
	a := NewPrimeGuard(receipt, source)
	if !a.Configured() {
		t.Fatal("verified native source and executable unavailable")
	}
	req := json.RawMessage(`{"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":[2,3],"require_accelerator":"false"}}`)
	got, e := a.Audit(context.Background(), req)
	if e != nil || got.ExecutionAuthorized || !got.NativeToolValidation || got.Arguments.RequireAccelerator || len(got.Arguments.Values) != 2 || got.Arguments.Values[1] != 3 {
		t.Fatal(got, e)
	}
	for _, raw := range []string{
		`{"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":[2],"require_accelerator":true}}`,
		`{"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":["2"],"require_accelerator":false}}`,
		`{"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":[2],"require_accelerator":false,"authority":"forged"}}`,
		`{"capability":"mesh.supergpu.execute@1.0.0","arguments":{"operation":"square","values":[],"require_accelerator":false}}`,
		`{"capability":"arbitrary","arguments":{"operation":"square","values":[2],"require_accelerator":false}}`,
	} {
		if _, err := a.Audit(context.Background(), json.RawMessage(raw)); err == nil {
			t.Fatal("rejected input was accepted")
		}
	}
	if NewPrimeGuard(receipt, t.TempDir()).Configured() {
		t.Fatal("missing pin accepted")
	}
}
