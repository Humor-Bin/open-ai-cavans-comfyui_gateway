#!/usr/bin/env python3
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
WORKFLOW_DIR = ROOT / "gateway" / "workflows"
OUTPUT_ID = "h3-mv-audio-spine-multishot"
OUTPUT_JSON = WORKFLOW_DIR / f"{OUTPUT_ID}.json"
OUTPUT_CONFIG = WORKFLOW_DIR / f"{OUTPUT_ID}.config.json"

ASPECT_RATIOS = [
    "1:1 (Square)",
    "2:3 (Portrait Photo)",
    "3:2 (Photo)",
    "3:4 (Portrait Standard)",
    "4:3 (Standard)",
    "9:16 (Portrait Widescreen)",
    "16:9 (Widescreen)",
    "21:9 (Ultrawide)",
]


def main():
    workflow = {
        "100": {
            "inputs": {
                "unet_name": "minimax_h3_ref2va_pruned_int8_convrot.safetensors",
                "weight_dtype": "default",
            },
            "class_type": "UNETLoader",
            "_meta": {"title": "MiniMax H3 REF2VA", "cnr_id": "comfy-core"},
        },
        "101": {
            "inputs": {
                "clip_name": "qwen3vl_32b_minimax_h3_int4_convrot.safetensors",
                "type": "minimax",
                "device": "default",
            },
            "class_type": "CLIPLoader",
            "_meta": {"title": "MiniMax H3 Text Encoder", "cnr_id": "comfy-core"},
        },
        "102": {
            "inputs": {"vae_name": "minimax_h3_video_vae_fp16.safetensors"},
            "class_type": "VAELoader",
            "_meta": {"title": "H3 Video VAE", "cnr_id": "comfy-core"},
        },
        "103": {
            "inputs": {"vae_name": "minimax_h3_audio_vae_fp32.safetensors"},
            "class_type": "VAELoader",
            "_meta": {"title": "H3 Audio VAE", "cnr_id": "comfy-core"},
        },
        "104": {
            "inputs": {
                "lora_name": "minimax/minimax_h3_ref2v_turbo_4step_v0.1_comfyui_bf16.safetensors",
                "strength_model": 1,
                "model": ["100", 0],
            },
            "class_type": "LoraLoaderModelOnly",
            "_meta": {"title": "H3 REF2V Turbo", "cnr_id": "comfy-core"},
        },
        "105": {
            "inputs": {
                "lora_name": "minimax/电影感H3-loraV1.0正式版.safetensors",
                "strength_model": 1,
                "model": ["104", 0],
            },
            "class_type": "LoraLoaderModelOnly",
            "_meta": {"title": "电影感 H3 LoRA", "cnr_id": "comfy-core"},
        },
        "110": {
            "inputs": {
                "aspect_ratio": "9:16 (Portrait Widescreen)",
                "megapixels": 0.4,
                "multiple": 32,
            },
            "class_type": "ResolutionSelector",
            "_meta": {"title": "画幅与分辨率", "cnr_id": "comfy-core"},
        },
        "111": {
            "inputs": {"value": 35.0},
            "class_type": "PrimitiveFloat",
            "_meta": {"title": "MV 时长", "cnr_id": "comfy-core"},
        },
        "112": {
            "inputs": {
                # Five shots, each on H3's 17k+5 frame grid. The result is
                # rounded up, then the joined master is trimmed to the exact
                # requested duration below.
                "expression": "5 + 17 * max(1, ceil((a * 24 / 5 - 5) / 17))",
                "values.a": ["111", 0],
            },
            "class_type": "ComfyMathExpression",
            "_meta": {"title": "每镜帧数", "cnr_id": "comfy-core"},
        },
        "113": {
            "inputs": {"value": ""},
            "class_type": "PrimitiveStringMultiline",
            "_meta": {"title": "五镜分镜脚本", "cnr_id": "comfy-core"},
        },
        "114": {
            "inputs": {"value": 261662374822964},
            "class_type": "PrimitiveInt",
            "_meta": {"title": "随机种子", "cnr_id": "comfy-core"},
        },
        "115": {
            "inputs": {"value": 5},
            "class_type": "PrimitiveInt",
            "_meta": {"title": "固定五镜", "cnr_id": "comfy-core"},
        },
        "116": {
            "inputs": {
                "expression": "max(1, round(a * 24))",
                "values.a": ["111", 0],
            },
            "class_type": "ComfyMathExpression",
            "_meta": {"title": "精确输出帧数", "cnr_id": "comfy-core"},
        },
        "120": {
            "inputs": {"image": ""},
            "class_type": "LoadImage",
            "_meta": {"title": "角色/场景参考图 1", "cnr_id": "comfy-core"},
        },
        "121": {
            "inputs": {"image": ""},
            "class_type": "LoadImage",
            "_meta": {"title": "角色/场景参考图 2", "cnr_id": "comfy-core"},
        },
        "122": {
            "inputs": {"image": ["121", 0], "amount": 49},
            "class_type": "RepeatImageBatch",
            "_meta": {"title": "场景图转 2 秒静态参考", "cnr_id": "comfy-core"},
        },
        "130": {
            "inputs": {"audio": ""},
            "class_type": "LoadAudio",
            "_meta": {"title": "加载 MV 歌曲", "cnr_id": "comfy-core"},
        },
        "131": {
            "inputs": {
                "audio": ["130", 0],
                "start_index": 0.0,
                "duration": ["111", 0],
            },
            "class_type": "TrimAudioDuration",
            "_meta": {"title": "精确裁到 MV 时长", "cnr_id": "comfy-core"},
        },
        "132": {
            "inputs": {
                "sigmas": "1, .9882, .973, .9524, .9231, .878, .8, .6316, .4737, .1579, 0"
            },
            "class_type": "ManualSigmas",
            "_meta": {"title": "电影级 10 区间 Sigma", "cnr_id": "comfy-core"},
        },
        "133": {
            "inputs": {
                "model": ["105", 0],
                "clip": ["101", 0],
                "video_vae": ["102", 0],
                "audio_vae": ["103", 0],
                "script": ["113", 0],
                "shot_count": ["115", 0],
                "width": ["110", 0],
                "height": ["110", 1],
                "frames_per_shot": ["112", 1],
                "seed": ["114", 0],
                "steps": 10,
                "seed_per_shot": True,
                "memory_frames": 0,
                "anchor_frames": 1,
                "guide_audio": ["131", 0],
                "reference_images": ["120", 0],
                "reference_video": ["122", 0],
                "sampler_name": "er_sde",
                "scheduler": "beta",
                "bank_pinned": 1,
                "chain_gain_control": "flatten",
                "continuity": "cut",
                "bank_clip_frames": 22,
                "color_level": "off",
                "join_anchor_noise": 0.0,
                "join_blend": False,
                "handoff_release": 0.3,
                "bank_ref_noise": 0.0,
                "end_anchor": False,
                "join_fx": "off",
                "audio_lock": False,
                "handoff_taper": 0,
                "handoff_depth": "block",
                "self_anchor_voice": False,
                "reference_image_size": "match",
                "preview_first_shot": False,
                "output_scale": 1.0,
                "save_every_shot": False,
                "upscale_model_name": "(H3 latent x2)",
                "master_normalize": "luma+contrast",
                "pin_frames": "22",
                "pin_noise": 0.05,
                "pin_renorm": True,
                "reference_subjects": "",
                "low_ram_master": False,
                "audio_pin_frames": 0,
                "sigmas": ["132", 0],
            },
            "class_type": "H3MultishotMemorySampler",
            "_meta": {"title": "整曲音频脊柱多镜采样", "cnr_id": "h3-multishot"},
        },
        "134": {
            "inputs": {
                "image": ["133", 0],
                "batch_index": 0,
                "length": ["116", 1],
            },
            "class_type": "ImageFromBatch",
            "_meta": {"title": "裁到精确时长", "cnr_id": "comfy-core"},
        },
        "140": {
            "inputs": {
                "fps": 24,
                "bit_depth": 8,
                "color_space": "sRGB",
                "codec": "none",
                "images": ["134", 0],
                "audio": ["131", 0],
            },
            "class_type": "CreateVideo",
            "_meta": {"title": "原始歌曲封装", "cnr_id": "comfy-core"},
        },
        "141": {
            "inputs": {
                "filename_prefix": "video/MiniMax_H3_MV_Audio_Spine",
                "format": "auto",
                "format.codec": "auto",
                "codec": "auto",
                "video": ["140", 0],
            },
            "class_type": "SaveVideo",
            "_meta": {"title": "保存 MV", "cnr_id": "comfy-core"},
        },
    }

    config = {
        "id": OUTPUT_ID,
        "title": "MiniMax H3 全曲音频脊柱多镜 MV",
        "capability": "video",
        "protocol": "local-comfyui-video",
        "operations": ["reference_to_video"],
        "pool": "h3-video",
        "catalog_status": "candidate",
        "fields": [
            {
                "id": "prompt",
                "source": "prompt",
                "node": "113",
                "input": "value",
                "name": "五镜分镜脚本（用 --- 分隔）",
                "type": "textarea",
                "required": True,
            },
            {
                "id": "reference_image_1",
                "source": "image",
                "role": "reference_image",
                "order": 0,
                "node": "120",
                "input": "image",
                "name": "角色/场景参考图 1",
                "type": "image",
                "required": True,
            },
            {
                "id": "reference_image_2",
                "source": "image",
                "role": "reference_image",
                "order": 1,
                "node": "121",
                "input": "image",
                "name": "角色/场景参考图 2",
                "type": "image",
                "required": True,
            },
            {
                "id": "reference_audio",
                "source": "audio",
                "role": "reference_audio",
                "order": 0,
                "node": "130",
                "input": "audio",
                "name": "整段歌曲（30–40 秒）",
                "type": "audio",
                "required": True,
            },
            {
                "id": "aspect_ratio",
                "source": "aspect_ratio",
                "node": "110",
                "input": "aspect_ratio",
                "name": "画面比例",
                "type": "select",
                "default": "9:16 (Portrait Widescreen)",
                "options": ASPECT_RATIOS,
            },
            {
                "id": "resolution",
                "source": "resolution",
                "node": "110",
                "input": "megapixels",
                "name": "清晰度（再经 latent x2）",
                "type": "select",
                "default": "480p",
                "options": ["480p", "720p", "1080p"],
            },
            {
                "id": "duration",
                "source": "duration",
                "node": "111",
                "input": "value",
                "name": "MV 时长（秒）",
                "type": "number",
                "default": 35.0,
                "min": 30,
                "max": 40,
                "step": 1,
            },
            {
                "id": "seed",
                "source": "seed",
                "node": "114",
                "input": "value",
                "name": "种子",
                "type": "integer",
                "min": 0,
                "max": 9007199254740991,
                "step": 1,
                "random_enabled": True,
            },
        ],
    }

    OUTPUT_JSON.write_text(
        json.dumps(workflow, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    OUTPUT_CONFIG.write_text(
        json.dumps(config, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(f"built {OUTPUT_JSON.name} and {OUTPUT_CONFIG.name}")


if __name__ == "__main__":
    main()
