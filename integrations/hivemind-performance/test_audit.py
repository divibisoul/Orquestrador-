import importlib.util
import pathlib
import math
import pytest
p=pathlib.Path(__file__).with_name("audit.py")
spec=importlib.util.spec_from_file_location("hivemind_audit",p)
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
source=p.parents[1]/"external/hivemind"

def test_native_adjusted_average_exact():
    samples=[100_000_000,200_000_000,300_000_000]
    result=m.audit(source,{"N01":samples})
    ema=0
    for n in samples:ema=.1*n/1e9+.9*ema
    expected=ema/(1-.9**len(samples))
    assert math.isclose(result["rows"][0]["estimated_seconds_per_authenticated_response"],expected)
    assert result["route_policy_changed"] is False
@pytest.mark.parametrize("bad",[{"N01":[0]},{"N01":[True]},{"N99":[1]},{"N01":[1]*33},{"N01":[30_000_000_001]}])
def test_invalid_bound_and_identity(bad):
    with pytest.raises(ValueError):m.audit(source,bad)
