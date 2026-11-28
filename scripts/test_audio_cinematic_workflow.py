#!/usr/bin/env python3
"""Contract test for the H3 audio cinematic latent-2x workflow."""

from __future__ import annotations

import json
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / "gateway" / "workflows" / "h3-r2v-audio-cinematic-upscaled.json"
CONFIG = ROOT / "gateway" / "workflows" / "h3-r2v-audio-cinematic-upscaled.config.json"


def linked_node(value: object) -> str | None:
    if isinstance(value, list) and len(value) == 2:
        return str(value[0])
    return None


class AudioCinematicWorkflowContractTest(unittest.TestCase):
    def test_audio_is_decoded_before_video_is_upscaled(self) -> None:
        graph = json.loads(WORKFLOW.read_text(encoding="utf-8"))
        config = json.loads(CONFIG.read_text(encoding="utf-8"))

        self.assertEqual(config["protocol"], "local-comfyui-video")
        self.assertEqual(config["catalog_status"], "candidate")
        self.assertEqual(config["operations"], ["reference_to_video"])
        image_fields = [field for field in config["fields"] if field.get("source") == "image"]
        audio_fields = [field for field in config["fields"] if field.get("source") == "audio"]
        self.assertEqual(len(image_fields), 9)
        self.assertEqual(sum(bool(field.get("required")) for field in image_fields), 1)
        self.assertEqual(len(audio_fields), 1)

        h3 = graph["136"]["inputs"]
        self.assertEqual(linked_node(h3["prompt"]), "138")
        self.assertEqual(h3["audio_vae"], ["120", 0])
        self.assertEqual(linked_node(h3["ref_audios.ref_audio_0"]), "152")
        for index, node_id in enumerate(
            ["137", "139", "160", "161", "162", "163", "164", "165", "166"]
        ):
            self.assertEqual(
                linked_node(h3[f"ref_images.ref_image_{index}"]),
                node_id,
            )

        self.assertEqual(graph["124"]["class_type"], "ManualSigmas")
        self.assertEqual(
            graph["200"]["inputs"]["lora_name"],
            "minimax/电影感H3-loraV1.0正式版.safetensors",
        )
        self.assertEqual(graph["121"]["inputs"]["samples"], ["125", 0])
        self.assertEqual(
            graph["903"]["class_type"],
            "MiniMaxH3LatentUpscaleWithModel",
        )
        self.assertEqual(graph["122"]["inputs"]["samples"], ["903", 0])
        self.assertEqual(graph["130"]["inputs"]["images"], ["122", 0])
        self.assertEqual(graph["130"]["inputs"]["audio"], ["121", 0])


if __name__ == "__main__":
    unittest.main()
