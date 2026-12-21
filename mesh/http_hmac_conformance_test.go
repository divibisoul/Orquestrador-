package mesh

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const peerGoldenSecret = "01234567890123456789012345678901"

func peerGoldenPayload() map[string]any {
	return map[string]any{
		"z": "<tag>&",
		"a": map[string]any{"10": "ten", "2": "two", "line": "\u2028"},
		"floatLarge": float64(1e6),
		"floatSmall": float64(1e-6),
		"floatNegative": float64(-1e-5),
	}
}

func TestCanonicalN01BytesMatchesAllPeerGoGoldenVectors(t *testing.T) {
	vectors := []struct {
		name, source, runtime, expected string
		metaNonce bool
	}{
		{"N01", "N01", "n01", "b7ec3645a6ebd0304145e337c26f9ad1dcac9ebd544e535838b66d4ce75654c2", true},
		{"N02", "N02", "n02", "6be1256f5f0e7bab6376b70afd03a8d21b31ad4f7fe437b5e7cce6fa1c798ed4", false},
		{"N03", "N03", "n03", "f149a9f325bc7962736ebcc3b26651583acde1383afc36de4fb5ad49e5c306a0", true},
		{"N04", "N04", "nextjs-ai-chatbots", "9908190dfafe13e022361feb38c8cd97dc6b148ca6765d1ae76cb44bb0ba6866", true},
		{"N05", "N05", "nextjs-ai-chatbot", "f12d4c5ce11d417dc90f7bd2f264cd652690fc3b379d00c76ec98e43e34ef7f1", true},
		{"N06", "N06", "nextjs-ai-chatbot-2000", "3aa6fd6fa8923acfb1f1e6da41f4065b3301d87d0cf769bec4a8c094b97980b5", true},
	}
	for _, vector := range vectors {
		t.Run(vector.name, func(t *testing.T) {
			nonce := "modern-vector-nonce"
			meta := map[string]any{
				"runtime": vector.runtime,
				"transport": "HTTP",
				"encoding": "json",
				"version": "1.1.0",
			}
			if vector.metaNonce {
				meta["nonce"] = nonce
			}
			wire := canonicalWireEnvelope{
				Protocol: "soul-mesh/1",
				ContractVersion: "1.1.0",
				ID: "modern-vector-1",
				CorrelationID: "modern-correlation",
				Source: vector.source,
				Target: "N07",
				Kind: "request",
				Capability: "mesh.ping",
				Payload: peerGoldenPayload(),
				Timestamp: 1790000000000,
				Nonce: nonce,
				Meta: meta,
			}
			canonical, err := canonicalN01Bytes(wire, nonce)
			if err != nil {
				t.Fatal(err)
			}
			mac := hmac.New(sha256.New, []byte(peerGoldenSecret))
			_, _ = mac.Write(canonical)
			got := hex.EncodeToString(mac.Sum(nil))
			if got != vector.expected {
				t.Fatalf("Go canonical HMAC mismatch: got %s, want %s; canonical=%s", got, vector.expected, canonical)
			}
		})
	}
}

func TestLegacyMeshEnvelopeMatchesN01GoGoldenVector(t *testing.T) {
	ttl := int64(7)
	envelope := protocol.MeshEnvelope{
		Version: "1.0",
		ContractVersion: "1.1.0",
		MessageID: "vector-1",
		Source: "N01",
		Target: "N07",
		Timestamp: 1790000000000,
		Nonce: "vector-nonce",
		CorrelationID: "vector-correlation",
		Type: "TASK",
		TTL: &ttl,
		Payload: peerGoldenPayload(),
		Operation: "mesh.execute@1.0.0",
		Metadata: map[string]string{"traceparent": "00-vector"},
	}
	if err := protocol.SignHMAC(&envelope, peerGoldenSecret); err != nil {
		t.Fatal(err)
	}
	const expected = "50cfe370a6f19d03bcd70d06d85b7d6a1efeb9dac692f07075c851e80237fb41"
	if envelope.HMAC != expected {
		t.Fatalf("legacy Go HMAC mismatch: got %s, want %s", envelope.HMAC, expected)
	}
}

func TestLegacyN07ResponsesMatchPeerGoGoldenVectors(t *testing.T) {
	vectors := []struct {
		target, expected string
	}{
		{"N01", "fe32fed7613fbb6a2b14257d86e2d393c436c1e60e1397de94ffab45483db46f"},
		{"N02", "c4c6be1b01f70925c94398eaf57fbe895cef476b9676a4134fa85f3ef1590d23"},
		{"N03", "f7ef15115ca97c0d41b19079a20a3d9cb0fe1be2d576b5b89e54ac0d0f41684e"},
		{"N04", "5707129adddb6dc2a873e589158374a032688a765cbc4e105d9f7e8182bc1dbb"},
		{"N05", "c0412e803c71acbbf9ea307565bb54d27f1abc78e9ffd671c0060be85fbfeb54"},
		{"N06", "e1d4b6d9996f36622ab42e1db215cdbea4cad91a2e52b83f4e78c28c0fbacc52"},
	}
	for _, vector := range vectors {
		t.Run(vector.target, func(t *testing.T) {
			envelope := protocol.MeshEnvelope{
				Version: "1.0",
				ContractVersion: "1.1.0",
				MessageID: "legacy-vector-response",
				Source: "N07",
				Target: vector.target,
				Timestamp: 1790000000000,
				Nonce: "legacy-vector-nonce",
				CorrelationID: "modern-correlation",
				Type: "TASK_RESULT",
				Payload: map[string]any{
					"capability": "mesh.ping",
					"payload": peerGoldenPayload(),
				},
			}
			if err := protocol.SignHMAC(&envelope, peerGoldenSecret); err != nil {
				t.Fatal(err)
			}
			if envelope.HMAC != vector.expected {
				t.Fatalf("legacy response HMAC mismatch: got %s, want %s", envelope.HMAC, vector.expected)
			}
		})
	}
}
