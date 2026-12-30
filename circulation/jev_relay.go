package circulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

var codeRE = regexp.MustCompile(`^CIRCULATION_[A-Z_]{1,64}$`)

// ForwardJEV carries the opaque, end-to-end origin proof to the independently
// configured owner process. It does not hold JEV's private origin/receipt key,
// substitute an N07 receipt, or call a model. N01 verifies JEV's signed result.
func ForwardJEV(ctx context.Context, base, cap, corr string, stamp int64, payload map[string]any) (map[string]any, int, error) {
	return ForwardJEVOrigin(ctx, base, "N01", cap, corr, stamp, payload)
}
func ForwardJEVOrigin(ctx context.Context, base, origin, cap, corr string, stamp int64, payload map[string]any) (map[string]any, int, error) {
	u, e := url.Parse(base)
	if e != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, 503, errors.New("CIRCULATION_JEV_ROUTE_UNCONFIGURED")
	}
	if !exact(payload, "origin", "target", "body_b64", "originProof") || (!ownerOrigin(origin) && origin != "N07") || origin == "JEV" || payload["origin"] != origin || payload["target"] != "JEV" || !goodID(corr) {
		return nil, 422, errors.New("CIRCULATION_IDENTITY")
	}
	body, e := json.Marshal(map[string]any{"source": origin, "gateway": "N07", "capability": cap, "correlation_id": corr, "timestamp_ms": stamp, "payload": payload})
	if e != nil || len(body) > 16384 {
		return nil, 413, errors.New("CIRCULATION_PAYLOAD_BOUND")
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+u.Host+"/v1/circulation", bytes.NewReader(body))
	if e != nil {
		return nil, 502, errors.New("CIRCULATION_JEV_UNCONFIRMED")
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Timeout: 6 * time.Second}
	resp, e := client.Do(req)
	if e != nil {
		return nil, 502, errors.New("CIRCULATION_JEV_UNCONFIRMED")
	}
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if e != nil || len(raw) > 65536 {
		return nil, 502, errors.New("CIRCULATION_JEV_UNCONFIRMED")
	}
	var result map[string]any
	if json.Unmarshal(raw, &result) != nil {
		return nil, 502, errors.New("CIRCULATION_JEV_UNCONFIRMED")
	}
	if resp.StatusCode != 200 {
		if code, ok := result["code"].(string); ok && codeRE.MatchString(code) && resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return nil, resp.StatusCode, errors.New(code)
		}
		return nil, 502, errors.New("CIRCULATION_JEV_UNCONFIRMED")
	}
	if !exact(result, "receipt_b64", "consumerProof") {
		return nil, 502, errors.New("CIRCULATION_JEV_RECEIPT_INVALID")
	}
	if b, ok := result["receipt_b64"].(string); !ok || len(b) == 0 || len(b) > 65536 {
		return nil, 502, errors.New("CIRCULATION_JEV_RECEIPT_INVALID")
	}
	if p, ok := result["consumerProof"].(string); !ok || len(p) != 64 {
		return nil, 502, errors.New("CIRCULATION_JEV_RECEIPT_INVALID")
	}
	return result, 200, nil
}
