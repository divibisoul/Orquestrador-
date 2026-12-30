import importlib.util
import pathlib
import unittest
p=pathlib.Path(__file__).with_name("audit.py")
source=p.parents[1]/"external/ray"
class NativeRayCapacity(unittest.TestCase):
    def setUp(self):
        spec=importlib.util.spec_from_file_location("ray_capacity_audit",p)
        self.m=importlib.util.module_from_spec(spec);spec.loader.exec_module(self.m)
    def test_capacity_native_residual_and_no_mutation(self):
        snapshot={"cpu_parallelism":4,"accelerator_free":1}
        demands=[{"kind":"CPU_PARALLELISM","units":3},{"kind":"CPU_PARALLELISM","units":2},{"kind":"ACCELERATOR_LEASE","units":1},{"kind":"ACCELERATOR_LEASE","units":1}]
        r=self.m.audit(source,snapshot,demands)
        self.assertEqual(r["residual"],[{"CPU_PARALLELISM":2},{"ACCELERATOR_LEASE":1}])
        self.assertEqual(r["remaining_capacity"],[{"CPU_PARALLELISM":1},{"ACCELERATOR_LEASE":0}])
        self.assertFalse(r["resource_allocated"])
        self.assertEqual(snapshot,{"cpu_parallelism":4,"accelerator_free":1})
    def test_reject_unbounded_and_misclassified_demands(self):
        for invalid in [{"kind":"GPU","units":1},{"kind":"CPU_PARALLELISM","units":True},{"kind":"CPU_PARALLELISM","units":0},{"kind":"ACCELERATOR_LEASE","units":2}]:
            with self.assertRaises(ValueError): self.m.audit(source,{"cpu_parallelism":1,"accelerator_free":0},[invalid])
    def test_source_unavailable(self):
        with self.assertRaises(ValueError):self.m.audit("/nonexistent",{"cpu_parallelism":1,"accelerator_free":0},[{"kind":"CPU_PARALLELISM","units":1}])
if __name__=="__main__":unittest.main()
