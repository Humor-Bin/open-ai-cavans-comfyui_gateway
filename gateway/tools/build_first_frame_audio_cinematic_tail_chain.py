#!/usr/bin/env python3
import copy
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
WORKFLOW_DIR = ROOT / "gateway" / "workflows"
SOURCE_JSON = WORKFLOW_DIR / "h3-r2v-audio-cinematic-upscaled-source-audio.json"
SOURCE_CONFIG = WORKFLOW_DIR / "h3-r2v-audio-cinematic-upscaled-source-audio.config.json"
OUTPUT_ID = "h3-first-frame-audio-cinematic-tail-chain"
OUTPUT_JSON = WORKFLOW_DIR / f"{OUTPUT_ID}.json"
OUTPUT_CONFIG = WORKFLOW_DIR / f"{OUTPUT_ID}.config.json"


def main():
    workflow = copy.deepcopy(json.loads(SOURCE_JSON.read_text(encoding="utf-8")))
    config = copy.deepcopy(json.loads(SOURCE_CONFIG.read_text(encoding="utf-8")))

    for node_id in ["137", "139", "141", "142", "143", "144", "146", "160", "161", "162", "163", "164", "165", "166"]:
        workflow.pop(node_id, None)

    workflow["300"] = {
        "inputs": {"image": ""},
        "class_type": "LoadImage",
        "_meta": {"title": "加载当前镜首帧", "cnr_id": "comfy-core", "ver": "0.33.0"},
    }

    workflow["136"] = {
        "inputs": {
            "prompt": ["138", 0],
            "width": ["115", 0],
            "height": ["115", 1],
            "length": ["131", 1],
            "clip": ["128", 0],
            "vae": ["119", 0],
            "first_frame": ["300", 0],
        },
        "class_type": "MiniMaxH3ImageToVideo",
        "_meta": {"title": "MiniMax H3 首帧转视频", "cnr_id": "comfy-core", "ver": "0.33.0"},
    }

    workflow["150"] = {
        "inputs": {
            "positive": ["136", 0],
            "latent": ["136", 1],
            "frame_idx": 0,
            "vae": ["119", 0],
            "audio_vae": ["120", 0],
            "audio": ["152", 0],
        },
        "class_type": "MiniMaxH3AddGuide",
        "_meta": {"title": "用当前歌曲片段驱动口型与演唱", "cnr_id": "comfy-core", "ver": "0.33.0"},
    }

    workflow["126"]["inputs"]["conditioning"] = ["150", 0]
    workflow["127"]["inputs"]["unet_name"] = "minimax_h3_fl2va_pruned_int8_convrot.safetensors"
    workflow["145"]["inputs"]["lora_name"] = "minimax/minimax_h3_fl2v_turbo_8step_v1.0_comfyui_bf16.safetensors"
    workflow["145"]["inputs"]["strength_model"] = 0.75
    workflow["200"]["inputs"]["model"] = ["145", 0]
    workflow["200"]["inputs"]["lora_name"] = "minimax/电影感H3-loraV1.0正式版.safetensors"
    workflow["138"]["inputs"]["value"] = ""
    workflow["152"]["inputs"]["audio"] = ""

    config["id"] = OUTPUT_ID
    config["title"] = "MiniMax H3 首帧原声电影级尾帧链"
    config["operations"] = ["image_to_video"]
    config["catalog_status"] = "candidate"
    config["fields"] = [
        {
            "id": "prompt",
            "source": "prompt",
            "node": "138",
            "input": "value",
            "name": "导演提示词",
            "type": "textarea",
            "required": True,
        },
        {
            "id": "first_frame",
            "source": "image",
            "role": "first_frame",
            "order": 0,
            "node": "300",
            "input": "image",
            "name": "当前镜首帧",
            "type": "image",
            "required": True,
        },
        {
            "id": "reference_audio",
            "source": "audio",
            "role": "reference_audio",
            "order": 0,
            "node": "152",
            "input": "audio",
            "name": "当前镜歌曲片段",
            "type": "audio",
            "required": True,
        },
        {
            "id": "aspect_ratio",
            "source": "aspect_ratio",
            "node": "115",
            "input": "aspect_ratio",
            "name": "画面比例",
            "type": "select",
            "default": "9:16 (Portrait Widescreen)",
            "options": [
                "1:1 (Square)",
                "2:3 (Portrait Photo)",
                "3:2 (Photo)",
                "3:4 (Portrait Standard)",
                "4:3 (Standard)",
                "9:16 (Portrait Widescreen)",
                "16:9 (Widescreen)",
                "21:9 (Ultrawide)",
            ],
        },
        {
            "id": "resolution",
            "source": "resolution",
            "node": "115",
            "input": "megapixels",
            "name": "清晰度",
            "type": "select",
            "default": "480p",
            "options": ["480p", "720p", "1080p"],
        },
        {
            "id": "duration",
            "source": "duration",
            "node": "132",
            "input": "value",
            "name": "时长（秒）",
            "type": "number",
            "default": 5,
            "min": 5,
            "max": 15,
            "step": 1,
        },
        {
            "id": "fps",
            "source": "fps",
            "node": "130",
            "input": "fps",
            "name": "帧率",
            "type": "number",
            "default": 24,
            "min": 24,
            "max": 24,
            "step": 1,
        },
        {
            "id": "seed",
            "source": "seed",
            "node": "129",
            "input": "noise_seed",
            "name": "种子",
            "type": "integer",
            "min": 0,
            "max": 9007199254740991,
            "step": 1,
            "random_enabled": True,
        },
    ]

    OUTPUT_JSON.write_text(json.dumps(workflow, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    OUTPUT_CONFIG.write_text(json.dumps(config, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"built {OUTPUT_JSON.name} and {OUTPUT_CONFIG.name}")


if __name__ == "__main__":
    main()
