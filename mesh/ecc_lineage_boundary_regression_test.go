package mesh

import (
	"net/http"
	"testing"
)

func TestECCLineageRequiresMeshAuthenticationBeforeDispatch(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", "agent.arsenal.ecc.lineage.verify@1.0.0", "ecc-no-auth", nil)
	wire["payload"] = map[string]any{"mode": "baseline"}
	if _, code := postWire(t, h, wire); code != http.StatusForbidden {
		t.Fatalf("unauthenticated lineage must reject before dispatch; got %d", code)
	}
	h.Secret = testSecret
	if _, code := postWire(t, h, wire); code != http.StatusUnauthorized {
		t.Fatalf("unsigned request allowed; got %d", code)
	}
}
