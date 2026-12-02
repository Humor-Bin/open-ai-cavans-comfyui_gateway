#!/usr/bin/env python3
"""Contract test for H3 cinematic output that preserves source audio."""

from __future__ import annotations

import json
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parent.parent
WORKFLOW = ROOT / "gateway" / "workflows" / "h3-r2v-audio-cinematic-upscaled-source-audio.json"
CONFIG = ROOT / "gateway" / "workflows" / "h3-r2v-audio-cinematic-upscaled-source-audio.config.json"


def linked_node(value: object) -> str | None:
    if isinstance(value, list) and len(value) == 2:
        return str(value[0])
    return None


class SourceAudioCinematicWorkflowContractTest(unittest.TestCase):
    def test_h3_conditioning_and_final_video_use_the_same_source_audio(self) -> None:
        graph = json.loads(WORKFLOW.read_text(encoding="utf-8"))
        config = json.loads(CONFIG.read_text(encoding="utf-8"))

        self.assertEqual(config["id"], "h3-r2v-audio-cinematic-upscaled-source-audio")
        self.assertEqual(config["operations"], ["reference_to_video"])
        self.assertEqual(graph["130"]["class_type"], "CreateVideo")
        self.assertEqual(graph["136"]["class_type"], "MiniMaxH3ReferenceToVideo")
        self.assertEqual(graph["903"]["class_type"], "MiniMaxH3LatentUpscaleWithModel")

        source_audio = linked_node(graph["130"]["inputs"]["audio"])
        conditioning_audio = linked_node(graph["136"]["inputs"]["ref_audios.ref_audio_0"])
        self.assertEqual(graph[source_audio]["class_type"], "LoadAudio")
        self.assertEqual(source_audio, conditioning_audio)
        self.assertNotEqual(source_audio, "121")


if __name__ == "__main__":
    unittest.main()
