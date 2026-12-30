//go:build natsreceipt

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/divibisoul/Orquestrador-/backend"
	"github.com/nats-io/nats.go"
)

// Test harness hosts real disposable NATS, SARA, and N07 processes.
func TestLiveVagusNATS(t *testing.T) {
	address := os.Getenv("SOUL_NATS_TEST_URL")
	n07 := os.Getenv("SOUL_NATS_TEST_N07")
	if address == "" || n07 == "" {
		t.Skip("requires explicitly provisioned disposable native services")
	}
	if nc, err := nats.Connect(address, nats.Timeout(time.Second), nats.NoReconnect()); err == nil {
		nc.Close()
		t.Fatal("unauthenticated NATS connection accepted")
	}
	nc, err := nats.Connect(address, nats.UserInfo("admin-local", "admin-disposable"), nats.NoReconnect())
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatal(err)
	}
	cfg := &nats.StreamConfig{Name: vagusReceiptStream, Subjects: []string{vagusReceiptSubject}, Storage: nats.FileStorage, MaxMsgs: 1, Discard: nats.DiscardNew, MaxBytes: 1 << 20, MaxAge: time.Hour, Duplicates: time.Minute}
	if _, err = js.AddStream(cfg); err != nil {
		t.Fatal(err)
	}
	invoke := func(level string) {
		body, _ := json.Marshal(map[string]any{"operation": "octacore.signal@1.0.0", "metadata": map[string]string{"signal": "throttle", "level": level}})
		req, _ := http.NewRequest("POST", n07+"/execute", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer local-nats-n07")
		client := http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("N07 operation rejected: %s", resp.Status)
		}
	}
	invoke("1")
	msg, err := js.GetMsg(vagusReceiptStream, 1)
	if err != nil {
		t.Fatal(err)
	}
	var receipt backend.VagusReceipt
	if err = json.Unmarshal(msg.Data, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.MessageID == "" || receipt.CorrelationID != "throttle-1" || receipt.Type != "signal.throttle" || receipt.Source != "G7" || receipt.Target != "scheduler" || receipt.SourceCommit != backend.NATSRecoveredCommit {
		t.Fatalf("wrong real receipt: %+v", receipt)
	}
	if bytes.Contains(msg.Data, []byte("payload")) {
		t.Fatal("payload leaked")
	}
	t.Logf("native N07 Octacore -> SARA Vagus -> native NATS file stream: sequence=1 receipt=%+v", receipt)
	sub, err := js.PullSubscribe(vagusReceiptSubject, "SOUL_AUDIT_TEST", nats.BindStream(vagusReceiptStream))
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := sub.Fetch(1, nats.MaxWait(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msgs[0].Data, msg.Data) {
		t.Fatal("consumer read different receipt")
	}
	if err = msgs[0].AckSync(); err != nil {
		t.Fatal(err)
	}
	t.Log("consumer received exact receipt and acknowledged")
	// Re-publishing the same receipt through the actual native sink must not add
	// a second broker record within the explicitly limited duplicate window.
	p := &backend.SARAProxy{BaseURL: "http://127.0.0.1:1", Token: "unused"}
	t.Setenv("N07_VAGUS_NATS_URL", address)
	t.Setenv("N07_VAGUS_NATS_USER", "n07-local")
	t.Setenv("N07_VAGUS_NATS_PASSWORD", "n07-disposable")
	closeFn, err := configureVagusReceiptTransport(p)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err = p.VagusReceiptObserver(ctx, receipt); err != nil {
		t.Fatal(err)
	}
	info, err := js.StreamInfo(vagusReceiptStream)
	if err != nil {
		t.Fatal(err)
	}
	if info.State.Msgs != 1 {
		t.Fatalf("duplicate broker record: %d", info.State.Msgs)
	}
	t.Log("same receipt replay excluded by actual JetStream deduplication (within configured window)")
	// A full bounded stream prevents a new receipt without repeating SARA.
	invoke("2")
	info, err = js.StreamInfo(vagusReceiptStream)
	if err != nil || info.State.Msgs != 1 {
		t.Fatalf("bounded stream not preserved: %v %v", info, err)
	}
	t.Log("N07 operation remains successful on full broker stream; check N07 unconfirmed receipt log")
}

// A separate process checks persistence after intentional broker restart.
func TestLiveVagusNATSRestart(t *testing.T) {
	address := os.Getenv("SOUL_NATS_TEST_RESTART_URL")
	if address == "" {
		t.Skip("requires restart of disposable file-backed NATS")
	}
	nc, err := nats.Connect(address, nats.UserInfo("admin-local", "admin-disposable"), nats.NoReconnect())
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		t.Fatal(err)
	}
	info, err := js.StreamInfo(vagusReceiptStream)
	if err != nil || info.State.Msgs != 1 {
		t.Fatalf("persistent source unavailable: %v %v", info, err)
	}
	msg, err := js.GetMsg(vagusReceiptStream, 1)
	if err != nil {
		t.Fatal(err)
	}
	var r backend.VagusReceipt
	if err = json.Unmarshal(msg.Data, &r); err != nil || r.CorrelationID != "throttle-1" || r.SourceCommit != backend.NATSRecoveredCommit {
		t.Fatalf("restart identity failed: %+v %v", r, err)
	}
	t.Logf("after native broker process restart, retained sequence 1: %+v", r)
}
