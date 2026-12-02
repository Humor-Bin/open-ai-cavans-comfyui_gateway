#!/usr/bin/env python3
"""Contract tests for the fixed 20-step H3 quality workflows."""

from __future__ import annotations

import json
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOWS = ROOT / "gateway" / "workflows"
EXPECTED = {
    "h3-t2v-quality20": 0,
    "h3-i2v-quality20": 1,
    "h3-i2v-first-last-quality20": 2,
    "h3-r2v-quality20": 2,
    "h3-r2v-audio-quality20": 1,
    "h3-r2v-multimodal-quality20": 1,
    "h3-r2v-cinematic-quality20": 2,
}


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
            switch_value = resolve_number(graph, inputs.get("switch"))
            value = inputs.get("on_true" if switch_value is True else "on_false")
            continue
        if len(inputs) == 1:
            value = next(iter(inputs.values()))
            continue
        return value
    return value


def active_model_nodes(graph: dict) -> set[str]:
    visited: set[str] = set()

    def follow(value: object) -> None:
        if not isinstance(value, list) or not value:
            return
        node_id = str(value[0])
        if node_id in visited:
            return
        node = graph.get(node_id) or {}
        inputs = node.get("inputs") or {}
        visited.add(node_id)
        if node.get("class_type") == "ComfySwitchNode":
            follow(inputs.get("switch"))
            switch_value = resolve_number(graph, inputs.get("switch"))
            follow(inputs.get("on_true" if switch_value is True else "on_false"))
            return
        if "model" in inputs:
            follow(inputs.get("model"))

    for node in graph.values():
        inputs = node.get("inputs") or {}
        if node.get("class_type") in {"KSampler", "KSamplerAdvanced"}:
            follow(inputs.get("model"))
        elif node.get("class_type") == "SamplerCustomAdvanced":
            follow(inputs.get("guider"))
    return visited


class QualityWorkflowContractTest(unittest.TestCase):
    def test_quality_workflows_use_twenty_steps_without_turbo(self) -> None:
        for workflow_id, minimum_images in EXPECTED.items():
            with self.subTest(workflow_id=workflow_id):
                workflow_path = WORKFLOWS / f"{workflow_id}.json"
                config_path = WORKFLOWS / f"{workflow_id}.config.json"
                self.assertTrue(workflow_path.exists(), workflow_path)
                self.assertTrue(config_path.exists(), config_path)

                graph = json.loads(workflow_path.read_text(encoding="utf-8"))
                config = json.loads(config_path.read_text(encoding="utf-8"))
                self.assertEqual(config["capability"], "video")
                self.assertEqual(config.get("catalog_status"), "candidate")
                self.assertEqual(config["fields"][0]["source"], "prompt")

                image_fields = [
                    field for field in config["fields"] if field.get("source") == "image"
                ]
                self.assertGreaterEqual(len(image_fields), minimum_images)

                schedulers = [
                    (node_id, node.get("inputs") or {})
                    for node_id, node in graph.items()
                    if node.get("class_type") == "BasicScheduler"
                ]
                self.assertTrue(schedulers, "missing BasicScheduler")
                self.assertEqual(
                    [resolve_number(graph, inputs.get("steps")) for _, inputs in schedulers],
                    [20],
                )

                active = active_model_nodes(graph)
                active_loras = [
                    str((graph[node_id].get("inputs") or {}).get("lora_name", ""))
                    for node_id in active
                    if node_id in graph
                    and graph[node_id].get("class_type")
                    in {"LoraLoader", "LoraLoaderModelOnly"}
                ]
                self.assertFalse(
                    any("turbo" in name.lower() for name in active_loras),
                    active_loras,
                )


if __name__ == "__main__":
    unittest.main()
