"""Exact CrewAI output/usage primitives; no Crew kickoff, provider or tool execution."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import types

PIN = "8078f9130c35a47be95d4a55bf1d73b3fd44fc88"
HISTORICAL = "fbcf2de39d3f8252500b74a0751b92c5774c751b"
FILES = {
    "crewai.tasks.output_format": "4d16f6336c77fc5a41cdd6150aacf24ddf3ec19a0d9c8e02fa92e979a52352c2",
    "crewai.tools.tool_failure": "fc8fd690462cda87565c186984e5b5e1a7080a0b48c1e1f8b3f93ab0f6a0705c",
    "crewai.utilities.types": "bb1d4ff5209bb0221c0ef9c5c32143dcca3ca1f810df5e24e841705c5dfed544",
    "crewai.tasks.task_output": "c1a494a6be7f73ee1e96ee58731700ad79ddef2f48fb66d491c744a341a8fb50",
    "crewai.types.usage_metrics": "d5ab6e02e40a26a00b2529f918c36cdddeca444228413486c08345dd25f950b4",
    "crewai.crews.crew_output": "d71289e0d185a90b83f568e45b8b34f7fd92daa8c9c38089d8bb7817bfd5f9ca",
}


def load_native(root):
    """Load only six verified files, not CrewAI package initializers or provider code."""
    root = Path(root).resolve()
    loaded = {}
    for name, digest in FILES.items():
        path = root / "lib/crewai/src" / (name.replace(".", "/") + ".py")
        raw = path.read_bytes()
        if hashlib.sha256(raw).hexdigest() != digest:
            raise ValueError("CrewAI pinned source mismatch")
        parts = name.split(".")
        for i in range(1, len(parts)):
            package = ".".join(parts[:i])
            if package not in sys.modules:
                module = types.ModuleType(package)
                module.__path__ = []
                sys.modules[package] = module
        module = types.ModuleType(name)
        module.__file__ = str(path)
        module.__package__ = name.rpartition(".")[0]
        sys.modules[name] = module
        exec(compile(raw, str(path), "exec"), module.__dict__)
        loaded[name] = module
    return loaded


def aggregate(modules, records, failures=None):
    TaskOutput = modules["crewai.tasks.task_output"].TaskOutput
    CrewOutput = modules["crewai.crews.crew_output"].CrewOutput
    UsageMetrics = modules["crewai.types.usage_metrics"].UsageMetrics
    usage = UsageMetrics()
    tasks = []
    for i, record in enumerate(records):
        if set(record) != {"agent", "value", "input_tokens", "output_tokens"}:
            raise ValueError("receipt shape")
        if record["agent"] not in ("N01", "N02", "N03", "N04", "N05", "N06"):
            raise ValueError("invalid agent")
        for name, low, high in (("value", 0, 41), ("input_tokens", 1, 16000), ("output_tokens", 1, 256)):
            if type(record[name]) is not int or not low <= record[name] <= high:
                raise ValueError("invalid receipt")
        usage.add_usage_metrics(UsageMetrics(prompt_tokens=record["input_tokens"],
            completion_tokens=record["output_tokens"],
            total_tokens=record["input_tokens"]+record["output_tokens"], successful_requests=1))
        tasks.append(TaskOutput(description="Verified local arithmetic fruit", agent=record["agent"],
            raw=str(record["value"]), tool_failures=[] if failures is None else failures[i]))
    if len(tasks) != 2 or records[0]["agent"] == records[1]["agent"]:
        raise ValueError("expected two distinct participants")
    crew = CrewOutput(raw=tasks[-1].raw, tasks_output=tasks, token_usage=usage)
    return {"source_pin": PIN, "historical_pin": HISTORICAL,
        "task_count": len(crew.tasks_output), "prompt_tokens": crew.usage_metrics["prompt_tokens"],
        "completion_tokens": crew.usage_metrics["completion_tokens"],
        "total_tokens": crew.usage_metrics["total_tokens"],
        "successful_requests": crew.usage_metrics["successful_requests"],
        "has_tool_failures": crew.has_tool_failures, "failure_count": len(crew.tool_failures),
        "crew_kickoff": False, "paid_api": False,
        "scope": "NATIVE_CREWAI_OUTPUT_PRIMITIVES_ON_SERVER_RECEIPTS"}


def main():
    if len(sys.argv) != 2:
        raise ValueError("exact source root required")
    data = json.loads(sys.stdin.read(4096))
    if not isinstance(data, list) or len(data) != 2:
        raise ValueError("expected two records")
    print(json.dumps(aggregate(load_native(sys.argv[1]), data)))


if __name__ == "__main__":
    main()
