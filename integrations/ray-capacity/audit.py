"""Execute exact pinned Ray bin packing functions on a bounded SOUL snapshot.
This is source-level native computation, not a Ray cluster or lease allocation.
"""
import ast
import copy
import hashlib
import json
import pathlib
import re
import sys
import types
from typing import Dict,List,Tuple

PIN="9b6495fc965c3a231417854bb8cfe8a8fdf0d305"
FILES={
 "python/ray/autoscaler/_private/resource_demand_scheduler.py":"0f4e59bf32ec7a67fa800367f17b7d4b8f48c4f2b30210f910207e0a2bff5c27",
 "src/ray/common/constants.h":"341b6561b69840d2af585fea29b013b9af69eaa2093e797b52559de6ddd768e2",
 "python/ray/includes/common.pxi":"788711b0213df0403d982179af32def7416fbe6755b4105c0be06d51864b2e61"
}
SCOPE="OBSERVED_N07_GO_PARALLELISM_AND_EXCLUSIVE_ACCELERATOR_AVAILABILITY_NOT_ALLOCATION"

def native(root):
    content={}
    for rel,sha in FILES.items():
        p=pathlib.Path(root)/rel
        if not p.is_file() or p.stat().st_size>1024*1024:raise ValueError("RAY_SOURCE_UNVERIFIED")
        raw=p.read_bytes()
        if hashlib.sha256(raw).hexdigest()!=sha:raise ValueError("RAY_SOURCE_UNVERIFIED")
        content[rel]=raw.decode()
    scheduler,constants,cython=content.values()
    prefix=re.search(r'constexpr char kImplicitResourcePrefix\[\] = "([^"]+)";',constants)
    if not prefix or "IMPLICIT_RESOURCE_PREFIX = kImplicitResourcePrefix.decode()" not in cython:raise ValueError("RAY_PREFIX_UNVERIFIED")
    # The selected unchanged native functions use only the C++ constant exposed
    # through Cython; no Ray runtime module is impersonated or initialized.
    # AST extraction avoids executing unrelated package initialization.
    tree=ast.parse(scheduler)
    names={"get_bin_pack_residual","_fits","_inplace_subtract"}
    selected=[node for node in tree.body if isinstance(node,ast.FunctionDef) and node.name in names]
    if {x.name for x in selected}!=names:raise ValueError("RAY_NATIVE_FUNCTION_UNVERIFIED")
    namespace={"copy":copy,"List":List,"Tuple":Tuple,"ResourceDict":Dict[str,float],
      "ray":types.SimpleNamespace(_raylet=types.SimpleNamespace(IMPLICIT_RESOURCE_PREFIX=prefix.group(1)))}
    exec(compile(ast.Module(body=selected,type_ignores=[]),"<verified Ray native source>","exec"),namespace)
    return namespace["get_bin_pack_residual"]

def audit(root,snapshot,demands):
    if not isinstance(snapshot,dict) or set(snapshot)!={"cpu_parallelism","accelerator_free"}:raise ValueError("RAY_SNAPSHOT_INVALID")
    cpu=snapshot["cpu_parallelism"];gpu=snapshot["accelerator_free"]
    if type(cpu) is not int or not 0<=cpu<=4096 or type(gpu) is not int or not 0<=gpu<=64:raise ValueError("RAY_SNAPSHOT_BOUND")
    if not isinstance(demands,list) or not 1<=len(demands)<=64:raise ValueError("RAY_DEMAND_BOUND")
    vectors=[]
    for d in demands:
        if not isinstance(d,dict) or set(d)!={"kind","units"}:raise ValueError("RAY_DEMAND_INVALID")
        kind=d["kind"];units=d["units"]
        if kind not in ("CPU_PARALLELISM","ACCELERATOR_LEASE") or type(units) is not int or not 1<=units<=(4096 if kind=="CPU_PARALLELISM" else 1):raise ValueError("RAY_DEMAND_INVALID")
        vectors.append({kind:units})
    resources=[{"CPU_PARALLELISM":cpu}]+[{"ACCELERATOR_LEASE":1} for _ in range(gpu)]
    residual,remaining=native(root)(resources,vectors)
    return {"source_pin":PIN,"source_sha256":FILES,"native_engine":"Ray.get_bin_pack_residual","scope":SCOPE,
      "snapshot":snapshot,"demands":demands,"residual":residual,"remaining_capacity":remaining,
      "resource_allocated":False,"scheduler_policy_changed":False}

if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(65537)
        if len(raw)>65536:raise ValueError("RAY_INPUT_BOUND")
        data=json.loads(raw)
        result=audit(sys.argv[1],data["snapshot"],data["demands"])
        print(json.dumps(result,allow_nan=False,separators=(",",":")))
    except (ValueError,KeyError,TypeError,OSError):
        print(json.dumps({"status":"RAY_NATIVE_UNCONFIRMED","source_pin":PIN}))
        sys.exit(1)
