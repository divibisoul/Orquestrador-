package rgo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

type TrinitySource interface {
	RGOTrinity(context.Context, map[string]any, string) (map[string]any, error)
}

type HortaStageSink interface {
	CallWithCorrelation(context.Context, string, string, map[string]any, string) (map[string]any, error)
}


func recordHortaStageFailure(stage map[string]any, status string, sinkErr error) map[string]any {
	out := map[string]any{
		"status": status,
		"stage":  stage,
	}
	if sinkErr != nil {
		out["error"] = sinkErr.Error()
	}
	for _, key := range []string{
		"cycle_id",
		"finding_id",
		"output_hash",
		"eru_snapshot_hash",
		"rgo_evidence_chain_hash",
	} {
		if value, ok := stage[key]; ok {
			out[key] = value
		}
	}
	return out
}

type hortaStageReceipt struct {
	Durable        bool
	StoredInMemory bool
	StorageScope   string
}

func inspectHortaStageReceipt(result map[string]any) hortaStageReceipt {
	payload, ok := result["payload"].(map[string]any)
	if !ok {
		payload = result
	}
	durable, _ := payload["durable"].(bool)
	storedInMemory, _ := payload["storedInMemory"].(bool)
	scope, _ := payload["storage_scope"].(string)
	return hortaStageReceipt{
		Durable:        durable,
		StoredInMemory: storedInMemory || scope == "PROCESS_LOCAL",
		StorageScope:   scope,
	}
}

// RegisterTrinityOperation composes SARA's RGO/Trinity runtime with the existing
// N07 peer transport to N01 HortaCore. N07 remains the routing authority.
func RegisterTrinityOperation(e *orchestrator.Engine, source TrinitySource, horta HortaStageSink) error {
	if e == nil {
		return errors.New("orchestrator engine is required")
	}
	if source == nil {
		return errors.New("RGO Trinity source is required")
	}
	return e.Register("rgo.trinity.process@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		raw := strings.TrimSpace(message.Metadata["rgo_envelope_json"])
		if raw == "" {
			return protocol.Result{}, errors.New("metadata.rgo_envelope_json is required")
		}
		var envelope map[string]any
		if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
			return protocol.Result{}, errors.New("invalid RGO envelope JSON")
		}
		out, err := source.RGOTrinity(ctx, envelope, message.CorrelationID)
		if err != nil {
			return protocol.Result{
				TraceID: message.TraceID, CorrelationID: message.CorrelationID,
				Source: "N07.rgo.trinity", Target: message.Source,
				Status: "error", Error: err.Error(),
			}, err
		}

		finalStatus, _ := out["final_status"].(string)
		trinityValidated := finalStatus == "VALIDATED"
		stages, stagesOK := out["stages"].([]any)
		hortaResults := make([]any, 0, len(stages))
		hortaReceipts := make([]any, 0, len(stages))
		hortaOK := horta != nil && stagesOK && len(stages) > 0
		allDurable := hortaOK
		allStoredInMemory := hortaOK

		for _, rawStage := range stages {
			stage, ok := rawStage.(map[string]any)
			if !ok {
				hortaOK = false
				allDurable = false
				allStoredInMemory = false
				hortaResults = append(hortaResults, map[string]any{"status": "invalid_stage"})
				hortaReceipts = append(hortaReceipts, map[string]any{"status": "INVALID_STAGE"})
				continue
			}
			if horta == nil {
				hortaOK = false
				allDurable = false
				allStoredInMemory = false
				failure := recordHortaStageFailure(stage, "BLOCKED_HORTA_SINK", nil)
				hortaResults = append(hortaResults, failure)
				hortaReceipts = append(hortaReceipts, failure)
				continue
			}
			result, sinkErr := horta.CallWithCorrelation(ctx, "N01", "rgo.hortacore.store", stage, message.CorrelationID)
			if sinkErr != nil {
				hortaOK = false
				allDurable = false
				allStoredInMemory = false
				failure := recordHortaStageFailure(stage, "BLOCKED_HORTA", sinkErr)
				hortaResults = append(hortaResults, failure)
				hortaReceipts = append(hortaReceipts, failure)
				continue
			}
			receipt := inspectHortaStageReceipt(result)
			if !receipt.Durable {
				allDurable = false
			}
			if !receipt.StoredInMemory {
				allStoredInMemory = false
			}
			hortaResults = append(hortaResults, result)
			hortaReceipts = append(hortaReceipts, map[string]any{
				"stage":            stage["stage"],
				"finding_id":       stage["finding_id"],
				"cycle_id":         stage["cycle_id"],
				"durable":          receipt.Durable,
				"stored_in_memory": receipt.StoredInMemory,
				"storage_scope":    receipt.StorageScope,
			})
		}

		storageScope := "UNCONFIRMED"
		if !hortaOK {
			storageScope = "PARTIAL"
		} else if allDurable {
			storageScope = "DURABLE"
		} else if allStoredInMemory {
			storageScope = "PROCESS_LOCAL"
		}
		out["hortacore_persisted"] = allDurable
		out["hortacore_durable"] = allDurable
		out["hortacore_stored_in_memory"] = hortaOK && allStoredInMemory
		out["hortacore_storage_scope"] = storageScope
		out["hortacore_transport_ok"] = hortaOK
		out["hortacore_results"] = hortaResults
		out["hortacore_receipts"] = hortaReceipts
		switch {
		case !trinityValidated:
			out["integration_status"] = "BLOCKED_TRINITY_NOT_VALIDATED"
		case !hortaOK:
			out["integration_status"] = "PARTIAL_BLOCKED_HORTA"
		case allDurable:
			out["integration_status"] = "VALIDATED_WITH_DURABLE_HORTA"
		case allStoredInMemory:
			out["integration_status"] = "VALIDATED_PROCESS_LOCAL_ONLY"
		default:
			out["integration_status"] = "VALIDATED_HORTA_DURABILITY_UNCONFIRMED"
		}

		rawOut, marshalErr := json.Marshal(out)
		if marshalErr != nil {
			return protocol.Result{
				TraceID: message.TraceID, CorrelationID: message.CorrelationID,
				Source: "N07.rgo.trinity", Target: message.Source,
				Status: "error", Error: "RGO_TRINITY_RESULT_SERIALIZATION_FAILED: " + marshalErr.Error(),
			}, marshalErr
		}
		status := "ok"
		if !trinityValidated || !hortaOK || !allDurable {
			status = "blocked"
		}
		return protocol.Result{
				TraceID: message.TraceID, CorrelationID: message.CorrelationID,
				Source: "N07.rgo.trinity", Target: message.Source,
				Status:   status,
				Metadata: map[string]string{"rgo_trinity_result_json": string(rawOut)},
			}, func() error {
				if !trinityValidated {
					return errors.New("RGO_TRINITY_NOT_VALIDATED")
				}
				if !hortaOK {
					return errors.New("RGO_TRINITY_HORTACORE_BLOCKED")
				}
				if !allDurable {
					return errors.New("RGO_TRINITY_HORTACORE_NOT_DURABLE")
				}
				return nil
			}()
	})
}
