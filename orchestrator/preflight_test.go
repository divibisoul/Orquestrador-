package orchestrator

import (
	"context"
	"errors"
	"testing"

	"github.com/divibisoul/Orquestrador-/protocol"
)

func TestSubmitPreflightEnrichesMessageBeforeHandler(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	if err := e.SetSubmitPreflight(func(_ context.Context, message *protocol.Message) error {
		if message.Metadata == nil {
			message.Metadata = make(map[string]string)
		}
		message.Metadata["continuity_preflight_state"] = "RECOVERED"
		message.Metadata["continuity_recovery_json"] = `{"recovered_count":2}`
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := e.Register("test.continuity.preflight@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "RECOVERED" {
			t.Fatalf("handler ran without recovered continuity context: %#v", message.Metadata)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.preflight@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata["continuity_preflight_state"] != "RECOVERED" {
		t.Fatalf("preflight evidence missing from result: %#v", result.Metadata)
	}
	if result.Metadata["continuity_recovery_json"] != `{"recovered_count":2}` {
		t.Fatalf("recovered context not propagated: %#v", result.Metadata)
	}
}

func TestSubmitPreflightBlocksHandlerWhenRecoveryFails(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	handlerCalled := false
	if err := e.SetSubmitPreflight(func(context.Context, *protocol.Message) error {
		return errors.New("CONTINUITY_PREFLIGHT_FAILED")
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.blocked@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.blocked@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" {
		t.Fatalf("preflight failure must block execution: result=%+v err=%v", result, err)
	}
	if handlerCalled {
		t.Fatal("handler must not execute after continuity preflight failure")
	}
}


func TestSubmitPostflightPersistsCheckpointAfterHandler(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	handlerFinished := false
	if err := e.SetSubmitPostflight(func(_ context.Context, _ protocol.Message, result *protocol.Result, handlerErr error) error {
		if !handlerFinished || handlerErr != nil || result.Status != "ok" {
			t.Fatalf("postflight did not run after successful handler: finished=%v err=%v result=%+v", handlerFinished, handlerErr, result)
		}
		if result.Metadata == nil {
			result.Metadata = make(map[string]string)
		}
		result.Metadata["continuity_record_state"] = "RECORDED"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.postflight@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerFinished = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.postflight@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata["continuity_record_state"] != "RECORDED" {
		t.Fatalf("postflight checkpoint evidence missing: %#v", result.Metadata)
	}
}

func TestSubmitPostflightFailureMarksPartialWithoutClaimingCheckpoint(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	if err := e.SetSubmitPostflight(func(context.Context, protocol.Message, *protocol.Result, error) error {
		return errors.New("CONTINUITY_PERSISTENCE_FAILED")
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.postflight-failed@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.postflight-failed@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "partial" {
		t.Fatalf("postflight persistence failure must not be reported as full success: result=%+v err=%v", result, err)
	}
	if result.Metadata["continuity_record_state"] != "FAILED" {
		t.Fatalf("failed checkpoint state missing: %#v", result.Metadata)
	}
}
