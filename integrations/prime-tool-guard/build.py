#!/usr/bin/env python3
"""Build only the pinned Prime-Agent argument validator and a fixed local guard."""
import argparse, hashlib, json, pathlib, shutil, subprocess
PIN='672085e883c25a8a5f10c77ad8e5d3fb38dd6584'
SRC='crates/pa-agent/src/validation.rs'
SHA='17d98d003f416d441fd548afca524be1938ccba58639c256cbeb00674f7df0ab'
DEP='c841b55ecdae098c80dcae9cf767f6f8a0c2cdb3416bbef72181df4d0fe73f14'
def hash_bytes(b):return hashlib.sha256(b).hexdigest()
def bounded_read(p,limit):
    if not p.is_file() or p.stat().st_size>limit:raise SystemExit('PRIME_SOURCE_BOUND')
    b=p.read_bytes()
    if len(b)>limit:raise SystemExit('PRIME_SOURCE_BOUND')
    return b
def main():
    p=argparse.ArgumentParser();p.add_argument('--source',required=True,type=pathlib.Path);p.add_argument('--output',required=True,type=pathlib.Path);p.add_argument('--cargo',default='cargo');p.add_argument('--offline',action='store_true');a=p.parse_args()
    source=a.source.resolve();out=a.output.resolve();here=pathlib.Path(__file__).resolve().parent
    native=bounded_read(source/SRC,1<<20)
    if hash_bytes(native)!=SHA:raise SystemExit('PRIME_SOURCE_UNVERIFIED')
    runner=bounded_read(here/'runner.rs',65536);lock=bounded_read(here/'Cargo.lock',65536)
    if ('version = "1.0.151"' not in lock.decode() or DEP not in lock.decode()):raise SystemExit('PRIME_DEP_UNVERIFIED')
    (out/'src').mkdir(parents=True,exist_ok=True)
    (out/'src/validation.rs').write_bytes(native);(out/'src/main.rs').write_bytes(runner)
    for name in ('Cargo.toml','Cargo.lock'):shutil.copyfile(here/name,out/name)
    flags=['--locked']+(['--offline'] if a.offline else [])
    subprocess.run([a.cargo,'test',*flags],cwd=out,check=True,timeout=180)
    subprocess.run([a.cargo,'build','--release',*flags],cwd=out,check=True,timeout=180)
    binary=out/'target/release/soul-prime-tool-guard'
    receipt={'source_pin':PIN,'source_sha256':SHA,'runner_sha256':hash_bytes(runner),'cargo_lock_sha256':hash_bytes(lock),'serde_json_version':'1.0.151','serde_json_checksum':DEP,'binary':str(binary),'binary_sha256':hash_bytes(bounded_read(binary,32<<20)),'execution_authorized':False,'native_validator_only':True}
    (out/'build-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n')
    print(json.dumps(receipt))
if __name__=='__main__':main()
