import importlib.util
import json
import pathlib
import os
import shutil
import subprocess
import tempfile
import unittest
p=pathlib.Path(__file__).with_name("build.py")
root=p.parents[2].parent
source=p.parents[1]/"external/cuda-oxide"
rustc=os.getenv("RUSTC") or shutil.which("rustc")
class NativeCudaLayout(unittest.TestCase):
    def test_native_layout_plan(self):
        if not rustc or not (source/"crates/cuda-core/src/launch.rs").is_file():self.skipTest("pinned CUDA-Oxide source or Rust compiler not materialized")
        spec=importlib.util.spec_from_file_location("oxide_build",p)
        m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
        with tempfile.TemporaryDirectory() as d:
            receipt=m.build(source,rustc,pathlib.Path(d))
            for mode in ["k","mn"]:
                r=subprocess.run([receipt["binary"],"16","16",mode],capture_output=True,check=True,text=True)
                a=json.loads(r.stdout);self.assertEqual(a["grid_x"],1);self.assertEqual(a["block_x"],256);self.assertEqual(a["permutation"][8],128)
                self.assertEqual(a["permutation"][1],1 if mode=="k" else 8)
                self.assertEqual(sorted(a["permutation"]),list(range(256)))
                self.assertFalse(a["gpu_launched"])
            self.assertNotEqual(subprocess.run([receipt["binary"],"7","8","k"],capture_output=True).returncode,0)
if __name__=="__main__":unittest.main()
