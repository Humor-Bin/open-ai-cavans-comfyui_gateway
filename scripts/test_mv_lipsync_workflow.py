#!/usr/bin/env python3
"""Contract test for the MV Wan 2.2 S2V lip-sync workflow."""

from __future__ import annotations

import json
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / "gateway" / "workflows" / "mv-lipsync-wan22-s2v.json"
CONFIG = ROOT / "gateway" / "workflows" / "mv-lipsync-wan22-s2v.config.json"


def linked_node(value: object) -> str | None:
    if isinstance(value, list) and len(value) == 2:
        return str(value[0])
    return None


class MVLipSyncWorkflowContractTest(unittest.TestCase):
    def test_workflow_binds_character_control_video_and_chinese_audio(self) -> None:
        graph = json.loads(WORKFLOW.read_text(encoding="utf-8"))
        config = json.loads(CONFIG.read_text(encoding="utf-8"))

        self.assertEqual(config["id"], "mv-lipsync-wan22-s2v")
        self.assertEqual(config["protocol"], "local-comfyui-video")
        self.assertEqual(config["catalog_status"], "production")
        self.assertEqual(config["operations"], ["reference_to_video"])
        self.assertEqual(config["pool"], "wan-s2v")

        fields = {field["source"]: field for field in config["fields"]}
        self.assertEqual(fields["prompt"]["node"], "20")
        self.assertEqual(fields["image"]["node"], "21")
        self.assertEqual(fields["video"]["node"], "22")
        self.assertEqual(fields["audio"]["node"], "23")
        self.assertEqual(fields["duration"]["node"], "27")
        self.assertEqual(fields["fps"]["node"], "30")

        self.assertEqual(
            graph["10"]["inputs"]["unet_name"],
            "wan2.2/wan2.2_s2v_14B_fp8_scaled.safetensors",
        )
        self.assertEqual(
            graph["11"]["inputs"]["audio_encoder_name"],
            "wav2vec2_large_english_fp16.safetensors",
        )
        self.assertEqual(graph["12"]["inputs"]["vae_name"], "wan_2.1_vae.safetensors")

        self.assertEqual(linked_node(graph["15"]["inputs"]["audio"]), "23")
        self.assertEqual(
            linked_node(graph["15"]["inputs"]["audio_encoder"]), "11"
        )
        self.assertEqual(linked_node(graph["16"]["inputs"]["video"]), "22")
        self.assertEqual(
            linked_node(graph["25"]["inputs"]["audio_encoder_output"]), "15"
        )
        self.assertEqual(linked_node(graph["25"]["inputs"]["ref_image"]), "21")
        self.assertEqual(
            linked_node(graph["25"]["inputs"]["control_video"]), "16"
        )
        self.assertEqual(graph["25"]["inputs"]["length"], ["26", 1])
        self.assertEqual(linked_node(graph["28"]["inputs"]["latent_image"]), "25")
        self.assertEqual(linked_node(graph["28"]["inputs"]["model"]), "14")
        self.assertEqual(linked_node(graph["29"]["inputs"]["samples"]), "28")
        self.assertEqual(linked_node(graph["30"]["inputs"]["images"]), "29")
        self.assertEqual(linked_node(graph["30"]["inputs"]["audio"]), "23")
        self.assertEqual(linked_node(graph["31"]["inputs"]["video"]), "30")


if __name__ == "__main__":
    unittest.main()
