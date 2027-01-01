"""Real loopback context review via existing CCRO logical transport, N01 and N07.

The checked-out SARA file is only a transport client; neither SARA runtime
nor a paid service participates. No native learning action is authorized.
"""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request

ccro,n01,sara,n07=map(lambda p:Path(p).resolve(),sys.argv[1:5])

def head(p):
    return subprocess.check_output(["git","rev-parse","HEAD"],cwd=p,text=True).strip()

assert head(ccro)=="c42be7e9ee609526b0b8f8f8213db21e47cfe15f"
assert head(n01)=="4fbfb05c5a5fa4d0b2d897f7c8427543683d1d62"
assert head(sara)=="3380ef3cc443c823c006e104ebdf0706923363ef"

def encode(v):
    return json.dumps(v,ensure_ascii=True,sort_keys=True,separators=(",",":"),allow_nan=False).encode()

def digest(v):
    return hashlib.sha256(encode(v)).hexdigest()

base={k:os.environ[k] for k in ("PATH","HOME","LANG","TMPDIR","GOCACHE","GOPATH") if k in os.environ}
base["PYTHONPATH"]=str(ccro/"src")
run=subprocess.run([sys.executable,"-m","pytest","tests/test_matrix_learning_pair_review.py","-k","test_actual_both_side_read_only_plan_not_operational_approval","-q","-s"],cwd=ccro,env={**base,"PYTHONDONTWRITEBYTECODE":"1"},capture_output=True,text=True,timeout=180,check=True)
rows=[]
for line in run.stdout.splitlines():
    try:j=json.loads(line)
    except ValueError:continue
    if isinstance(j,dict) and set(j)=={"repair_review_sha256","pair_repair_plan_sha256","learning_context_sha256","learning_context","native_effect_state"}:rows.append(j)
assert len(rows)==1
source=rows[0];context=source["learning_context"]
assert source["learning_context_sha256"]==digest(context) and source["pair_repair_plan_sha256"]==context["pair_repair_plan_sha256"] and source["native_effect_state"]=="LACUNA"
abs_run=subprocess.run([sys.executable,"-m","pytest","tests/test_matrix_learning_absorption.py","-q","-s"],cwd=ccro,env={**base,"PYTHONDONTWRITEBYTECODE":"1"},capture_output=True,text=True,timeout=180,check=True)
abs_rows=[]
for line in abs_run.stdout.splitlines():
    try:j=json.loads(line)
    except ValueError:continue
    if isinstance(j,dict) and set(j)=={"data","relation_plan","data_sha256","role_scope","training_authorized","canonical_promotion"}:abs_rows.append(j)
assert len(abs_rows)==1
absorption=abs_rows[0];abs_data=absorption["data"]
assert digest(abs_data)==absorption["data_sha256"] and digest(abs_data["source_context"])==abs_data["source_context_sha256"]
assert digest(absorption["relation_plan"])==abs_data["relation_plan_sha256"]
assert len(encode(abs_data))<=4096 and absorption["training_authorized"] is False
transport=sara/"src/sara/infra/logical_circulation_source.py"
raw_transport=transport.read_bytes()
assert hashlib.sha1(b"blob "+str(len(raw_transport)).encode()+b"\0"+raw_transport).hexdigest()=="85bdbb170be983452c2e1ae243a8b0d87683bd5a"
spec=importlib.util.spec_from_file_location("pinned_logical_client",transport)
mod=importlib.util.module_from_spec(spec);spec.loader.exec_module(mod)

def port():
    with socket.socket() as s:
        s.bind(("127.0.0.1",0))
        return s.getsockname()[1]

a,b=port(),port()
assert a!=b
mesh_key,logical_key,pair_key=[secrets.token_hex(32) for _ in range(3)]
common={**base,"SOUL_MESH_HMAC_SECRET":mesh_key,"SOUL_MESH_SECRET":mesh_key,"SOUL_N01_CIRCULATION_ENABLED":"true","SOUL_ORIGIN_CIRCULATION_V3_ENABLED":"true","NO_PROXY":"127.0.0.1"}
env1={**common,"SOUL_MESH_N01_HOST":"127.0.0.1","SOUL_MESH_N01_PORT":str(a),"SOUL_MESH_N07_URL":f"http://127.0.0.1:{b}","SOUL_LOGICAL_CCRO_GATEWAY_KEY":logical_key}
env7={**common,"N07_HTTP_ADDR":f"127.0.0.1:{b}","SOUL_CIRCULATION_CCRO_N07_KEY":pair_key,"SOUL_MATRIX_LEARNING_CONTEXT_REVIEW_ENABLED":"true","SOUL_MATRIX_CONTEXT_CCRO_PIN":context["matrix_source_pin"],"SOUL_MATRIX_CONTEXT_IDENTITY_REVIEW_SHA256":context["matrix_identity_review_sha256"]}
env7.update({"SOUL_MATRIX_FOUNDATIONAL_ORDER_REVIEW_ENABLED":"true","SOUL_MATRIX_FOUNDATIONAL_ORDER_SHA256":abs_data["order_sha256"],"SOUL_MATRIX_ABSORPTION_SOURCE_SHA256":abs_data["source_context_sha256"],"SOUL_MATRIX_ABSORPTION_PLAN_SHA256":abs_data["relation_plan_sha256"]})
def wait(url,p):
    for _ in range(80):
        assert p.poll() is None,"process exited"
        try:
            with urllib.request.urlopen(url,timeout=1) as r:return json.load(r)
        except Exception:time.sleep(.25)
    raise TimeoutError(url)

def clean_log(path):
    data=path.read_text(errors="replace")[-5000:]
    for key in (mesh_key,logical_key,pair_key):data=data.replace(key,"[REDACTED]")
    return data

for key in list(os.environ):
    if key.lower() in ("http_proxy","https_proxy","all_proxy"):os.environ.pop(key,None)
os.environ["NO_PROXY"]="127.0.0.1"
with tempfile.TemporaryDirectory() as td:
    temp=Path(td);binary=temp/"n07"
    subprocess.run(["go","build","-trimpath","-o",str(binary),"./cmd/nexus"],cwd=n07,env={**base,"GOTOOLCHAIN":"local","GOPROXY":"off"},timeout=240,check=True)
    procs=[]
    with (temp/"n07.log").open("wb") as log7,(temp/"n01.log").open("wb") as log1:
        try:
            p7=subprocess.Popen([str(binary)],cwd=n07,env=env7,stdout=log7,stderr=subprocess.STDOUT);procs.append(p7)
            before=wait(f"http://127.0.0.1:{b}/health",p7)
            p1=subprocess.Popen(["node","--experimental-transform-types","--loader","./scripts/n01-ts-extension-loader.mjs","scripts/soul-mesh-server.mjs"],cwd=n01,env=env1,stdout=log1,stderr=subprocess.STDOUT);procs.append(p1)
            wait(f"http://127.0.0.1:{a}/mesh/health",p1)
            os.environ["SOUL_CIRCULATION_CCRO_N07_KEY"]=pair_key
            # Preserve the original proof after the existing client verifies both signatures.
            import base64
            sys.path[:0] = [str(ccro/"src"), str(ccro/"tests")]
            from ccro_cycle.matrix_learning_return import prepare_review, register_return, reopen, withdraw, describe_observed_return_attributes
            from test_matrix_learning_pair_review import MatrixLearningPairTests as Pair
            class Capture(mod.LogicalGatewayClient):
                def _request(self, target, capability, correlation, payload):
                    if correlation == expected["correlation"]:
                        assert payload == expected["packet"]
                    response = super()._request(target, capability, correlation, payload)
                    self.original_reply = response
                    return response

            Pair.setUpClass()
            case = Pair()
            inputs = dict(fact_refs=case.refs, continuation_receipt=case.prior,
                          prior_fruit_id=case.fruit_id, expected_recorded_snapshot_sha256=case.snapshot,
                          request=case.proposal(), key=pair_key.encode(), nonce=secrets.token_hex(16))
            expected = prepare_review(case.state, **inputs)
            p = json.loads(base64.b64decode(expected["packet"]["body_b64"], validate=True))
            assert p["data"] == context
            client=Capture("CCRO",f"http://127.0.0.1:{a}",logical_key)
            bodyhash=hashlib.sha256(mod.encode(p)).hexdigest()
            result=client.dispatch(mod.EVENT,p);receipt=result["evidence"];review=receipt["matrix_context_review"]
            assert result["state"]=="CONSUMED" and receipt["eventId"]==p["eventId"] and receipt["bodySha256"]==bodyhash
            assert review["context"]==context and review["request_body_sha256"]==bodyhash and review["event_id"]==p["eventId"] and review["correlation_id"]==p["correlationId"]
            assert review["receipt_sha256"]==digest({k:v for k,v in review.items() if k!="receipt_sha256"})
            assert review["status"]=="SOURCE_ATTESTED_CONTEXT_REVIEWED" and review["native_effect"]=="NOT_EXECUTED" and review["training_authorized"] is False and review["canonical_promotion"] is False and review["causal_generation_verified"] is False
            assert review["machine_before_sha256"]==review["machine_after_sha256"] and review["learning_steps_before"]==review["learning_steps_after"]
            original_reply = client.original_reply
            try:client.dispatch(mod.EVENT,p)
            except RuntimeError as ex:assert "409:CIRCULATION_DUPLICATE" in str(ex),str(ex)
            else:raise AssertionError("duplicate accepted")
            wrong=json.loads(encode({**p,"eventId":"matrix-bad-"+secrets.token_hex(8),"correlationId":"pair-bad-"+secrets.token_hex(8),"data":{**context,"pair_ref":"0"*64}}))
            try:client.dispatch(mod.EVENT,wrong)
            except RuntimeError as ex:assert "502:MATRIX_CONTEXT_PAIR_INVALID" in str(ex),str(ex)  # N01 maps nonstandard owner rejection to 502 while retaining signed code
            else:raise AssertionError("wrong pair accepted")
            observed = register_return(case.state, outer=original_reply, **inputs)
            proof_path = temp/"owner-state.json"
            proof_path.write_bytes(encode(observed))
            restored = json.loads(proof_path.read_bytes())
            record = reopen(restored, **inputs)
            assert record["hash_factual_imutavel"] == digest(receipt)
            assert restored["facts"][:-2] == case.state["facts"]
            assert record["herdada"] is False and record["training_authorized"] is False
            projection = describe_observed_return_attributes(restored, **inputs)
            assert projection["source_record_id"] == record["id"]
            assert projection["source_record_sha256"] == restored["facts"][-1]["sha256"]
            assert projection["projection_sha256"] == digest({k:v for k,v in projection.items() if k!="projection_sha256"})
            assert len(projection["observed_attributes"]) == 3
            assert len(projection["planned_phase_fplr_bindings"]) == 3 and len(projection["planned_direction_fplr_bindings"]) == 2
            assert projection["canonical_attributes_added"] is False and projection["training_authorized"] is False
            assert projection["joint_native_effect"] == "NOT_EXECUTED"
            assert "consumerProof" not in json.dumps(projection)
            assert pair_key not in json.dumps(projection)
            print(json.dumps({"scope":"MATRIX_OBSERVED_ATTRIBUTE_PROJECTION","projection":projection},sort_keys=True,ensure_ascii=True))
            from ccro_cycle.matrix_ancestral_attributes import inherit_pair_attributes, verify_pair_attributes
            inherited = inherit_pair_attributes(restored, n07_root=n07, **inputs)
            ancestry_file = temp / "matrix-machine-ancestry.json"
            ancestry_file.write_bytes(encode(inherited))
            checked = verify_pair_attributes(restored, json.loads(ancestry_file.read_bytes()),
                                             n07_root=n07, **inputs)
            sources = checked["source_registration"]["proofs"]
            assert set(sources) == {"neural.Network", "SOUL.SuperAGIFabric"}
            assert checked["correlation_id"] == p["correlationId"]
            assert checked["prior_projection_sha256"] == projection["projection_sha256"]
            assert checked["neural_steps"] == [review["learning_steps_before"], review["learning_steps_after"]]
            assert len(checked["subjects"]) == 2
            assert not checked["herdada"] and not checked["training_authorized"]
            for subject in checked["subjects"]:
                assert {r["from"] for r in subject["inherited"]} == set(sources)
                for ref in subject["inherited"]:
                    assert ref["fruit_id"] == sources[ref["from"]]["fruit_id"]
                    assert set(ref["fplr_refs"]) == set("FPLR")
                    assert ref["to"] == subject["identity"]
            print(json.dumps({"scope": "PAIRED_OPERATIONAL_SOURCE_INHERITANCE",
                              "sources": sources, "subjects": checked["subjects"],
                              "inheritance_sha256": checked["inheritance_sha256"],
                              "prior_projection_sha256": projection["projection_sha256"],
                              "reopened": True, "herdada": False}, sort_keys=True))
            from ccro_cycle.matrix_return_continuation import run_matrix_return_continuation
            continuation = run_matrix_return_continuation(restored, **inputs)
            assert continuation["executed_positions"] == [13,14,15]
            assert continuation["return_relation"]["source_observation_id"] == record["id"]
            assert continuation["return_relation"]["projection_sha256"] == projection["projection_sha256"]
            p13,p14,p15 = continuation["position_receipts"]
            assert p14["proof"]["redistilled_missing_fact_rejected"] and not p14["proof"]["raw_pruned"]
            assert p15["proof"]["finite_read_comparison"]["matched"] == len(restored["facts"])+1
            assert len(p15["proof"]["defective_candidate_mismatch"]["mismatches"]) == 1
            assert not continuation["native_manifestation_verified"] and not continuation["new_sandhi_registered"]
            assert pair_key not in json.dumps(continuation)
            print(json.dumps({"scope":"ACTUAL_RETURN_BOUND_MATRIX_CONTINUATION","continuation":continuation},sort_keys=True,ensure_ascii=True))
            from ccro_cycle.sandhi_birth import record_protected_cycle, apply_protected_cycle
            protected = record_protected_cycle(restored, n07_root=n07, **inputs)
            summary = protected["summary"]
            assert protected["state"]["facts"][:-4] == restored["facts"]
            assert summary["parent"] == context["prior_local_fruit_id"]
            assert summary["binding_count"] == 24 and not summary["herdada"]
            assert summary["trial"]["single_omissions_recovered"] == len(restored["facts"])
            assert summary["trial"]["mutant_policy_rejected"] and summary["trial"]["healthy_unchanged"]
            assert protected["positions"][0]["proof"]["previous_receipt_sha256"] == p15["position_receipt_sha256"]
            assert protected["positions"][1]["proof"]["inheritance_sha256"] == checked["inheritance_sha256"]
            protected_path = temp / "protected-cycle.json"
            protected_path.write_bytes(encode(protected["state"]))
            damaged = {f["id"]:f["sha256"] for f in restored["facts"]}
            omitted = restored["facts"][-2]["id"]
            assert damaged.pop(omitted) == record["hash_factual_imutavel"]
            repaired = apply_protected_cycle(json.loads(protected_path.read_bytes()), damaged,
                                             n07_root=n07, **inputs)
            assert repaired["status"] == "RECOVERED" and repaired["restored_ref"] == omitted
            assert repaired["index"][omitted] == digest(receipt)
            assert omitted not in damaged

            from ccro_cycle.matrix_third_local_cycle import record_third_local_cycle
            from ccro_cycle.mission_affinity import assess_affinity_view, load_affinity_view
            from ccro_cycle.matrix_next_cycle_review import (
                prepare_next_review, register_next_review, reopen_next_review)
            ids = assess_affinity_view(load_affinity_view())["source_ids"]
            chain = dict(inputs, n07_root=n07, source_ids=ids)
            saved = json.loads(protected_path.read_bytes())
            third = record_third_local_cycle(saved, **chain)
            final = third["summary"]
            assert final["parent"] == summary["fruit"] and final["grandparent"] == summary["parent"]
            assert final["local_positions"] == list(range(1,28))
            assert third["state"]["facts"][:-4] == saved["facts"]
            # Fresh nonce, same two poles. Bind this return to the exact third record.
            wire = dict(chain, wire_key=pair_key.encode(), wire_nonce=secrets.token_hex(16))
            expected = prepare_next_review(third["state"], **wire)
            following = json.loads(encode(expected["body"]))
            assert following["data"]["prior_record_sha256"] == final["record_sha256"]
            assert following["correlationId"] != p["correlationId"]
            follow_result = client.dispatch(mod.EVENT, following)
            assert follow_result["state"] == "CONSUMED"
            follow_review = follow_result["evidence"]["matrix_context_review"]
            assert follow_review["context"] == following["data"]
            returned = register_next_review(third["state"], outer=client.original_reply, **wire)
            assert returned["facts"][:-2] == third["state"]["facts"]
            next_path = temp / "next-cycle.json"
            next_path.write_bytes(encode(returned))
            opened = reopen_next_review(json.loads(next_path.read_bytes()), **wire)
            assert opened["reopened"] and opened["prior_fruit_id"] == final["fruit_id"]
            assert opened["owner_receipt_sha256"] == follow_review["receipt_sha256"]
            assert opened["learning_steps"] == checked["neural_steps"]
            assert not any(opened[k] for k in ("herdada","training_authorized","new_sandhi_registered"))
            # The new rule has to work on the new receipt, not just on its donor.
            import jsonschema
            from ccro_cycle.ro_ciclo_30 import promote, use_foundation, withdraw as withdraw_l1
            from ccro_cycle.matrix_cycles import snapshot_digest
            origin = snapshot_digest(returned)
            promotion = promote(returned, anchor=origin, **wire)
            entry = promotion["entry"]
            schema_v2 = json.loads((ccro/"schemas/ro-ciclo-30.v2.schema.json").read_bytes())
            jsonschema.validate(entry, schema_v2)
            matrix = entry["matriz_3x1"]
            assert len(matrix["matriz_1"]) == 18 and len(matrix["matriz_2"]) == 9
            assert matrix["matriz_3"]["coverage"]["cost"] == [27,21,15,9,6,3,0]
            assert matrix["registro_sandhi"]["8_promocao_fundamento_L1"] == entry["promovido_a_fundamento"]
            # Removing any state must invalidate a stored record, even if the totals remain.
            validator = jsonschema.Draft202012Validator(schema_v2)
            refused = 0
            for group in ("matriz_1","matriz_2"):
                for node in matrix[group]:
                    partial = json.loads(encode(entry))
                    del partial["matriz_3x1"][group][node]
                    assert not validator.is_valid(partial)
                    refused += 1
            assert refused == 27
            assert promotion["state"]["facts"][:-1] == returned["facts"]
            assert entry["review_id"] == opened["id"] and entry["hash_factual"] == origin
            assert entry["cycle"] == opened["new_cycle_id"]
            assert entry["source_rule_receipt"] == protected["positions"][1]["position_receipt_sha256"]
            assert [r["fruit_id"] for r in entry["degrau_jaco_e_retorno"]["descent"]] == [
                final["fruit_id"], final["parent"], final["grandparent"]]
            path_l1 = temp / "local-fundamental-return.json"
            path_l1.write_bytes(encode(promotion["state"]))
            persisted = json.loads(path_l1.read_bytes())
            view = {r["id"]:r["sha256"] for r in returned["facts"]}
            lost = returned["facts"][-2]["id"]
            assert view.pop(lost) == opened["raw_receipt_sha256"]
            recovery = use_foundation(persisted, view, anchor=promotion["anchor"], **wire)
            assert recovery["status"] == "RECOVERED" and lost not in view
            assert recovery["index"][lost] == opened["raw_receipt_sha256"]
            from ccro_cycle.matrix_initial_pilot import _canonical
            from ccro_cycle.matrix_cycles import make_fact
            from ccro_cycle.ro_ciclo_30 import SCHEMA as previous_version
            old = {k:v for k,v in entry.items() if k != "matriz_3x1"}
            old["schema"] = previous_version
            jsonschema.validate(old, json.loads((ccro/"schemas/ro-ciclo-30.schema.json").read_bytes()))
            legacy = json.loads(encode(returned))
            legacy["facts"].append(make_fact(old["promovido_a_fundamento"],_canonical(old),previous_version))
            assert use_foundation(legacy, view, anchor=snapshot_digest(legacy), **wire) == recovery
            print(json.dumps({"scope":"MATRIX_3X1_SIGNED_REPLAY","rejected_omissions":refused,
                              "legacy_same_recovery":True,"coverage":matrix["matriz_3"]["coverage"]}))
            off = withdraw_l1(persisted, anchor=promotion["anchor"], reason="loopback compensation")
            assert off["facts"][:-1] == persisted["facts"]
            try:
                use_foundation(off, view, anchor=snapshot_digest(off), **wire)
            except ValueError as exc:
                assert str(exc) == "RO30_INACTIVE"
            else:
                raise AssertionError("withdrawn L1 used")
            assert snapshot_digest(returned) == origin
            assert pair_key not in json.dumps(entry) and "consumerProof" not in json.dumps(entry)
            print(json.dumps({"scope":"RO30_SIGNED_LOCAL_FOUNDATION", "entry":entry,
                              "anchor":promotion["anchor"],"compensated":snapshot_digest(off),
                              "restored_receipt":recovery["index"][lost], "inactive_after_withdrawal":True,
                              "heads":[head(ccro),head(n01),head(n07),head(sara)]},sort_keys=True))
            print(json.dumps({"scope":"PROTECTED_MATRIX_LIVE_RETURN", "ccro":head(ccro),
                              "n07":head(n07), "local_positions":final["local_positions"],
                              "source_count":len(ids), "recovered_owner_digest":digest(receipt),
                              "bindings":summary["binding_count"], "trial":summary["trial"],
                              "lineage":[final["grandparent"],final["parent"],final["fruit_id"]],
                              "record_hashes":[summary["record_sha256"],final["record_sha256"]],
                              "next_review":opened}, sort_keys=True))
            retired = withdraw(restored, reason="isolated CI compensation", **inputs)
            assert retired["facts"][:-1] == restored["facts"]
            try:
                reopen(retired, **inputs)
            except ValueError as exc:
                assert str(exc) == "RETURN_MISSING_OR_WITHDRAWN"
            else:
                raise AssertionError("withdrawn review accepted")
            try:
                describe_observed_return_attributes(retired, **inputs)
            except ValueError:
                pass
            else:
                raise AssertionError("withdrawn attributes accepted")
            print(json.dumps({"scope":"MATRIX_VERIFIED_RETURN_REOPEN_WITHDRAW",
                              "owner_fact_sha256":record["hash_factual_imutavel"],
                              "review_id":record["id"],"prefix_preserved":True,
                              "reopened":True,"withdrawal_enforced":True,"sara_persisted":False}))
            def order_event(data):
                nonce=secrets.token_hex(16)
                # LogicalGatewayClient preserves insertion order; canonicalize the
                # complete envelope before its existing HMAC signing step.
                return json.loads(encode({"origin":"CCRO","target":"N07","type":"soul.observation","eventId":"order-review-"+nonce,
                        "correlationId":"order-"+nonce,"data":data}))
            from ccro_cycle.matrix_absorption_return import (prepare_absorption_packet,
                register_absorption_review_fruit,reopen_absorption_review_fruit)
            from ccro_cycle.matrix_cycles import make_fact
            from ccro_cycle.matrix_initial_pilot import _canonical
            from ccro_cycle.genealogy_graph import load_genealogy_graph
            from ccro_cycle.matrix_learning_ancestry import record_ancestral_source_pilots
            anchor=next(r for r in load_genealogy_graph()["nodes"] if r["id"]=="DF-F04")
            origin_state={"facts":[make_fact("ancestral-source-anchor",_canonical(anchor),"HISTORICAL_SOURCE_RECORD")],
                          "interpretations":[],"links":[],"cursor":{"position":1,"step_id":"discipline-source-local","offset":0}}
            source_state=record_ancestral_source_pilots(origin_state)["state"]
            first_nonce=secrets.token_hex(16)
            prepared=prepare_absorption_packet(origin_state,source_state,key=pair_key.encode(),nonce=first_nonce)
            order_packet=json.loads(encode(prepared["body"]))
            assert order_packet["data"]==abs_data
            result_order=client.dispatch(mod.EVENT,order_packet)
            order_receipt=result_order["evidence"]["matrix_context_review"]
            assert result_order["state"]=="CONSUMED" and order_receipt["status"]=="ROOT_ORDER_AND_SOURCE_CONTEXT_REVIEWED"
            assert order_receipt["request_body_sha256"]==digest(order_packet)
            assert order_receipt["receipt_sha256"]==digest({k:v for k,v in order_receipt.items() if k!="receipt_sha256"})
            assert order_receipt["root_pair_ref"]==abs_data["source"] and order_receipt["order_sha256"]==abs_data["order_sha256"]
            assert order_receipt["source_context_sha256"]==abs_data["source_context_sha256"]
            assert order_receipt["relation_plan_sha256"]==abs_data["relation_plan_sha256"]
            assert order_receipt["machine_before_sha256"]==order_receipt["machine_after_sha256"]
            assert order_receipt["learning_steps_before"]==order_receipt["learning_steps_after"]==0
            assert order_receipt["herdada"] is False and order_receipt["training_authorized"] is False
            order_outer=client.original_reply
            negative=[]
            negative_observations=[]
            bad_cases=[({**abs_data,"source":"SARA"},"MATRIX_ORDER_ROLE_INVALID"),
                       ({**abs_data,"machine_identity":"N07"},"MATRIX_ORDER_ROLE_INVALID"),
                       ({**abs_data,"source_context":{**abs_data["source_context"],"source_fruits":abs_data["source_context"]["source_fruits"][:1]}},"MATRIX_ABSORPTION_DUAL_REQUIRED")]
            for data,code in bad_cases:
                bad=order_event(data)
                try:client.dispatch(mod.EVENT,bad)
                except RuntimeError as ex:
                    assert "502:"+code in str(ex),str(ex)
                    negative.append(code)
                    negative_observations.append({"body":bad,"gateway_disposition":str(ex),
                        "scope":"SOURCE_VERIFIED_GATEWAY_DISPOSITION_OBSERVATION"})
                else:raise AssertionError("invalid root absorption accepted")
            print(json.dumps({"scope":"ACTUAL_FOUNDATIONAL_ABSORPTION_REVIEW","source_data":abs_data,
                              "relation_plan":absorption["relation_plan"],"native_owner_receipt":order_receipt,
                              "negative_cases":negative,"native_learning_effect":"NOT_EXECUTED",
                              "heads":{"CCRO":head(ccro),"N01":head(n01),"N07":head(n07)}},sort_keys=True,ensure_ascii=True))
            next_nonce=secrets.token_hex(16)
            next_prepared=prepare_absorption_packet(origin_state,source_state,key=pair_key.encode(),nonce=next_nonce)
            assert next_prepared["body"]["data"]==order_packet["data"]
            next_result=client.dispatch(mod.EVENT,json.loads(encode(next_prepared["body"])))
            assert next_result["state"]=="CONSUMED"
            root_fruit=register_absorption_review_fruit(source_state,origin_state,source_state,
                key=pair_key.encode(),nonce=first_nonce,outer=order_outer,negative_cases=negative_observations,
                after_nonce=next_nonce,after_outer=client.original_reply,evidence_scope="LIVE_LOCAL_EXECUTED_OWNER_REVIEW")
            root_path=temp/"root-pair-absorption-review.json"
            root_path.write_bytes(encode(root_fruit["state"]))
            summary=reopen_absorption_review_fruit(json.loads(root_path.read_bytes()),origin_state,source_state,
                key=pair_key.encode(),nonce=first_nonce,after_nonce=next_nonce,evidence_scope="LIVE_LOCAL_EXECUTED_OWNER_REVIEW")
            assert summary==root_fruit["summary"] and not summary["herdada"]
            assert pair_key not in json.dumps(summary) and "consumerProof" not in json.dumps(summary)
            print(json.dumps({"scope":"ACTUAL_ABSORPTION_REVIEW_FRUIT","summary":summary,
                "reopened":True,"heads":{"CCRO":head(ccro),"N01":head(n01),"N07":head(n07)}},sort_keys=True))
            after=wait(f"http://127.0.0.1:{b}/health",p7)
            assert before["neural"]["learning_steps"]==after["neural"]["learning_steps"]==review["learning_steps_after"]
            print(json.dumps({"scope":"ACTUAL_LOOPBACK_CCRO_N01_N07_CONTEXT_REVIEW_NO_TRAINING","heads":{"CCRO":head(ccro),"N01":head(n01),"SARA_transport_source_only":head(sara),"N07":head(n07)},"matrix_source":source,"authenticated_owner_receipt":receipt,"pair_replay_rejected":True,"wrong_pair_rejected":True,"learning_steps_before":before["neural"]["learning_steps"],"learning_steps_after":after["neural"]["learning_steps"],"native_effect":"NOT_EXECUTED","SARA_service_used":False},sort_keys=True,ensure_ascii=True))
        except Exception:
            log7.flush();log1.flush()
            print("N07 process diagnostics:",clean_log(temp/"n07.log"),file=sys.stderr)
            print("N01 process diagnostics:",clean_log(temp/"n01.log"),file=sys.stderr)
            raise
        finally:
            os.environ.pop("SOUL_CIRCULATION_CCRO_N07_KEY",None)
            for proc in reversed(procs):
                if proc.poll() is None:proc.terminate()
            for proc in reversed(procs):
                try:proc.wait(timeout=8)
                except subprocess.TimeoutExpired:proc.kill();proc.wait(timeout=3)
