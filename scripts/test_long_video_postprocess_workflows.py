#!/usr/bin/env python3
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
WORKFLOWS = ROOT / "gateway" / "workflows"
EXPECTED = {
    "mv-video-interpolate-2x-long": ("interpolate_2x", 2),
    "mv-video-upscale-2x-long": ("upscale_2x", 0),
    "mv-video-enhance-2x-long": ("interpolate_upscale_2x", 2),
}


def main():
    for workflow_id, (mode, overlap) in EXPECTED.items():
        graph = json.loads((WORKFLOWS / f"{workflow_id}.json").read_text(encoding="utf-8"))
        config = json.loads((WORKFLOWS / f"{workflow_id}.config.json").read_text(encoding="utf-8"))

        assert graph["1"]["class_type"] == "LoadVideo"
        processor = graph["2"]
        assert processor["class_type"] == "MVLongVideoPostprocess"
        assert processor["inputs"]["video"] == ["1", 0]
        assert processor["inputs"]["mode"] == mode
        assert processor["inputs"]["overlap_frames"] == overlap
        assert processor["inputs"]["chunk_frames"] == 120
        assert processor["inputs"]["target_scale"] == 2.0
        assert graph["3"]["class_type"] == "SaveVideo"
        assert graph["3"]["inputs"]["video"] == ["2", 0]
        assert config["operations"] == ["video_to_video"]
        assert config["fields"] == [
            {
                "id": "video",
                "source": "video",
                "role": "reference_video",
                "node": "1",
                "input": "file",
                "name": "源视频（最长40秒）",
                "type": "video",
                "required": True,
            }
        ]

    print("long video postprocess workflows: PASS")


if __name__ == "__main__":
    main()
