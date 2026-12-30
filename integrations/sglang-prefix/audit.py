"""Exact SGLang RadixKey prefix calculation for the caller's two keys.
No GPU, model runtime, KV cache access, persistence or route change.
"""
import ast
import hashlib
import json
import pathlib
import sys
from array import array
from typing import Optional,Tuple,Union,Iterator
PIN="65f759144d192671af5301568113e38686999871"
SOURCE="python/sglang/srt/mem_cache/radix_cache.py"
SHA="b0ca823c2b8a4358293a5aceae9c58f186aded862b06377a8438bfaa2a45d2a1"
SCOPE="CALLER_SUPPLIED_SAME_IDENTITY_TOKEN_PREFIX_NOT_KV_CACHE_HIT"

def native(root):
    p=pathlib.Path(root)/SOURCE
    if not p.is_file() or p.stat().st_size>1024*1024:raise ValueError("SGLANG_SOURCE_UNVERIFIED")
    raw=p.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=SHA:raise ValueError("SGLANG_SOURCE_UNVERIFIED")
    tree=ast.parse(raw)
    selected=[x for x in tree.body if isinstance(x,ast.ClassDef) and x.name=="RadixKey"]
    if len(selected)!=1:raise ValueError("SGLANG_NATIVE_UNVERIFIED")
    future=[x for x in tree.body if isinstance(x,ast.ImportFrom) and x.module=="__future__" and any(n.name=="annotations" for n in x.names)]
    if len(future)!=1:raise ValueError("SGLANG_NATIVE_UNVERIFIED")
    # The complete pinned native class is compiled unchanged with its own
    # postponed annotations. Only pure array prefix operations are called.
    env={"array":array,"Optional":Optional,"Tuple":Tuple,"Union":Union,"Iterator":Iterator}
    exec(compile(ast.Module(body=future+selected,type_ignores=[]),"<verified SGLang RadixKey>","exec"),env)
    return env["RadixKey"]

def validate(k):
    if not isinstance(k,dict) or set(k)!={"tokens","namespace","tokenizer","cache_salt"}:raise ValueError("SGLANG_KEY_INVALID")
    for name in ("namespace","tokenizer","cache_salt"):
        v=k[name]
        if not isinstance(v,str) or not v.strip() or len(v.encode())>128:raise ValueError("SGLANG_IDENTITY_INVALID")
    t=k["tokens"]
    if not isinstance(t,list) or not 1<=len(t)<=4096 or any(type(x) is not int or not 0<=x<=2147483647 for x in t):raise ValueError("SGLANG_TOKENS_INVALID")

def audit(root,left,right,page,bigram):
    validate(left);validate(right)
    if type(page) is not int or not 1<=page<=64 or type(bigram) is not bool:raise ValueError("SGLANG_PAGE_INVALID")
    # Tokenizer and namespace are asserted by the caller, not observed model identity.
    # Distinct identity contexts are not comparable and never produce a false cache hit.
    if any(left[k]!=right[k] for k in ("namespace","tokenizer","cache_salt")):raise ValueError("SGLANG_IDENTITY_MISMATCH")
    cls=native(root)
    def key(x):
        return cls(array("q",x["tokens"]),extra_key=json.dumps([x["namespace"],x["tokenizer"]],separators=(",",":")),cache_salt=x["cache_salt"],is_bigram=bigram)
    a,b=key(left),key(right)
    common=a.match(b,page_size=1);aligned=a.match(b,page_size=page)
    return {"source_pin":PIN,"source_sha256":SHA,"native_engine":"SGLang.RadixKey.match","scope":SCOPE,
      "left_logical_units":len(a),"right_logical_units":len(b),"common_logical_units":common,"page_aligned_units":aligned,
      "page_size":page,"bigram":bigram,"caller_identity_comparable":True,"kv_cache_accessed":False,"routing_changed":False,"token_ids_returned":False}

if __name__=="__main__":
    try:
        raw=sys.stdin.buffer.read(131073)
        if len(raw)>131072:raise ValueError("SGLANG_INPUT_BOUND")
        data=json.loads(raw)
        if set(data)!={"left","right","page_size","bigram"}:raise ValueError("SGLANG_INPUT_INVALID")
        out=audit(sys.argv[1],data["left"],data["right"],data["page_size"],data["bigram"])
        print(json.dumps(out,separators=(",",":")))
    except (ValueError,KeyError,TypeError,OSError,AssertionError):
        print(json.dumps({"status":"SGLANG_NATIVE_UNCONFIRMED","source_pin":PIN}));sys.exit(1)
