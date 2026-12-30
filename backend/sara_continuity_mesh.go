package backend

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type continuityAppContextKey struct{}

// This marker is set only at the authenticated, dedicated application ingress;
// shared Mesh authentication and caller-controlled metadata never grant it.
func WithContinuityAppAuthorization(ctx context.Context) context.Context {
	return context.WithValue(ctx, continuityAppContextKey{}, true)
}
func ContinuityAppAuthorized(ctx context.Context) bool {
	return ctx != nil && ctx.Value(continuityAppContextKey{}) == true
}
func continuityMeshCapability(cap string) bool {
	return cap == "sara.continuity.record@1.0.0" || cap == "sara.continuity.recover@1.0.0" || cap == "sara.continuity.status@1.0.0"
}

type continuityScope struct{ key, user, agent string }

func newContinuityScope() *continuityScope {
	key := os.Getenv("SOUL_CONTINUITY_MESH_KEY")
	user := os.Getenv("SOUL_CONTINUITY_SCOPE_USER")
	agent := os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT")
	if len(key) < 32 || key == os.Getenv("SOUL_MESH_HMAC_SECRET") || key == os.Getenv("SOUL_MESH_SECRET") || key == os.Getenv("SOUL_MESH_TOKEN") || key == os.Getenv("N07_APP_TOKEN") || user == "" || agent == "" || user != strings.TrimSpace(user) || agent != strings.TrimSpace(agent) || len(user) > 256 || len(agent) > 128 {
		return nil
	}
	return &continuityScope{key, user, agent}
}
func (p *SARAProxy) ProtectedContinuityMode() bool {
	return p != nil && p.MeshRouting != nil
}
func (s *continuityScope) authorize(ctx context.Context, cap string, body map[string]any) error {
	if s == nil {
		return errors.New("CONTINUITY_NOT_CONFIGURED")
	}
	if !ContinuityAppAuthorized(ctx) {
		return errors.New("CONTINUITY_APP_AUTH_REQUIRED")
	}
	if cap == "sara.continuity.status@1.0.0" {
		return nil
	}
	scope := body
	if cap == "sara.continuity.record@1.0.0" {
		var ok bool
		scope, ok = body["record"].(map[string]any)
		if !ok {
			return errors.New("CONTINUITY_RECORD_REQUIRED")
		}
		if body["require_durable"] != true {
			return errors.New("CONTINUITY_DURABILITY_REQUIRED")
		}
	}
	if scope["scope_user"] != s.user || scope["scope_agent"] != s.agent {
		return errors.New("CONTINUITY_SCOPE_DENIED")
	}
	return nil
}
func (s *continuityScope) mac(direction, cap, corr string, stamp int64, nonce, encoded string) []byte {
	source, target := "N07", "N01"
	if direction == "response" {
		source, target = "N01", "N07"
	}
	data := strings.Join([]string{"soul-continuity/1/" + direction, source, target, cap, base64.StdEncoding.EncodeToString([]byte(corr)), strconv.FormatInt(stamp, 10), nonce, encoded}, "\n")
	mac := hmac.New(sha256.New, []byte(s.key))
	mac.Write([]byte(data))
	return mac.Sum(nil)
}
func (s *continuityScope) seal(ctx context.Context, cap, corr string, body map[string]any) (map[string]any, string, error) {
	if err := s.authorize(ctx, cap, body); err != nil {
		return nil, "", err
	}
	if cap == "sara.continuity.status@1.0.0" {
		body = map[string]any{"scope_user": s.user, "scope_agent": s.agent}
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, "", err
	}
	encoded := base64.StdEncoding.EncodeToString(raw)
	if len(encoded) > 255*1024 {
		return nil, "", errors.New("CONTINUITY_REQUEST_BOUND")
	}
	b := make([]byte, 16)
	if _, err = rand.Read(b); err != nil {
		return nil, "", err
	}
	nonce := hex.EncodeToString(b)
	stamp := time.Now().UnixMilli()
	return map[string]any{"encoded": encoded, "nonce": nonce, "timestamp": stamp, "mac": hex.EncodeToString(s.mac("request", cap, corr, stamp, nonce, encoded))}, nonce, nil
}
func (s *continuityScope) open(cap, corr, nonce string, receipt map[string]any) (map[string]any, error) {
	encoded, ok1 := receipt["encoded"].(string)
	mac, ok2 := receipt["mac"].(string)
	stamp, ok3 := receipt["timestamp"].(float64)
	if !ok1 || !ok2 || !ok3 || stamp != float64(int64(stamp)) || receipt["nonce"] != nonce || len(receipt) != 4 || len(encoded) > 700*1024 {
		return nil, errors.New("CONTINUITY_RESPONSE_AUTH_INVALID")
	}
	ts := int64(stamp)
	delta := time.Now().UnixMilli() - ts
	provided, err := hex.DecodeString(mac)
	if err != nil || delta > 30_000 || delta < -30_000 || !hmac.Equal(provided, s.mac("response", cap, corr, ts, nonce, encoded)) {
		return nil, errors.New("CONTINUITY_RESPONSE_AUTH_INVALID")
	}
	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(raw) > 512*1024 {
		return nil, errors.New("CONTINUITY_RESPONSE_BOUND")
	}
	var value map[string]any
	if err = json.Unmarshal(raw, &value); err != nil || value == nil {
		return nil, fmt.Errorf("CONTINUITY_RESPONSE_BODY_INVALID")
	}
	return value, nil
}
