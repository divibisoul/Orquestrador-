import importlib.util
import pathlib
import unittest
p=pathlib.Path(__file__).with_name("plan.py")
source=p.parents[1]/"external/megatron-lm"
class NativeMegatronPlan(unittest.TestCase):
    def setUp(self):
        spec=importlib.util.spec_from_file_location("megatron_plan",p)
        self.m=importlib.util.module_from_spec(spec);spec.loader.exec_module(self.m)
    def test_native_batch_retains_tail(self):
        r=self.m.plan(source,5,2)
        self.assertEqual(r["native_microbatches"],2)
        self.assertEqual(r["running_batch_size"],4)
        self.assertEqual(r["deferred_indices"],[4])
        self.assertEqual(r["complete_batch_indices"],[[0,1],[2,3]])
        self.assertFalse(r["data_discarded"])
        self.assertFalse(r["compute_executed"])
        self.assertEqual(self.m.plan(source,6,2)["deferred_indices"],[])
    def test_invalid_demand_rejected(self):
        for n,m in [(0,1),(65,1),(1,2),(True,1),(1,False)]:
            with self.assertRaises(ValueError):self.m.plan(source,n,m)
    def test_missing_source_no_native_claim(self):
        with self.assertRaises(ValueError):self.m.plan("/nonexistent",5,2)
if __name__=="__main__":unittest.main()
