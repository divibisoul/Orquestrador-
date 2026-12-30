import importlib.util
import pathlib
import unittest
p=pathlib.Path(__file__).with_name("audit.py")
source=p.parents[1]/"external/sglang"
def key(tokens,namespace="test-context",tokenizer="fixture-tokenizer",salt="fixture-salt"):
    return {"tokens":tokens,"namespace":namespace,"tokenizer":tokenizer,"cache_salt":salt}
class NativeRadix(unittest.TestCase):
    def setUp(self):
        spec=importlib.util.spec_from_file_location("sglang_prefix_audit",p)
        self.m=importlib.util.module_from_spec(spec);spec.loader.exec_module(self.m)
    def test_native_prefix_page_alignment(self):
        a=key([1,2,3,4,5,6]);b=key([1,2,3,4,5,9])
        r=self.m.audit(source,a,b,2,False)
        self.assertEqual(r["common_logical_units"],5)
        self.assertEqual(r["page_aligned_units"],4)
        self.assertFalse(r["kv_cache_accessed"])
        self.assertFalse(r["routing_changed"])
        self.assertEqual(self.m.audit(source,a,b,2,True)["common_logical_units"],4)
    def test_identity_mismatches_rejected(self):
        a=key([1,2]);b=key([1,2])
        for field in ["namespace","tokenizer","cache_salt"]:
            other={**b,field:"different"}
            with self.assertRaises(ValueError):self.m.audit(source,a,other,1,False)
    def test_bounds_and_missing_source(self):
        for a in [key([-1]),key([True]),key([]),key([1]*4097)]:
            with self.assertRaises(ValueError):self.m.audit(source,a,key([1]),1,False)
        with self.assertRaises(ValueError):self.m.audit("/nonexistent",key([1]),key([1]),1,False)
if __name__=="__main__":unittest.main()
