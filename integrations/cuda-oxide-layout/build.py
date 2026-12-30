"""Compile the exact, bounded host-only helpers; never initialize CUDA."""
import hashlib,json,pathlib,re,subprocess,sys
PIN="1ad9bfc5241322ceeccb3f9182f2a188a648bd08"
FILES={"crates/cuda-core/src/launch.rs":"6e87f1275a2919c762e0f3e276f87a93a3cb9049cf535ff84a7846d54352720d",
       "crates/cuda-host/src/tiling.rs":"b6a3054ac28ba7cc386aa1036e7d36a54ef45ad67ef9d4613338afa53f07056f"}
def sha(data):return hashlib.sha256(data).hexdigest()
def function(text,name):
    m=re.search(r"^pub fn "+name+r"\(",text,re.M)
    if not m:raise ValueError("CUDA_OXIDE_SOURCE_UNVERIFIED")
    start=m.start();brace=text.index("{",start);depth=0
    for i in range(brace,len(text)):
        if text[i]=="{":depth+=1
        if text[i]=="}":
            depth-=1
            if depth==0:return text[start:i+1]+"\n"
    raise ValueError("CUDA_OXIDE_SOURCE_UNVERIFIED")
def build(source,rustc,out):
    data={}
    for rel,want in FILES.items():
        p=pathlib.Path(source)/rel
        if not p.is_file() or p.stat().st_size>1024*1024:raise ValueError("CUDA_OXIDE_SOURCE_UNVERIFIED")
        raw=p.read_bytes()
        if sha(raw)!=want:raise ValueError("CUDA_OXIDE_SOURCE_UNVERIFIED")
        data[rel]=raw
    launch,tiling=data.values()
    text=tiling.decode()
    const=re.search(r"^pub const TILE_SIZE: usize = 8;$",text,re.M)
    if not const:raise ValueError("CUDA_OXIDE_SOURCE_UNVERIFIED")
    extracted=const.group(0)+"\n"+function(text,"k_major_index")+function(text,"mn_major_index")
    out.mkdir(parents=True,exist_ok=True)
    (out/"native_launch.rs").write_bytes(launch);(out/"native_tiling.rs").write_text(extracted)
    runner=pathlib.Path(__file__).with_name("runner.rs").read_bytes()
    (out/"runner.rs").write_bytes(runner);binary=out/"cuda-oxide-layout-host"
    subprocess.run([str(rustc),"--edition=2021","-O",str(out/"runner.rs"),"-o",str(binary)],check=True,capture_output=True,timeout=60)
    receipt={"source_pin":PIN,"source_sha256":FILES,"native_tiling_extract_sha256":sha(extracted.encode()),"runner_sha256":sha(runner),"binary":str(binary),"binary_sha256":sha(binary.read_bytes()),"rustc":subprocess.check_output([str(rustc),"--version"],text=True).strip(),"gpu_launched":False,"scope":"host-only exact native launch geometry and tiling index source"}
    (out/"build-receipt.json").write_text(json.dumps(receipt,indent=2)+"\n")
    return receipt
if __name__=="__main__":print(json.dumps(build(pathlib.Path(sys.argv[1]),pathlib.Path(sys.argv[2]),pathlib.Path(sys.argv[3])),indent=2))
