#!/usr/bin/env python3
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / "gateway/workflows/h3-mv-audio-spine-multishot.json"
CONFIG = ROOT / "gateway/workflows/h3-mv-audio-spine-multishot.config.json"


def node_by_class(workflow, class_type):
    matches = [node for node in workflow.values() if node.get("class_type") == class_type]
    if len(matches) != 1:
        raise AssertionError(f"{class_type}: expected one node, got {len(matches)}")
    return matches[0]


def main():
    workflow = json.loads(WORKFLOW.read_text(encoding="utf-8"))
    config = json.loads(CONFIG.read_text(encoding="utf-8"))

    sampler = node_by_class(workflow, "H3MultishotMemorySampler")
    inputs = sampler["inputs"]
    assert inputs["continuity"] == "cut"
    assert inputs["guide_audio"] == ["131", 0]
    assert inputs["reference_images"] == ["120", 0]
    assert inputs["reference_video"] == ["122", 0]
    assert inputs["shot_count"] == ["115", 0]
    assert inputs["frames_per_shot"] == ["112", 1]
    assert inputs["upscale_model_name"] == "(H3 latent x2)"
    assert inputs["sigmas"] == ["132", 0]

    unet = node_by_class(workflow, "UNETLoader")
    assert "ref2va" in unet["inputs"]["unet_name"]

    loras = [
        node["inputs"]["lora_name"]
        for node in workflow.values()
        if node.get("class_type") == "LoraLoaderModelOnly"
    ]
    assert any("ref2v_turbo_4step" in name for name in loras)
    assert any("电影感H3" in name for name in loras)

    scene_reference = node_by_class(workflow, "RepeatImageBatch")
    assert scene_reference["inputs"]["image"] == ["121", 0]
    assert scene_reference["inputs"]["amount"] == 49

    trim_audio = node_by_class(workflow, "TrimAudioDuration")
    assert trim_audio["inputs"]["audio"] == ["130", 0]
    assert trim_audio["inputs"]["duration"] == ["111", 0]

    trim_frames = node_by_class(workflow, "ImageFromBatch")
    assert trim_frames["inputs"]["image"] == ["133", 0]
    assert trim_frames["inputs"]["length"] == ["116", 1]

    create_video = node_by_class(workflow, "CreateVideo")
    assert create_video["inputs"]["images"] == ["134", 0]
    assert create_video["inputs"]["audio"] == ["131", 0]
    assert create_video["inputs"]["fps"] == 24

    fields = {field["id"]: field for field in config["fields"]}
    assert config["operations"] == ["reference_to_video"]
    assert fields["reference_image_1"]["order"] == 0
    assert fields["reference_image_2"]["order"] == 1
    assert fields["reference_audio"]["required"] is True
    assert fields["duration"]["min"] == 29
    assert fields["duration"]["max"] == 40

    print("MV audio-spine multishot contract: PASS")


if __name__ == "__main__":
    main()
