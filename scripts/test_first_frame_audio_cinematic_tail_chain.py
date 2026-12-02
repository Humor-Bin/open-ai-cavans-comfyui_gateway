#!/usr/bin/env python3
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / "gateway/workflows/h3-first-frame-audio-cinematic-tail-chain.json"
CONFIG = ROOT / "gateway/workflows/h3-first-frame-audio-cinematic-tail-chain.config.json"


def node_by_class(workflow, class_type):
    matches = [node for node in workflow.values() if node.get("class_type") == class_type]
    if len(matches) != 1:
        raise AssertionError(f"{class_type}: expected one node, got {len(matches)}")
    return matches[0]


def main():
    workflow = json.loads(WORKFLOW.read_text(encoding="utf-8"))
    config = json.loads(CONFIG.read_text(encoding="utf-8"))

    image_to_video = node_by_class(workflow, "MiniMaxH3ImageToVideo")
    assert image_to_video["inputs"]["first_frame"] == ["300", 0]
    assert "last_frame" not in image_to_video["inputs"]

    guide = node_by_class(workflow, "MiniMaxH3AddGuide")
    assert guide["inputs"]["positive"] == ["136", 0]
    assert guide["inputs"]["latent"] == ["136", 1]
    assert guide["inputs"]["audio"] == ["152", 0]
    assert guide["inputs"]["frame_idx"] == 0

    basic_guider = node_by_class(workflow, "BasicGuider")
    assert basic_guider["inputs"]["conditioning"] == ["150", 0]

    create_video = node_by_class(workflow, "CreateVideo")
    assert create_video["inputs"]["audio"] == ["152", 0]

    unet = node_by_class(workflow, "UNETLoader")
    assert "fl2va" in unet["inputs"]["unet_name"]

    loras = [
        node["inputs"]["lora_name"]
        for node in workflow.values()
        if node.get("class_type") == "LoraLoaderModelOnly"
    ]
    assert any("fl2v_turbo_8step" in name for name in loras)
    assert any("电影感H3" in name for name in loras)
    assert any(node.get("class_type") == "MiniMaxH3LatentUpscaleWithModel" for node in workflow.values())

    fields = {field["id"]: field for field in config["fields"]}
    assert fields["first_frame"]["role"] == "first_frame"
    assert fields["first_frame"]["required"] is True
    assert fields["reference_audio"]["role"] == "reference_audio"
    assert fields["reference_audio"]["required"] is True
    assert config["operations"] == ["image_to_video"]

    print("first-frame audio cinematic tail-chain contract: PASS")


if __name__ == "__main__":
    main()
