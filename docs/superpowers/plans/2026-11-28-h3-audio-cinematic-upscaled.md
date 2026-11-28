# H3 Audio Cinematic Upscaled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add and deploy `h3-r2v-audio-cinematic-upscaled`, a 5–15 second H3 video model that accepts character, scene and reference-audio inputs and reuses the eggs cinematic LoRA and latent 2x pipeline.

**Architecture:** Extend the existing eggs workflow generator with one audio-capable candidate that decodes generated audio before latent upscale, applies video-only 2x upscale, and then remuxes video plus original generated audio. Register the workflow through the existing Gateway registry, publish a new `local-comfyui-video` model contract, and validate it through both the Gateway and the internal Canvas platform.

**Tech Stack:** ComfyUI API Graph JSON, Go 1.25 Gateway, Yingce Plugin v2, PostgreSQL, Docker Compose, Python stdlib smoke client, ffprobe.

**Spec:** `docs/superpowers/specs/2026-11-28-h3-audio-cinematic-upscaled-design.md`

## Global Constraints

- The only new workflow ID is `h3-r2v-audio-cinematic-upscaled`.
- Accept 1–9 reference images, 0–1 reference audios, 5–15 seconds and 24 fps.
- Use the eggs `ManualSigmas`, REF2V Turbo LoRA branch, `电影感H3-loraV1.0正式版` at 1.0 and `minimax_h3_latent_upscaler_3d_fp16.safetensors`.
- Decode generated audio from node `125` before upscale; decode video from node `903` after upscale.
- Do not expose arbitrary LoRA names, strengths or workflow node paths to the browser.
- Never silently fall back to a no-LoRA or no-upscale video.
- Preserve all existing uncommitted work. Stage only files owned by the current task.
- Do not restart the Gateway while `activeWorkerTasks > 0`.
- Do not print or commit Gateway tokens, administrator cookies or database passwords.

---

### Task 1: Add the workflow contract test and generate the candidate

**Files:**
- Create: `scripts/test_audio_cinematic_workflow.py`
- Modify: `gateway/tools/generate-eggs-candidates.mjs`
- Create: `gateway/workflows/h3-r2v-audio-cinematic-upscaled.json`
- Create: `gateway/workflows/h3-r2v-audio-cinematic-upscaled.config.json`
- Modify: `gateway/internal/comfygateway/registry_test.go`
- Modify: `gateway/internal/comfygateway/repository_workflows_test.go`

**Interfaces:**
- Consumes: `readWorkflow("h3-r2v-audio")`, `cinematicGraph()`, and the existing `upscaled` graph from `generate-eggs-candidates.mjs`.
- Produces: candidate workflow ID `h3-r2v-audio-cinematic-upscaled` with one required image, nine optional image slots, one optional audio slot and `local-comfyui-video` protocol.

- [ ] **Step 1: Write the failing workflow contract test**

```python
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
        for index, node_id in enumerate(["137", "139", "160", "161", "162", "163", "164", "165", "166"]):
            self.assertEqual(linked_node(h3[f"ref_images.ref_image_{index}"]), node_id)

        self.assertEqual(graph["124"]["class_type"], "ManualSigmas")
        self.assertEqual(graph["200"]["inputs"]["lora_name"], "minimax/电影感H3-loraV1.0正式版.safetensors")
        self.assertEqual(graph["121"]["inputs"]["samples"], ["125", 0])
        self.assertEqual(graph["903"]["class_type"], "MiniMaxH3LatentUpscaleWithModel")
        self.assertEqual(graph["122"]["inputs"]["samples"], ["903", 0])
        self.assertEqual(graph["130"]["inputs"]["images"], ["122", 0])
        self.assertEqual(graph["130"]["inputs"]["audio"], ["121", 0])


if __name__ == "__main__":
    unittest.main()
```

- [ ] **Step 2: Run the test and verify RED**

Run: `python3 scripts/test_audio_cinematic_workflow.py`

Expected: FAIL with `FileNotFoundError` for `h3-r2v-audio-cinematic-upscaled.json`.

- [ ] **Step 3: Extend the generator with the audio cinematic candidate**

Append this block after `writeWorkflow("h3-r2v-cinematic-upscaled", ...)` in `gateway/tools/generate-eggs-candidates.mjs`:

```javascript
const audio = readWorkflow("h3-r2v-audio");
const audioCinematic = clone(upscaled);
audioCinematic["127"].inputs.unet_name = audio["127"].inputs.unet_name;
audioCinematic["128"].inputs.clip_name = audio["128"].inputs.clip_name;
audioCinematic["152"] = clone(audio["152"]);
audioCinematic["136"].inputs = {
  ...audioCinematic["136"].inputs,
  prompt: ["138", 0],
  clip: ["128", 0],
  vae: ["119", 0],
  audio_vae: ["120", 0],
  "ref_audios.ref_audio_0": ["152", 0],
};
audioCinematic["121"].inputs.samples = ["125", 0];
audioCinematic["122"].inputs.samples = ["903", 0];

const audioCinematicFields = r2vFields.map((field) =>
  field.id === "reference_image_2" ? { ...field, required: false } : field,
);
const lastImageIndex = audioCinematicFields.findIndex((field) => field.id === "reference_image_9");
audioCinematicFields.splice(lastImageIndex + 1, 0, {
  id: "reference_audio",
  source: "audio",
  role: "reference_audio",
  order: 0,
  node: "152",
  input: "audio",
  name: "参考音色",
  type: "audio",
});

writeWorkflow("h3-r2v-audio-cinematic-upscaled", audioCinematic, {
  title: "MiniMax H3 音色电影级 + Latent 2x",
  capability: "video",
  protocol: "local-comfyui-video",
  operations: ["reference_to_video"],
  pool: "h3-video",
  catalog_status: "candidate",
  fields: audioCinematicFields,
});
```

- [ ] **Step 4: Generate the workflow files**

Run: `node gateway/tools/generate-eggs-candidates.mjs`

Expected: command exits 0 and creates the JSON and config files named in this task.

- [ ] **Step 5: Add Go registry and binding regression coverage**

Add `"h3-r2v-audio-cinematic-upscaled": {"reference_to_video"}` to the expected map in
`TestRepositoryWorkflowsLoadWithOfficialModelsAndOperations`, and add:

```go
assertWorkflowModel(t, registry, "h3-r2v-audio-cinematic-upscaled", "127", "unet_name", "minimax_h3_ref2va_pruned_int8_convrot.safetensors")
```

Add this test to `repository_workflows_test.go`:

```go
func TestRepositoryAudioCinematicWorkflowPreservesAudioBeforeUpscale(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	workflow, err := registry.Get("h3-r2v-audio-cinematic-upscaled")
	if err != nil {
		t.Fatal(err)
	}
	images := make([]MediaValue, 0, 9)
	for index := 0; index < 9; index++ {
		images = append(images, MediaValue{
			Name:  fmt.Sprintf("reference-%d.png", index+1),
			Role:  "reference_image",
			Order: index,
		})
	}
	graph, err := Bind(workflow, BindValues{
		Prompt: "电影级近景演唱镜头，镜头缓慢推进",
		Images: images,
		Audios: []MediaValue{{Name: "voice.wav", Role: "reference_audio", Order: 0}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	h3 := mustGraphNode(t, graph, "136")["inputs"].(map[string]any)
	if got := graphLinkNode(h3["ref_audios.ref_audio_0"]); got != "152" {
		t.Fatalf("reference audio node = %q, want 152", got)
	}
	audioDecode := mustGraphNode(t, graph, "121")["inputs"].(map[string]any)
	if got := graphLinkNode(audioDecode["samples"]); got != "125" {
		t.Fatalf("audio decode input = %q, want pre-upscale node 125", got)
	}
	videoDecode := mustGraphNode(t, graph, "122")["inputs"].(map[string]any)
	if got := graphLinkNode(videoDecode["samples"]); got != "903" {
		t.Fatalf("video decode input = %q, want upscaled node 903", got)
	}
}
```

- [ ] **Step 6: Run focused tests and verify GREEN**

Run:

```bash
python3 scripts/test_audio_cinematic_workflow.py
docker run --rm -v "$PWD/gateway:/src" -w /src yingce-go-cgo-test:latest \
  /usr/local/go/bin/go test ./internal/comfygateway \
  -run 'TestRepositoryWorkflowsLoadWithOfficialModelsAndOperations|TestRepositoryAudioCinematicWorkflowPreservesAudioBeforeUpscale' \
  -count=1
```

Expected: both commands PASS.

- [ ] **Step 7: Commit the workflow**

```bash
git add scripts/test_audio_cinematic_workflow.py gateway/tools/generate-eggs-candidates.mjs gateway/workflows/h3-r2v-audio-cinematic-upscaled.json gateway/workflows/h3-r2v-audio-cinematic-upscaled.config.json gateway/internal/comfygateway/registry_test.go gateway/internal/comfygateway/repository_workflows_test.go
git commit -m "feat(gateway): h3 audio - 增加电影级镜头工作流"
```

---

### Task 2: Publish the Gateway integration plugin contract

**Files:**
- Create: `gateway/integrations/yingce-comfyui-gateway/manifest_test.py`
- Modify: `gateway/integrations/yingce-comfyui-gateway/manifest.json`
- Modify: `gateway/integrations/yingce-comfyui-gateway/README.md`

**Interfaces:**
- Consumes: `contributes.providers[].videoReferences.models`.
- Produces: plugin version `1.0.2` declaring `h3-r2v-audio-cinematic-upscaled: 9`.

- [ ] **Step 1: Write the failing plugin manifest test**

```python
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
```

- [ ] **Step 2: Run the test and verify RED**

Run: `python3 gateway/integrations/yingce-comfyui-gateway/manifest_test.py`

Expected: FAIL because the plugin version and model mapping are absent.

- [ ] **Step 3: Update the manifest and README**

Change `"version": "1.0.1"` to `"version": "1.0.2"` and add this entry to
`videoReferences.models`:

```json
"h3-r2v-audio-cinematic-upscaled": 9
```

Update the README to state that this model accepts up to nine reference images and
one reference audio, and that the Gateway workflow owns the fixed cinematic LoRA and
latent 2x recipe.

- [ ] **Step 4: Build and verify the plugin package**

Run:

```bash
python3 gateway/integrations/yingce-comfyui-gateway/manifest_test.py
gateway/integrations/yingce-comfyui-gateway/build.sh
unzip -t gateway/dist/yingce-comfyui-gateway.yingce-plugin
sha256sum gateway/dist/yingce-comfyui-gateway.yingce-plugin
```

Expected: test PASS, archive reports no errors, and a new SHA256 is printed without
changing the existing installed package.

- [ ] **Step 5: Commit the plugin source**

```bash
git add gateway/integrations/yingce-comfyui-gateway/manifest_test.py gateway/integrations/yingce-comfyui-gateway/manifest.json gateway/integrations/yingce-comfyui-gateway/README.md
git commit -m "feat(plugin): gateway - 声明 H3 音频电影级模型"
```

---

### Task 3: Deploy the candidate Gateway and prove real generation

**Files:**
- Create: `scripts/smoke_audio_cinematic.py`
- Remote staging: `/srv/open-ai-canvas/deploy/gateway/bin/comfyui-gateway`
- Remote staging: `/srv/open-ai-canvas/deploy/gateway/workflows/h3-r2v-audio-cinematic-upscaled.json`
- Remote staging: `/srv/open-ai-canvas/deploy/gateway/workflows/h3-r2v-audio-cinematic-upscaled.config.json`
- Local acceptance output: `.local/cache/audio-cinematic-acceptance/`

**Interfaces:**
- Consumes: Gateway `POST /v1/tasks`, `GET /v1/tasks/{taskId}`, media data URLs and Bearer auth.
- Produces: a successful candidate task, MP4 file, and `ffprobe` evidence of H.264 video plus AAC audio.

- [ ] **Step 1: Add a reusable Gateway smoke client**

Create `scripts/smoke_audio_cinematic.py` with these behaviors:

```python
#!/usr/bin/env python3

import argparse
import base64
import json
import mimetypes
import os
import time
import urllib.request
from pathlib import Path
from urllib.parse import urlparse


def data_url(path: Path) -> str:
    mime = mimetypes.guess_type(path.name)[0] or "application/octet-stream"
    return f"data:{mime};base64,{base64.b64encode(path.read_bytes()).decode()}"


def request_json(url: str, token: str, body: dict | None = None) -> dict:
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(
        url,
        data=data,
        headers={"Authorization": f"Bearer {token}", "Content-Type": "application/json"},
        method="GET" if body is None else "POST",
    )
    with urllib.request.urlopen(request, timeout=120) as response:
        return json.load(response)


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
    body = {
        "workflowId": args.workflow_id,
        "capability": "video",
        "operation": "reference_to_video",
        "prompt": "电影级人物近景，镜头缓慢推进，肤质真实，浅景深，24fps 稳定运动",
        "images": [
            {
                "name": path.name,
                "dataUrl": data_url(path),
                "role": "reference_image",
                "order": index,
                "mimeType": mimetypes.guess_type(path.name)[0] or "application/octet-stream",
            }
            for index, path in enumerate(args.images)
        ],
        "audios": [] if args.audio is None else [{
            "name": args.audio.name,
            "dataUrl": data_url(args.audio),
            "role": "reference_audio",
            "order": 0,
            "mimeType": mimetypes.guess_type(args.audio.name)[0] or "application/octet-stream",
        }],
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
            parsed = urlparse(outputs[0]["url"])
            download_url = f"{args.gateway_url}{parsed.path}"
            if parsed.query:
                download_url += f"?{parsed.query}"
            with urllib.request.urlopen(download_url, timeout=120) as response:
                args.output.parent.mkdir(parents=True, exist_ok=True)
                args.output.write_bytes(response.read())
            print(json.dumps({"taskId": task_id, "output": str(args.output)}))
            return
        if task["status"] in {"failed", "cancelled"}:
            raise RuntimeError(json.dumps(task, ensure_ascii=False))
        print(json.dumps({key: task.get(key) for key in ("status", "stage", "progress", "queueAhead", "position")}, ensure_ascii=False))
        time.sleep(3)
    raise TimeoutError(task_id)


if __name__ == "__main__":
    main()
```

- [ ] **Step 2: Build and stage the candidate without interrupting a running task**

Run:

```bash
docker run --rm -v "$PWD/gateway:/src" -w /src -e CGO_ENABLED=0 -e GOOS=linux \
  yingce-go-cgo-test:latest /usr/local/go/bin/go build \
  -trimpath -o /tmp/comfyui-gateway-audio-cinematic ./cmd/comfyui-gateway
curl --noproxy '*' -fsS http://10.0.20.36:3000/api/health | jq '.data.activeWorkerTasks'
```

Proceed only when the health query returns `0`. Back up the remote Gateway directory,
copy the binary and two workflow files, then build the image:

```bash
ssh ubuntu@10.0.30.26 'sudo -n tar -C /srv/open-ai-canvas/deploy -czf /srv/open-ai-canvas/backups/gateway-before-audio-cinematic-20261128.tgz gateway'
scp /tmp/comfyui-gateway-audio-cinematic ubuntu@10.0.30.26:/tmp/comfyui-gateway-audio-cinematic
scp gateway/workflows/h3-r2v-audio-cinematic-upscaled*.json ubuntu@10.0.30.26:/tmp/
ssh ubuntu@10.0.30.26 'sudo -n install -m 0755 /tmp/comfyui-gateway-audio-cinematic /srv/open-ai-canvas/deploy/gateway/bin/comfyui-gateway && sudo -n install -m 0644 /tmp/h3-r2v-audio-cinematic-upscaled.json /tmp/h3-r2v-audio-cinematic-upscaled.config.json /srv/open-ai-canvas/deploy/gateway/workflows/ && sudo -n docker build -t open-ai-canvas-comfyui-gateway:audio-cinematic-20261128 /srv/open-ai-canvas/deploy/gateway'
```

- [ ] **Step 3: Verify preflight before restarting**

Run this named preflight container:

```bash
ssh ubuntu@10.0.30.26 'sudo -n docker run -d --rm \
  --name gateway-audio-cinematic-preflight \
  --network open-ai-canvas_default \
  --add-host host.docker.internal:host-gateway \
  --env-file /srv/open-ai-canvas/deploy/gateway.env \
  --entrypoint /usr/local/bin/comfyui-gateway \
  open-ai-canvas-comfyui-gateway:audio-cinematic-20261128 \
  -listen 127.0.0.1:18799 \
  -comfy http://host.docker.internal:18188 \
  -workflows /workflows'
ssh ubuntu@10.0.30.26 'sudo -n docker exec gateway-audio-cinematic-preflight sh -lc '\''wget -qO- --header="Authorization: Bearer $YINGCE_COMFY_GATEWAY_TOKEN" "http://127.0.0.1:18799/v1/catalog?include_candidates=true"'\'' | jq '\''.workflows[] | select(.id == "h3-r2v-audio-cinematic-upscaled") | {id, compatible, missingModels, missingNodeClasses}'\'''
ssh ubuntu@10.0.30.26 'sudo -n docker stop gateway-audio-cinematic-preflight'
```

Expected before stopping: `/v1/catalog?include_candidates=true` returns the new workflow
with `compatible=true`, no missing model files and no missing node classes.

- [ ] **Step 4: Restart the deployed Gateway**

Update `/srv/open-ai-canvas/.env` so `CANVAS_COMFYUI_GATEWAY_IMAGE` is
`open-ai-canvas-comfyui-gateway:audio-cinematic-20261128`, then run:

```bash
ssh ubuntu@10.0.30.26 'cd /srv/open-ai-canvas/deploy && sudo -n docker compose --env-file /srv/open-ai-canvas/.env -f docker-compose.yml up -d --no-deps comfyui-gateway'
```

Expected: container becomes healthy and `/v1/catalog` reports all workflows compatible.

- [ ] **Step 5: Run real one-image and nine-image + audio candidates**

Copy reference files from the existing ComfyUI input directory to a temporary local
acceptance directory, then execute the smoke client against the Gateway container IP:

```bash
mkdir -p .local/cache/audio-cinematic-acceptance
ssh comfyui 'cat /shortdrama/ComfyUI/input/image.png' > .local/cache/audio-cinematic-acceptance/reference-1.png
ssh comfyui 'cat "/shortdrama/ComfyUI/input/audio-1.flac"' > .local/cache/audio-cinematic-acceptance/voice.flac
python3 scripts/smoke_audio_cinematic.py \
  --gateway-url http://172.18.0.2:8799 \
  --images .local/cache/audio-cinematic-acceptance/reference-1.png \
  --audio .local/cache/audio-cinematic-acceptance/voice.flac \
  --output .local/cache/audio-cinematic-acceptance/audio-cinematic.mp4
```

For the nine-image contract, duplicate the validated image with distinct filenames and
pass all nine paths through `--images`. The Gateway must accept them and return a task.

- [ ] **Step 6: Verify media streams**

Run:

```bash
ffprobe -v error -show_entries stream=index,codec_name,codec_type,width,height,r_frame_rate \
  -of json .local/cache/audio-cinematic-acceptance/audio-cinematic.mp4 | jq .
```

Expected: one H.264 video stream at 24 fps, one AAC audio stream, and dimensions equal
to twice the 16:9 base sampling size.

- [ ] **Step 7: Commit the smoke client and container metadata**

```bash
git add scripts/smoke_audio_cinematic.py operations/production-state.json
git commit -m "test(gateway): h3 audio - 增加真实生成冒烟验收"
```

---

### Task 4: Compare against the eggs cinematic baseline

**Files:**
- Modify: `gateway/docs/acceptance-results.md`
- Modify: `gateway/docs/production-baseline.md`
- Local evidence: `.local/cache/audio-cinematic-acceptance/`

**Interfaces:**
- Consumes: `h3-r2v-cinematic-upscaled` and `h3-r2v-audio-cinematic-upscaled` using the same images, prompt, seed and base resolution.
- Produces: stream metadata, three-frame contact sheet, full videos and a documented quality verdict.

- [ ] **Step 1: Generate the eggs baseline with identical visual inputs**

Submit `h3-r2v-cinematic-upscaled` through the same Gateway with the same reference
images, prompt, seed, duration, ratio and `480p` base sampling. Save the result as
`.local/cache/audio-cinematic-acceptance/eggs-baseline.mp4`.

Use `--workflow-id h3-r2v-cinematic-upscaled` and omit `--audio`:

```bash
python3 scripts/smoke_audio_cinematic.py \
  --gateway-url http://172.18.0.2:8799 \
  --workflow-id h3-r2v-cinematic-upscaled \
  --images .local/cache/audio-cinematic-acceptance/reference-1.png \
  --output .local/cache/audio-cinematic-acceptance/eggs-baseline.mp4
```

- [ ] **Step 2: Build directly comparable evidence**

Run:

```bash
for video in eggs-baseline audio-cinematic; do
  for second in 0 2 4; do
    ffmpeg -y -ss "$second" -i ".local/cache/audio-cinematic-acceptance/$video.mp4" \
      -frames:v 1 ".local/cache/audio-cinematic-acceptance/$video-$second.png"
  done
done
ffmpeg -y \
  -i .local/cache/audio-cinematic-acceptance/eggs-baseline-0.png \
  -i .local/cache/audio-cinematic-acceptance/eggs-baseline-2.png \
  -i .local/cache/audio-cinematic-acceptance/eggs-baseline-4.png \
  -i .local/cache/audio-cinematic-acceptance/audio-cinematic-0.png \
  -i .local/cache/audio-cinematic-acceptance/audio-cinematic-2.png \
  -i .local/cache/audio-cinematic-acceptance/audio-cinematic-4.png \
  -filter_complex \
  "[0:v][1:v][2:v]hstack=inputs=3[top];[3:v][4:v][5:v]hstack=inputs=3[bottom];[top][bottom]vstack=inputs=2[out]" \
  -map "[out]" .local/cache/audio-cinematic-acceptance/contact-sheet.png
```

The first row is the eggs baseline and the second row is the new model.

- [ ] **Step 3: Record exact task and stream facts**

Add a section to `gateway/docs/acceptance-results.md` containing:

- Both task IDs.
- Both output filenames and SHA256 hashes.
- Width, height, duration, frame rate and audio codec for both.
- Confirmation that the new model contains the cinematic LoRA and latent 2x nodes.
- A note that the base model differs from eggs REF2V and user review is required for
  the final cinematic judgement.

Update `gateway/docs/production-baseline.md` with the new candidate and served channel
contract after Task 5 succeeds.

- [ ] **Step 4: Inspect the contact sheet**

Open `.local/cache/audio-cinematic-acceptance/contact-sheet.png` and verify the new
output has no resolution collapse, severe color shift, frame corruption, missing
audio or obvious loss of skin and set detail.

- [ ] **Step 5: Enforce the quality gate**

If the media contract fails or the visual comparison shows an unacceptable regression,
do not publish `MODEL_000090`. Restore `CANVAS_COMFYUI_GATEWAY_IMAGE` to
`open-ai-canvas-comfyui-gateway:music-models-20261128`, recreate only the Gateway
container from the backed-up image tag, and keep the new model disabled.

- [ ] **Step 6: Commit the acceptance evidence**

```bash
git add gateway/docs/acceptance-results.md gateway/docs/production-baseline.md
git commit -m "docs(gateway): h3 audio - 记录电影级画质验收"
```

---

### Task 5: Publish the model and run platform E2E

**Files:**
- Create: `operations/deploy/intranet/sql/2026-11-28-audio-cinematic-model.sql`
- Modify: `platform/docs/local-comfyui/model-workflow-contract-matrix.md`
- Modify: `platform/docs/local-comfyui/execution-log.md`

**Interfaces:**
- Consumes: plugin SHA256 from Task 2, workflow from Task 1 and deployed Gateway from Task 3.
- Produces: `CHANNEL_000001/MODEL_000090/h3-r2v-audio-cinematic-upscaled` with `available=true`.

- [ ] **Step 1: Upload and activate the rebuilt Gateway plugin**

Use the authenticated administrator cookie from the protected local secrets directory:

```bash
curl --noproxy '*' -fsS \
  -b "$CANVAS_ADMIN_COOKIE_FILE" \
  -H 'Origin: http://10.0.20.36:3000' \
  -F 'file=@gateway/dist/yingce-comfyui-gateway.yingce-plugin' \
  http://10.0.20.36:3000/api/plugins | jq '.data.plugin | {manifest: .manifest.id, version: .manifest.version, sha256, status}'
```

Capture the returned `sha256` in the protected deployment shell only. Do not write it
to logs containing credentials.

- [ ] **Step 2: Create the repeatable channel model SQL**

Create `operations/deploy/intranet/sql/2026-11-28-audio-cinematic-model.sql` with an
idempotent upsert cloned from `MODEL_000085`. It must set:

```sql
INSERT INTO channel_models (
  id, channel_id, model_key, provider_model_key, display_name, channel_label,
  tags, description, sort_order, icon, capability, protocol, protocol_release,
  billing_mode, unit_price_microcredits, price_configured, price_version, enabled,
  capability_config_json, capability_version, catalog_model_key,
  reference_video_billing, created_at, updated_at
)
VALUES (
  'MODEL_000090', 'CHANNEL_000001',
  'h3-r2v-audio-cinematic-upscaled', 'h3-r2v-audio-cinematic-upscaled',
  'MiniMax H3 音色电影级 + Latent 2x', '',
  '[]', '1–9 张参考图、可选参考音色、电影感 H3 LoRA 与 latent 2x，5–15 秒、24 fps',
  0, '', 'video', 'local-comfyui-video', :'plugin_sha256',
  'per_call', 0, true, 1, true,
  '{"version":1,"video":{"references":{"promptMaxChars":8000,"minImages":1,"maxImages":9,"maxImageBytes":31457280,"minVideos":0,"maxVideos":0,"minAudios":0,"maxAudios":1,"maxAudioBytes":15728640,"maxAudioDurationSeconds":15},"duration":{"selection":"range","min":5,"max":15,"step":1,"default":5},"ratios":["1:1","2:3","3:2","3:4","4:3","9:16","16:9","21:9"],"defaultRatio":"9:16","resolutions":["480p","720p","1080p"],"defaultResolution":"480p","generateAudio":{"supported":true,"default":true},"watermark":{"supported":false,"default":false},"operations":["reference_to_video"],"defaultOperation":"reference_to_video"}}',
  1, '', false, now(), now()
)
ON CONFLICT (id) DO UPDATE SET
  display_name = EXCLUDED.display_name,
  description = EXCLUDED.description,
  enabled = true,
  protocol = EXCLUDED.protocol,
  protocol_release = EXCLUDED.protocol_release,
  capability_config_json = EXCLUDED.capability_config_json,
  capability_version = channel_models.capability_version + 1,
  updated_at = now();
```

The final SQL must also set `enabled = true` and must not change `MODEL_000085`.

- [ ] **Step 3: Back up and apply the channel model**

Run:

```bash
ssh ubuntu@10.0.30.26 'sudo -n docker exec open-ai-canvas-postgres pg_dump -U open_ai_canvas -d open_ai_canvas -t channel_models > /srv/open-ai-canvas/backups/channel_models-before-audio-cinematic-20261128.sql'
```

Copy the SQL to the VM and execute it with `plugin_sha256` supplied as a psql variable.
Then restart only the backend after confirming `activeWorkerTasks` is zero, so the
channel capability cache reloads the new row.

- [ ] **Step 4: Verify the model catalog and public health**

Run with the authenticated account:

```bash
curl --noproxy '*' -fsS -b "$CANVAS_ADMIN_COOKIE_FILE" \
  http://10.0.20.36:3000/api/model-catalog |
  jq '.data.models[] | select(.modelKey == "h3-r2v-audio-cinematic-upscaled") | {id, modelKey, available, protocol}'
curl --noproxy '*' -fsS http://10.0.20.36:3000/api/health | jq '{ready:.data.ready,activeWorkerTasks:.data.activeWorkerTasks}'
curl --noproxy '*' -fsS http://39.97.254.223:3100/api/health | jq '{ready:.data.ready,activeWorkerTasks:.data.activeWorkerTasks}'
```

Expected: model exists with `available=true`, and both health endpoints report ready.

- [ ] **Step 5: Run a real platform task**

Using the authenticated internal canvas, select
`MODEL_000090` / `h3-r2v-audio-cinematic-upscaled`, attach two character/scene images
and one reference audio, use a 5-second 16:9 480p request, and submit.

Verify:

- Queue position and stage update without manual refresh.
- Progress remains visible during execution.
- The task completes successfully.
- The persisted result is an MP4 with H.264 video and AAC audio.
- The result plays from the internal platform and the public FRP endpoint.

- [ ] **Step 6: Verify stop behavior**

Submit a 15-second 1080p request, wait until it is processing, and use the visible stop
action. Verify the platform reaches `cancelled`, the Gateway cancel endpoint succeeds,
and ComfyUI queue `running` and `pending` both return to zero.

- [ ] **Step 7: Synchronize documentation and production state**

Update:

- `platform/docs/local-comfyui/model-workflow-contract-matrix.md`
- `platform/docs/local-comfyui/execution-log.md`
- `operations/production-state.json`

Record the Gateway image tag, plugin version and SHA256, model ID, real task IDs,
result resource IDs, media metadata, health checks and rollback image tag.

- [ ] **Step 8: Run final verification and commit**

Run:

```bash
python3 scripts/test_audio_cinematic_workflow.py
python3 gateway/integrations/yingce-comfyui-gateway/manifest_test.py
docker run --rm -v "$PWD/gateway:/src" -w /src yingce-go-cgo-test:latest \
  /usr/local/go/bin/go test ./... -count=1
curl --noproxy '*' -fsS http://10.0.20.36:3000/api/health | jq '.data.ready'
curl --noproxy '*' -fsS http://39.97.254.223:3100/api/health | jq '.data.ready'
```

Expected: all tests PASS, both health values are `true`, and active tasks return to zero.

Commit only task-owned files:

```bash
git add operations/deploy/intranet/sql/2026-11-28-audio-cinematic-model.sql platform/docs/local-comfyui/model-workflow-contract-matrix.md platform/docs/local-comfyui/execution-log.md operations/production-state.json
git commit -m "feat(channel): h3 audio - 上线电影级音频镜头模型"
```
