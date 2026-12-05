#!/usr/bin/env python3
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
WORKFLOW_DIR = ROOT / "gateway" / "workflows"

MODELS = {
    "mv-video-interpolate-2x-long": {
        "title": "视频处理｜长视频分块补帧 2x",
        "mode": "interpolate_2x",
        "overlap_frames": 2,
    },
    "mv-video-upscale-2x-long": {
        "title": "视频处理｜长视频分块超分 2x",
        "mode": "upscale_2x",
        "overlap_frames": 0,
    },
    "mv-video-enhance-2x-long": {
        "title": "视频处理｜长视频分块补帧+超分 2x",
        "mode": "interpolate_upscale_2x",
        "overlap_frames": 2,
    },
}


def build_workflow(workflow_id, spec):
    return {
        "1": {
            "class_type": "LoadVideo",
            "inputs": {"file": ""},
            "_meta": {"title": "源视频", "cnr_id": "comfy-core"},
        },
        "2": {
            "class_type": "MVLongVideoPostprocess",
            "inputs": {
                "video": ["1", 0],
                "mode": spec["mode"],
                "interp_model_name": "film_net_fp16.safetensors",
                "upscale_model_name": "OmniSR_X4_DIV2K.safetensors",
                "chunk_frames": 120,
                "overlap_frames": spec["overlap_frames"],
                "target_scale": 2.0,
                "crf": 18,
            },
            "_meta": {"title": spec["title"], "cnr_id": "mv-long-video-postprocess"},
        },
        "3": {
            "class_type": "SaveVideo",
            "inputs": {
                "filename_prefix": f"yingce/{workflow_id}",
                "format": "auto",
                "format.codec": "auto",
                "codec": "auto",
                "video": ["2", 0],
            },
            "_meta": {"title": "保存处理结果", "cnr_id": "comfy-core"},
        },
    }


def build_config(workflow_id, spec):
    return {
        "id": workflow_id,
        "title": spec["title"],
        "capability": "video",
        "protocol": "local-comfyui-video",
        "operations": ["video_to_video"],
        "pool": "video",
        "catalog_status": "candidate",
        "fields": [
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
        ],
    }


def main():
    for workflow_id, spec in MODELS.items():
        (WORKFLOW_DIR / f"{workflow_id}.json").write_text(
            json.dumps(build_workflow(workflow_id, spec), ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
        (WORKFLOW_DIR / f"{workflow_id}.config.json").write_text(
            json.dumps(build_config(workflow_id, spec), ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
    print(f"built {len(MODELS)} long-video postprocess workflows")


if __name__ == "__main__":
    main()
