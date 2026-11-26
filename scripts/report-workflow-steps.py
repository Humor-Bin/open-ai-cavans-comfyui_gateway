#!/usr/bin/env python3
"""Print sampling steps and LoRA settings for every Gateway API workflow."""

from __future__ import annotations

import json
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOWS = ROOT / "gateway" / "workflows"


def resolve_number(graph: dict, value: object) -> object:
    seen: set[str] = set()
    while isinstance(value, list) and value:
        node_id = str(value[0])
        if node_id in seen:
            return value
        seen.add(node_id)
        node = graph.get(node_id) or {}
        inputs = node.get("inputs") or {}
        if node.get("class_type") == "ComfySwitchNode":
            switch = inputs.get("switch")
            switch_value = resolve_number(graph, switch)
            key = "on_true" if switch_value is True else "on_false"
            value = inputs.get(key)
            continue
        if len(inputs) == 1:
            value = next(iter(inputs.values()))
            continue
        return value
    return value


def follow_model_path(graph: dict, value: object, visited: set[str]) -> None:
    if not isinstance(value, list) or not value:
        return
    node_id = str(value[0])
    if node_id in visited:
        return
    node = graph.get(node_id) or {}
    inputs = node.get("inputs") or {}
    visited.add(node_id)
    if node.get("class_type") == "ComfySwitchNode":
        follow_model_path(graph, inputs.get("switch"), visited)
        switch_value = resolve_number(graph, inputs.get("switch"))
        branch = inputs.get("on_true" if switch_value is True else "on_false")
        follow_model_path(graph, branch, visited)
        return
    if "model" in inputs:
        follow_model_path(graph, inputs.get("model"), visited)


def active_model_nodes(graph: dict) -> set[str]:
    visited: set[str] = set()
    for node in graph.values():
        class_type = node.get("class_type")
        inputs = node.get("inputs") or {}
        if class_type in {"KSampler", "KSamplerAdvanced"}:
            follow_model_path(graph, inputs.get("model"), visited)
        elif class_type == "SamplerCustomAdvanced":
            follow_model_path(graph, inputs.get("guider"), visited)
    return visited


def main() -> None:
    for path in sorted(WORKFLOWS.glob("*.json")):
        if path.name.endswith(".config.json"):
            continue
        graph = json.loads(path.read_text(encoding="utf-8"))
        active_nodes = active_model_nodes(graph)
        lines: list[str] = []
        for node_id, node in graph.items():
            class_type = node.get("class_type")
            inputs = node.get("inputs") or {}
            if class_type in {"KSampler", "KSamplerAdvanced", "BasicScheduler"}:
                steps = resolve_number(graph, inputs.get("steps"))
                cfg = resolve_number(graph, inputs.get("cfg"))
                lines.append(
                    f"{node_id} {class_type}: steps={steps}, cfg={cfg}, "
                    f"sampler={inputs.get('sampler_name', '-')}, scheduler={inputs.get('scheduler', '-')}"
                )
            elif class_type == "ManualSigmas":
                values = str(inputs.get("sigmas", ""))
                count = len([value for value in values.split(",") if value.strip()])
                lines.append(f"{node_id} ManualSigmas: intervals={max(0, count - 1)}")
            elif class_type in {"LoraLoader", "LoraLoaderModelOnly"}:
                state = "active" if node_id in active_nodes else "inactive"
                lines.append(
                    f"{node_id} {inputs.get('lora_name')}: "
                    f"strength={inputs.get('strength_model')} ({state} model path)"
                )
        print(path.stem)
        for line in lines:
            print(f"  {line}")


if __name__ == "__main__":
    main()
