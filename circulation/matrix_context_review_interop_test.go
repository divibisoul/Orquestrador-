package circulation

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Fixed public test key from matrix_context_review_test.go. Never used by a live gateway.
func TestMatrixContextPythonRoundTrip(t *testing.T) {
	const request = `{"capability": "soul.event.deliver@1.0.0", "correlation": "matrix-01010101010101010101010101010101", "packet": {"body_b64": "eyJjb3JyZWxhdGlvbklkIjoibWF0cml4LTAxMDEwMTAxMDEwMTAxMDEwMTAxMDEwMTAxMDEwMTAxIiwiZGF0YSI6eyJraW5kIjoiY2Nyby5tYXRyaXgubGVhcm5pbmctY29udGV4dC5yZXZpZXdAMS4wLjAiLCJtYXRyaXhfaWRlbnRpdHkiOiJDQ1JPLTI3LVBPU0lUSU9OLVVOSUZJRUQtMDAxIiwibWF0cml4X2lkZW50aXR5X3Jldmlld19zaGEyNTYiOiJkZTk1Nzc4ZDQ3MGMwNDlkM2I5MjI0MGFlN2VjMzFiODc5M2M5ZjEzMmNmZTJlZjU5MjVhN2Q2MmE4ODMxZGJmIiwibWF0cml4X3Bvc2l0aW9uX3JlY2VpcHRfc2hhMjU2IjoiYzk1YmRjMjkxZGRlYWM5NzI2ODlkYjI3MjAzNWI1NGM2NDUxYzZiM2RjN2I4NTY4NGI5MmVkYTU5OWU2MWIwMSIsIm1hdHJpeF9zb3VyY2VfcGluIjoiMTQ2NjhhYjE0ZDJhYWUzODk3ZWJjMDViYzhhZWM2N2ZkZTYyYTQ4YiIsIm5leHRfY3ljbGVfaWQiOiJlYzM4M2E2ZWJmZjIzMTdmMzU2NWY3YmI0MDE5MWViMjViNDAxMTM3MmMxMjI0MTk4MjBjMjcwZWNiNzVkZTFiIiwicGFpcl9yZWYiOiI2YTc4ZWU5MjUzYzVhYjU5Zjg0MGIzNzI2ZmUxNjJhOWQyNmE5YTFiZDEyZGZjNWRhMTIwZmQzNGQ3ZTdiMzVhIiwicGFpcl9yZXBhaXJfcGxhbl9zaGEyNTYiOiJmNTM1ODkzMjEzNDJlNTc0ODY0ZjU0MmZiYzZhOTg0MTg1NTBkZWU5MGUxODkyNjVhY2JkODYzNjdmMThlOWVmIiwicHJpb3JfY3ljbGVfaWQiOiJjZGJiNDE4NGY5OTc0MTI3MjI1ZjhlYzEyZmYxZDdiMTg5MTE2OGE0MTM0MjVlZDFkZmJkYTQ2NDU5ZWNlYTU4IiwicHJpb3JfbG9jYWxfZnJ1aXRfaWQiOiJTQU5ESEktRlJVSVQ6ZTJhMzBiMTBjM2EzOGU4ZmM0NDUyNmEyM2Y4NzJmYjU3NjNiZmJlODNiOWM5YWRjOTEzN2M2ZmNjYjMxNWUwNyIsInByaW9yX21hbmlmZXN0X3Njb3BlIjoiQ09NUExFVEVfTE9DQUxfUkVDT1JEX05PVF9OQVRJVkVfT1JfQ0FVU0FMX1BBUkVOVCIsInByaW9yX3JlY29yZF9zaGEyNTYiOiI1Yjg5NmQ0ODk5M2NjMDM1ZTdmYTNiODEyZWM5YzMwNmIxMGFkNmMzYTRiNDBlNjcwMGJjMWY3MjkyYzM0ZGQ5IiwicHJpb3Jfc25hcHNob3Rfc2hhMjU2IjoiYTI2NjdiODk0ZDg4NDg0ZjFlZmE0ZTRlNDdlYTAyNTlkOGY4YTAyYTM5MzFhYjlhZTg1MmU5ZTE2ZWFmYzdiYSIsInJlcXVlc3RlZF9yZXZpZXdfa2luZCI6IkxFQVJOSU5HX1JFUEFJUl9BVURJVF9PTkxZIn0sImV2ZW50SWQiOiJyZXZpZXctZjUzNTg5MzIxMzQyZTU3NDg2NGY1NDJmYmM2YTk4NDE4NTUwZGVlOTBlMTg5MjY1YWNiZDg2MzY3ZjE4ZTllZi0wMTAxMDEwMTAxMDEwMTAxMDEwMTAxMDEwMTAxMDEwMSIsIm9yaWdpbiI6IkNDUk8iLCJ0YXJnZXQiOiJOMDciLCJ0eXBlIjoic291bC5vYnNlcnZhdGlvbiJ9", "origin": "CCRO", "originProof": "fb5601a613280be18cb48c3f5d026690c4d2a6a452ebea7adc8ca44234051ee3", "target": "N07"}}`
	var in struct {
		Packet      map[string]any
		Correlation string
		Capability  string
	}
	if err := json.Unmarshal([]byte(request), &in); err != nil {
		t.Fatal(err)
	}
	cb, err := NewMatrixContextReviewer("14668ab14d2aae3897ebc05bc8aec67fde62a48b", "de95778d470c049d3b92240ae7ec31b8793c9f132cfe2ef5925a7d62a8831dbf", actualMatrixReadback(t))
	if err != nil {
		t.Fatal(err)
	}
	r := NewOriginReceiverWithMatrixReview(ctxKey, "CCRO", time.Now, cb)
	defer r.Close()
	send := func() (map[string]any, error) {
		return r.Receive(context.Background(), in.Capability, in.Correlation, in.Packet)
	}
	out, err := send()
	if err != nil {
		t.Fatal(err)
	}
	rec, err := VerifyOwnerReceipt("CCRO", "N07", Event, in.Correlation, out, ctxKey)
	if err != nil {
		t.Fatal(err)
	}
	v := rec["matrix_context_review"].(map[string]any)
	if v["machine_before_sha256"] != v["machine_after_sha256"] || v["training_authorized"] != false || v["native_effect"] != "NOT_EXECUTED" {
		t.Fatal("review changed machine or granted authority")
	}
	if _, err = send(); err == nil || err.Error() != "CIRCULATION_DUPLICATE" {
		t.Fatal("duplicate not stopped", err)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CCRO_PRINT_PUBLIC_TEST_VECTOR") == "1" {
		t.Logf("CCRO_PUBLIC_RECEIPT=%s", raw)
	}
}
