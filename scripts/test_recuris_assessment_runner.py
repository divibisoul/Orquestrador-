"""Contract tests plus opt-in real pinned evaluation using captured N07 tests."""
import copy
import json
import os
from pathlib import Path
import runpy
import unittest

M=runpy.run_path(str(Path(__file__).with_name("recuris-assessment-runner.py")))
ROOT=os.environ.get("SOUL_RECURIS_SOURCE_ROOT")
REAL=os.environ.get("SOUL_RECURIS_REAL_PAIRED_FILE")

@unittest.skipUnless(ROOT and REAL, "requires pinned upstream and captured test evidence")
class CapturedEvidenceTests(unittest.TestCase):
    def setUp(self):
        self.e=json.loads(Path(REAL).read_text())
    def test_real_upstream(self):
        result=M["assess"](self.e,M["load_verified_gate"]())
        self.assertEqual(result["paired_cases"],195)
        self.assertEqual(result["verdict"]["net"],0.0)
        self.assertFalse(result["verdict"]["accept"])
        self.assertFalse(result["promotion_allowed"])
        self.assertFalse(result["memory_mutated"])
        self.assertEqual(len(result["unpaired_candidate_only"]),8)
    def test_omitted_case_rejected(self):
        self.e["candidate"].pop(next(iter(self.e["candidate"])))
        with self.assertRaisesRegex(ValueError,"PAIR_COVERAGE_MISMATCH"): M["validate_evaluation"](self.e)
    def test_trial_count_mismatch_rejected(self):
        self.e["candidate"][next(iter(self.e["candidate"]))].append(1)
        with self.assertRaisesRegex(ValueError,"TRIAL_COVERAGE_MISMATCH"): M["validate_evaluation"](self.e)
    def test_nonfinite_rejected(self):
        self.e["candidate"][next(iter(self.e["candidate"]))]=[float("nan")]
        with self.assertRaisesRegex(ValueError,"SCORE_INVALID"): M["validate_evaluation"](self.e)
    def test_development_not_heldout(self):
        self.e["scope"]="HELD_OUT_DECLARED"
        with self.assertRaisesRegex(ValueError,"HOLDOUT_INCOMPLETE"): M["validate_evaluation"](self.e)
    def test_invalid_ref_rejected(self):
        self.e["candidate_evidence_sha256"]="unattested"
        with self.assertRaisesRegex(ValueError,"EVIDENCE_REFERENCE_INVALID"): M["validate_evaluation"](self.e)

class ParserTests(unittest.TestCase):
    def test_contract_preserves_source_and_authority(self):
        doc=json.loads((Path(__file__).parent.parent/"contracts/grce/recuris-assessment.v1.json").read_text())
        self.assertEqual(doc["contract_id"],M["CONTRACT"])
        self.assertEqual(doc["upstream"]["revision"],M["REVISION"])
        self.assertEqual(doc["upstream"]["blob"],M["GATE_BLOB"])
        self.assertEqual(doc["ownership"]["historical_adapter_owner"],"N06")
        self.assertFalse(doc["runtime_mutation_allowed"])
        self.assertEqual(doc["genealogy"]["retrospective_rule"],"JACÓ-RETRO-01")
        for field in ("foundation_refs","principle_refs","law_refs","rule_refs"):
            self.assertTrue(doc["genealogy"][field])
    def test_duplicate_key(self):
        with self.assertRaisesRegex(ValueError,"DUPLICATE_JSON_KEY"): M["parse"]('{"a":1,"a":0}')
    def test_nan(self):
        with self.assertRaisesRegex(ValueError,"NON_FINITE_JSON"): M["parse"]('{"score":NaN}')

if __name__=="__main__":
    unittest.main()
