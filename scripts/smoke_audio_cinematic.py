#!/usr/bin/env python3
"""Submit and download an audio-cinematic Gateway task."""

from __future__ import annotations

import argparse
import base64
import json
import mimetypes
import os
import time
import urllib.error
import urllib.request
from pathlib import Path
from urllib.parse import urlparse


def data_url(path: Path) -> str:
    mime = mimetypes.guess_type(path.name)[0] or "application/octet-stream"
    return f"data:{mime};base64,{base64.b64encode(path.read_bytes()).decode()}"


def media(path: Path, role: str, order: int) -> dict[str, object]:
    return {
        "dataUrl": data_url(path),
        "role": role,
        "order": order,
        "mimeType": mimetypes.guess_type(path.name)[0] or "application/octet-stream",
    }


def request_json(url: str, token: str, body: dict[str, object] | None = None) -> dict:
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(
        url,
        data=data,
        headers={
            "Authorization": f"Bearer {token}",
            "Content-Type": "application/json",
        },
        method="GET" if body is None else "POST",
    )
    try:
        with urllib.request.urlopen(request, timeout=120) as response:
            return json.load(response)
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"HTTP {error.code}: {body}") from error


def download_output(base_url: str, source_url: str, output: Path) -> None:
    parsed = urlparse(source_url)
    download_url = f"{base_url}{parsed.path}"
    if parsed.query:
        download_url += f"?{parsed.query}"
    with urllib.request.urlopen(download_url, timeout=120) as response:
        output.parent.mkdir(parents=True, exist_ok=True)
        output.write_bytes(response.read())


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--gateway-url", required=True)
    parser.add_argument("--workflow-id", default="h3-r2v-audio-cinematic-upscaled")
    parser.add_argument("--images", nargs="+", required=True, type=Path)
    parser.add_argument("--audio", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--seed", type=int, default=261662374822964)
    args = parser.parse_args()

    token = os.environ["YINGCE_COMFY_GATEWAY_TOKEN"]
    body: dict[str, object] = {
        "workflowId": args.workflow_id,
        "capability": "video",
        "operation": "reference_to_video",
        "prompt": "电影级人物近景，镜头缓慢推进，肤质真实，浅景深，24fps 稳定运动",
        "images": [
            media(path, "reference_image", index)
            for index, path in enumerate(args.images)
        ],
        "audios": [] if args.audio is None else [media(args.audio, "reference_audio", 0)],
        "duration": 5,
        "aspectRatio": "16:9",
        "resolution": "480p",
        "fps": 24,
        "seed": args.seed,
    }
    created = request_json(f"{args.gateway_url}/v1/tasks", token, body)
    task_id = created["taskId"]
    deadline = time.time() + 1800
    while time.time() < deadline:
        task = request_json(f"{args.gateway_url}/v1/tasks/{task_id}", token)
        if task["status"] == "succeeded":
            outputs = task.get("outputs") or []
            if not outputs:
                raise RuntimeError("task succeeded without outputs")
            download_output(args.gateway_url, outputs[0]["url"], args.output)
            print(json.dumps({"taskId": task_id, "output": str(args.output)}))
            return
        if task["status"] in {"failed", "cancelled"}:
            raise RuntimeError(json.dumps(task, ensure_ascii=False))
        print(
            json.dumps(
                {
                    key: task.get(key)
                    for key in (
                        "status",
                        "stage",
                        "progress",
                        "queueAhead",
                        "position",
                    )
                },
                ensure_ascii=False,
            ),
            flush=True,
        )
        time.sleep(3)
    raise TimeoutError(task_id)


if __name__ == "__main__":
    main()
