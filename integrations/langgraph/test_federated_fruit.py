"""Native StateGraph relationship audit tests; no provider or model invocation."""
import unittest
from federated_fruit import make_graph

class FruitGraphTests(unittest.TestCase):
    def test_same_consumer_is_not_federation(self):
        def read(op, peer, source, path, fruit, parent, correlation):
            return {'source':source,'path':path,'fruit_id':fruit,'sha256':'a'*64,
                    'federated_fruit':{'consumer':'N06','correlation_id':correlation,
                                       'caller_reported_parent_correlation_id':parent,'execution_authorized':False,
                                       'fresh_authenticated_request_required':True,'transport':'SOUL_MESH','producer':'N07'},
                    'execution_authorized':False}
        graph=make_graph(read)
        with self.assertRaises(ValueError):
            graph.invoke({'source':'example','path':'candidate.md','fruit_id':'b'*64,
                          'sha256':'a'*64,'parent':'test'})
    def test_bad_identity_rejected_before_dispatch(self):
        graph=make_graph(lambda *a: self.fail('invalid identity dispatched'))
        with self.assertRaises(ValueError):
            graph.invoke({'source':'example','path':'candidate.md','fruit_id':'invalid',
                          'sha256':'a'*64,'parent':'test'})
if __name__=='__main__': unittest.main()
