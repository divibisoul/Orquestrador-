"""Bounded two-stage native ToolCallingAgent, with no external tools or provider."""
import hashlib
import json
import os
from pathlib import Path
import sys
import httpx2
from smolagents import ToolCallingAgent, OpenAIModel
from smolagents.monitoring import LogLevel
import smolagents

PIN = "c30b115286e000e98711fae5e85993547b73d826"
FILES = {
    "agents.py": "da0da2e258c346e28d97b3584dfe58dcd203fc20fbde6c6533e333f9b1a06352",
    "models.py": "e3510666f0a36d1d09d25d9d9f2e9cb0e0c09edc47ed599b0e52445bddf146e7",
    "monitoring.py": "bce3de91526054e0f6f0b795ecca4e374dac5166aa66514d3b621ac4394659fa",
}
def main():
    root = Path(smolagents.__file__).resolve().parent
    for file, expected in FILES.items():
        if hashlib.sha256((root / file).read_bytes()).hexdigest() != expected:
            raise ValueError("native source mismatch")
    data = json.loads(sys.stdin.read(1024))
    if set(data) != {"mode", "a", "b"} or any(type(data[k]) is not int or not 0 <= data[k] <= 20 for k in ("a","b")):
        raise ValueError("invalid bounded task")
    mode, a, b = data["mode"], data["a"], data["b"]
    if mode not in ("produce", "consume"):
        raise ValueError("invalid mode")
    if mode == "consume" and b != 1:
        raise ValueError("invalid child task")
    key = os.environ["SOUL_LOCAL_MODEL_TOKEN"]
    if len(key) < 16:
        raise ValueError("local auth missing")
    # Explicit endpoint, no environment proxies/redirects, no cloud credential.
    with httpx2.Client(trust_env=False, follow_redirects=False, timeout=12) as client:
        model = OpenAIModel(model_id="local-qwen", api_base="http://127.0.0.1:19890/v1",
            api_key=key, client_kwargs={"http_client":client,"timeout":12,"max_retries":0},
            temperature=0,max_tokens=64)
        agent = ToolCallingAgent(tools=[], model=model, max_steps=2, add_base_tools=False,
            name=mode, description="Bounded local arithmetic evidence agent.", verbosity_level=LogLevel.ERROR,
            return_full_result=True)
        task = (f"Use final_answer to return only the integer result of {a} + {b}." if mode=="produce"
                else f"Use final_answer to return only the integer result of {a} + 1. The first operand is the verified producer result, not the answer.")
        result = agent.run(task)
    raw = str(result.output).strip()
    if result.state != "success" and str(result.state) != "success":
        raise ValueError("agent unsuccessful")
    if raw not in [str(n) for n in range(42)] or int(raw) != a+b or result.token_usage is None:
        raise ValueError("unverified model output")
    usage = result.token_usage.dict()
    print(json.dumps({"mode":mode,"value":int(raw),"input_tokens":usage["input_tokens"],
        "output_tokens":usage["output_tokens"],"steps":len(result.steps),"source_pin":PIN,
        "model":"local-qwen","external_tools":0,"paid_api":False,"state":"success"}))
if __name__ == "__main__":
    main()
