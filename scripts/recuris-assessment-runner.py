#!/usr/bin/env python3
"""Read-only adapter for the existing GRCE SOUL28 recurs participant.

Executes the exact pinned Recuris statistical gate. Never modifies memory,
weights, rules, source, state authority or external services. The caller
receives a PROJECTED assessment, not SARA approval or a runtime promotion.
"""
import base64
import dataclasses
import hashlib
import json
import math
import os
from pathlib import Path
import re
import subprocess
import sys
import types

SOURCE = "Gen-Verse/Recuris"
REVISION = "7d3745ab787b1206ccd981cb1511100476097266"
GATE_PATH = "src/recuris/metaagent/gates.py"
GATE_BLOB = "eba16d24d753a524adac3758758ce7f6efe642cb"
CONTRACT = "soul.recuris.assessment/1"
MAX_BYTES = 1 << 20
MAX_CASES = 500
MAX_TRIALS = 20
SHA40 = re.compile(r"^[0-9a-f]{40}$")
SHA64 = re.compile(r"^[0-9a-f]{64}$")

def unique_object(items):
    out = {}
    for k, v in items:
        if k in out:
            raise ValueError("DUPLICATE_JSON_KEY")
        out[k] = v
    return out

def parse(raw):
    def invalid(_):
        raise ValueError("NON_FINITE_JSON")
    return json.loads(raw, object_pairs_hook=unique_object, parse_constant=invalid)

def canonical(obj):
    return json.dumps(obj, ensure_ascii=False, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()

def sha256(raw):
    return hashlib.sha256(raw).hexdigest()

def state_hash(state, payload, epistemic):
    return sha256(b"\x00".join([epistemic.encode(), payload, state["ParentHash"].encode(), state["InputHash"].encode()]))

def context_hash(context):
    parts = [context["CycleID"], context["ParentHash"]]
    values = context.get("Values") or {}
    for key in sorted(values):
        parts.extend([key, values[key]])
    return sha256(b"\x00".join(p.encode() for p in parts))

def load_verified_gate():
    root_setting = os.environ.get("SOUL_RECURIS_SOURCE_ROOT", "").strip()
    if not root_setting:
        raise ValueError("RECURIS_SOURCE_ROOT_REQUIRED")
    root = Path(root_setting).resolve(strict=True)
    result = subprocess.run(["git", "-C", str(root), "rev-parse", "HEAD"], check=True,
                            capture_output=True, text=True, timeout=8)
    if result.stdout.strip() != REVISION:
        raise ValueError("RECURIS_CHECKOUT_REVISION_MISMATCH")
    file = (root / GATE_PATH).resolve(strict=True)
    if not file.is_relative_to(root):
        raise ValueError("RECURIS_SOURCE_PATH_ESCAPE")
    body = file.read_bytes()
    blob = hashlib.sha1(b"blob " + str(len(body)).encode() + b"\x00" + body).hexdigest()
    if blob != GATE_BLOB:
        raise ValueError("RECURIS_GATE_BLOB_MISMATCH")
    # Execute only the reviewed byte sequence already hashed, not a path that
    # could be swapped after validation. The pinned module imports stdlib only.
    name = "_soul_recuris_verified_gate"
    module = types.ModuleType(name)
    module.__file__ = str(file)
    sys.modules[name] = module
    exec(compile(body, str(file), "exec"), module.__dict__)
    return module.held_out_paired_gate

def require_text(value, code, limit=300):
    if not isinstance(value, str) or not value.strip() or len(value) > limit:
        raise ValueError(code)
    return value

def validate_evaluation(e):
    if not isinstance(e, dict):
        raise ValueError("RECURIS_EVALUATION_REQUIRED")
    require_text(e.get("evaluation_id"), "EVALUATION_ID_REQUIRED")
    require_text(e.get("failure_id"), "FAILURE_ID_REQUIRED")
    if e.get("scope") not in ("DEVELOPMENT_REGRESSION", "HELD_OUT_DECLARED"):
        raise ValueError("EVALUATION_SCOPE_INVALID")
    for field in ("baseline_commit", "candidate_commit"):
        if not isinstance(e.get(field), str) or not SHA40.fullmatch(e[field]):
            raise ValueError("SOURCE_COMMIT_INVALID")
    for field in ("baseline_evidence_sha256", "candidate_evidence_sha256"):
        if not isinstance(e.get(field), str) or not SHA64.fullmatch(e[field]):
            raise ValueError("EVIDENCE_REFERENCE_INVALID")
    base, cand = e.get("baseline"), e.get("candidate")
    if not isinstance(base, dict) or not isinstance(cand, dict) or not 2 <= len(base) <= MAX_CASES:
        raise ValueError("PAIRED_CASESET_INVALID")
    # The upstream gate evaluates the intersection. SOUL requires exact
    # coverage: missing unfavorable cases cannot silently improve a verdict.
    if set(base) != set(cand):
        raise ValueError("PAIR_COVERAGE_MISMATCH")
    for key in base:
        require_text(key, "CASE_ID_INVALID", 512)
        left, right = base[key], cand[key]
        if not isinstance(left, list) or not isinstance(right, list) or not 1 <= len(left) == len(right) <= MAX_TRIALS:
            raise ValueError("TRIAL_COVERAGE_MISMATCH")
        for score in left + right:
            if type(score) not in (int, float) or not math.isfinite(score) or not 0 <= score <= 1:
                raise ValueError("SCORE_INVALID")
    for field in ("unpaired_candidate_only", "unpaired_baseline_only"):
        values = e.get(field, [])
        if not isinstance(values, list) or len(values) > MAX_CASES or len(set(values)) != len(values):
            raise ValueError("UNPAIRED_DISCLOSURE_INVALID")
        for key in values:
            require_text(key, "UNPAIRED_ID_INVALID", 512)
            if key in base:
                raise ValueError("PAIRED_UNPAIRED_CONTRADICTION")
    # Independently declared hold-out comparisons must not omit cases.
    if e["scope"] == "HELD_OUT_DECLARED" and (e.get("unpaired_candidate_only") or e.get("unpaired_baseline_only")):
        raise ValueError("HOLDOUT_INCOMPLETE")
    return base,cand

def assess(e, gate):
    base,cand=validate_evaluation(e)
    verdict=dataclasses.asdict(gate(base,cand,reg_cap=0,seed=0,n_boot=3000))
    return {
        "contract_id": CONTRACT, "source_revision": REVISION, "source_gate_blob": GATE_BLOB,
        "gate_executed": True, "evaluation_id": e["evaluation_id"], "failure_id": e["failure_id"],
        "scope": e["scope"], "paired_cases": len(base), "evaluation_sha256": sha256(canonical(e)),
        "baseline_commit": e["baseline_commit"], "candidate_commit": e["candidate_commit"],
        "baseline_evidence_sha256": e["baseline_evidence_sha256"], "candidate_evidence_sha256": e["candidate_evidence_sha256"],
        "unpaired_candidate_only": e.get("unpaired_candidate_only", []),
        "unpaired_baseline_only": e.get("unpaired_baseline_only", []),
        "verdict": verdict, "evidence_status": "DECLARED_REFERENCES_NOT_INDEPENDENTLY_ATTESTED",
        "disposition": "DEVELOPMENT_ONLY" if e["scope"]=="DEVELOPMENT_REGRESSION" else "INDEPENDENT_REVIEW_REQUIRED",
        "promotion_allowed": False, "memory_mutated": False, "neural_mutated": False, "rule_mutated": False,
        "owner": "N06", "coordination": "N07", "independent_governance": "SARA",
    }

def run(request):
    if request.get("Operation")!="grce.ingest" or request.get("ParticipantID")!="recurs" or request.get("Source")!=SOURCE or request.get("Revision")!=REVISION:
        raise ValueError("RECURIS_REQUEST_IDENTITY_MISMATCH")
    state=request["StateContract"]
    original=base64.b64decode(request["State"],validate=True)
    if original!=base64.b64decode(state["Payload"],validate=True):
        raise ValueError("STATE_PAYLOAD_MISMATCH")
    source_hash=state_hash(state,original,state["Epistemic"])
    if source_hash!=state["OutputHash"]:
        raise ValueError("STATE_HASH_MISMATCH")
    payload=parse(original)
    if not isinstance(payload,dict) or "recuris_assessment" in payload:
        raise ValueError("PRESERVE_PRIOR_ASSESSMENT")
    e=payload.get("recuris_evaluation")
    # Validate before invoking any upstream code.
    validate_evaluation(e)
    assessment=assess(e,load_verified_gate())
    output=dict(payload)
    output["recuris_assessment"]=assessment
    raw=canonical(output)
    status="PROJECTED"
    context=request["Context"]
    ev={
        "ID":"recuris-assessment:"+assessment["evaluation_sha256"],
        "FailureID":assessment["failure_id"],
        "ContextHash":context_hash(context),
        "Source":"recurs",
        "Detail":canonical(assessment).decode(),
    }
    ev["Hash"]=sha256("|".join([ev["ID"],ev["FailureID"],ev["ContextHash"],ev["Source"],ev["Detail"]]).encode())
    return {
        "StateB64":base64.b64encode(raw).decode(),
        "Provenance":{"ParentHash":source_hash,"InputHash":source_hash,"OutputHash":state_hash(state,raw,status),
                      "SequenceIndex":state["SequenceIndex"]+1,"Chain":[source_hash,assessment["evaluation_sha256"],GATE_BLOB]},
        "Evidence":ev,"Status":status,"Source":SOURCE,"Revision":REVISION,
    }

def main():
    try:
        raw=sys.stdin.buffer.read(MAX_BYTES+1)
        if len(raw)>MAX_BYTES:
            raise ValueError("RECURIS_INPUT_LIMIT")
        request=parse(raw)
        response=canonical(run(request))
        if len(response)>MAX_BYTES:
            raise ValueError("RECURIS_OUTPUT_LIMIT")
        sys.stdout.buffer.write(response+b"\n")
    except (ValueError,KeyError,TypeError,OSError,subprocess.SubprocessError) as exc:
        # Do not disclose request data or credentials. The legacy bridge fails
        # closed on nonzero command exit.
        print("RECURIS_ASSESSMENT_BLOCKED:"+type(exc).__name__,file=sys.stderr)
        raise SystemExit(2)

if __name__=="__main__":
    main()
