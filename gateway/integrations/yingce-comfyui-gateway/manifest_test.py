#!/usr/bin/env python3

import json
import unittest
from pathlib import Path


manifest_path = Path(__file__).with_name("manifest.json")


class GatewayPluginManifestTest(unittest.TestCase):
    def test_declares_audio_cinematic_reference_capacity(self) -> None:
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        self.assertEqual(manifest["version"], "1.0.2")
        provider = next(
            item
            for item in manifest["contributes"]["providers"]
            if item["id"] == "local-comfyui-video"
        )
        self.assertEqual(
            provider["videoReferences"]["models"]["h3-r2v-audio-cinematic-upscaled"],
            9,
        )


if __name__ == "__main__":
    unittest.main()
