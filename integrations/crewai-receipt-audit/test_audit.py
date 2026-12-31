"""Native exact module semantics; synthetic failure case, no Crew kickoff."""
import pathlib
import sys
import unittest
import audit

class NativeAuditTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.modules = audit.load_native(sys.argv.pop())
        cls.rows = [{"agent":"N06","value":7,"input_tokens":10,"output_tokens":2},
                    {"agent":"N03","value":8,"input_tokens":11,"output_tokens":3}]

    def test_receipt_aggregation(self):
        r=audit.aggregate(self.modules,self.rows)
        self.assertEqual((r["task_count"],r["prompt_tokens"],r["completion_tokens"],r["total_tokens"]),(2,21,5,26))
        self.assertFalse(r["has_tool_failures"])
        self.assertFalse(r["crew_kickoff"])

    def test_typed_failure_never_hidden_by_raw_success(self):
        native=self.modules["crewai.tools.tool_failure"]
        record=native.ToolFailureRecord(tool_name="fixture",failure=native.ToolFailure(message="fixture failed"))
        r=audit.aggregate(self.modules,self.rows,[[record],[]])
        self.assertTrue(r["has_tool_failures"])
        self.assertEqual(r["failure_count"],1)
        self.assertIsNone(native.detect_tool_failure("fixture failed"))
        self.assertEqual(native.detect_tool_failure(record.failure),record.failure)

    def test_untrusted_receipt_rejected(self):
        with self.assertRaises(ValueError):
            audit.aggregate(self.modules,[self.rows[0],{**self.rows[1],"input_tokens":-1}])
        with self.assertRaises(ValueError):
            audit.aggregate(self.modules,[self.rows[0],{**self.rows[1],"agent":"N06"}])

if __name__=="__main__":
    suite=unittest.defaultTestLoader.loadTestsFromTestCase(NativeAuditTest)
    result=unittest.TextTestRunner(verbosity=2).run(suite)
    raise SystemExit(0 if result.wasSuccessful() else 1)
