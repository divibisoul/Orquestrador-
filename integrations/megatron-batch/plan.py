"""Pinned Megatron native calculator for read-only, lossless SOUL batch plans.
No model, GPU worker, distributed runtime, training, or execution is initialized.
"""
import hashlib
import json
import pathlib
import sys
import types
PIN="160561d12927b36b1429ac35f86793cb2ece0ec6"
SOURCE="megatron/core/num_microbatches_calculator.py"
SHA="a540540481321f233a23355bd5857854e3bfc86d36e69f611d1c7b66dd8d494f"
SCOPE="SINGLE_N07_LOGICAL_BATCH_PLANNING_NO_TRAINING_OR_ALLOCATION"

def plan(root,count,micro):
    if type(count) is not int or type(micro) is not int or not 1<=micro<=count<=64:
        raise ValueError("MEGATRON_BATCH_BOUND")
    path=pathlib.Path(root)/SOURCE
    if not path.is_file() or path.stat().st_size>1024*1024:
        raise ValueError("MEGATRON_SOURCE_UNVERIFIED")
    raw=path.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=SHA:raise ValueError("MEGATRON_SOURCE_UNVERIFIED")
    module=types.ModuleType("verified_megatron_microbatches")
    # Compile the verified bytes themselves, not a subsequently reopened path.
    exec(compile(raw,"<verified Megatron calculator>","exec"),module.__dict__)
    native=module.ConstantNumMicroBatchesCalculator(count,micro,1,True,0)
    full=native.get_current_running_global_batch_size();batches=native.get()
    if native.get_current_global_batch_size()!=count or native.get_micro_batch_size()!=micro or full!=batches*micro:
        raise ValueError("MEGATRON_NATIVE_INCONSISTENT")
    return {"source_pin":PIN,"source_sha256":SHA,"native_engine":"Megatron.ConstantNumMicroBatchesCalculator",
      "scope":SCOPE,"global_batch_size":count,"micro_batch_size":micro,"logical_replicas":1,
      "native_microbatches":batches,"running_batch_size":full,
      "complete_batch_indices":[list(range(i,i+micro)) for i in range(0,full,micro)],
      "deferred_indices":list(range(full,count)),"data_discarded":False,"compute_executed":False,"schedule_changed":False}

if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(4097)
        if len(raw)>4096:raise ValueError("MEGATRON_INPUT_BOUND")
        payload=json.loads(raw)
        if set(payload)!={"count","micro_batch_size"}:raise ValueError("MEGATRON_INPUT_INVALID")
        print(json.dumps(plan(sys.argv[1],payload["count"],payload["micro_batch_size"]),separators=(",",":")))
    except (ValueError,KeyError,TypeError,OSError,AssertionError):
        print(json.dumps({"status":"MEGATRON_NATIVE_UNCONFIRMED","source_pin":PIN}))
        sys.exit(1)
