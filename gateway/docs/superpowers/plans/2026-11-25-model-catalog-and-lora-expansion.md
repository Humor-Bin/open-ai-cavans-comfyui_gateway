# Model Catalog and LoRA Expansion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to execute this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Clean stale model placeholders and add a verified comparison set of image, video, audio, and LoRA-preset models.

**Architecture:** Gateway sidecars remain the source of truth. A candidate/production catalog flag prevents unverified workflows from reaching影策. LoRA presets are separate workflow IDs, so existing影策 protocols need no core changes.

**Tech Stack:** Go 1.25, ComfyUI API Graph, JSON sidecars, Node tooling for one-time blueprint conversion, Docker.

**Spec:** `docs/superpowers/specs/2026-11-25-model-catalog-and-lora-expansion-design.md`

## Global Constraints

- Do not modify影策 backend or web source.
- Do not enable NSFW or provenance-unknown assets.
- Every production workflow must have `compatible=true`, no missing nodes, and no missing models.
- Every production model must complete one real影策 task and be persisted as a影策 resource.
- Candidate workflows must not appear in default Gateway `/models`.
- The worktree has no Git metadata; replace commit steps with test output and source-package checksum verification.

---

### Task 1: Catalog status filtering

**Files:**
- Modify: `internal/comfygateway/types.go`
- Modify: `internal/comfygateway/registry.go`
- Modify: `internal/comfygateway/server.go`
- Test: `internal/comfygateway/registry_test.go`
- Test: `internal/comfygateway/server_test.go`

**Interfaces:**
- Produces: `Workflow.CatalogStatus string` with values `production` and `candidate`.
- Produces: `GET /models?include_candidates=1` includes candidates.
- Produces: `GET /models` excludes candidates.

- [x] **Step 1: Write failing registry test**

Create a sidecar with `"catalog_status":"candidate"` and assert `workflow.CatalogStatus == "candidate"`.

- [x] **Step 2: Run registry test**

Run: `go test ./internal/comfygateway -run TestCatalogStatus -count=1`

Expected: FAIL because the field does not exist.

- [x] **Step 3: Add status field and validation**

Accept only empty, `production`, or `candidate`; empty normalizes to `production`.

- [x] **Step 4: Write failing HTTP filtering test**

Build a registry with one production and one candidate workflow. Assert `/models` returns one and `/models?include_candidates=1` returns two.

- [x] **Step 5: Implement default filtering**

Filter in `handleModels`; keep `/v1/catalog` complete and include `catalogStatus`.

- [x] **Step 6: Run focused and full tests**

Run: `go test ./... -count=1 && go vet ./...`

Expected: PASS.

### Task 2: Convert and add image comparison workflows

**Files:**
- Create: `workflows/z-image-turbo-t2i.json`
- Create: `workflows/z-image-turbo-t2i.config.json`
- Create: `workflows/krea2-turbo-t2i.json`
- Create: `workflows/krea2-turbo-t2i.config.json`
- Create: `workflows/flux1-dev-t2i.json`
- Create: `workflows/flux1-dev-t2i.config.json`
- Create: `workflows/sdxl-juggernaut-t2i.json`
- Create: `workflows/sdxl-juggernaut-t2i.config.json`
- Modify: `deploy/comfyui-model-links.sh`

**Interfaces:**
- Produces image workflows with prompt, width/height or resolution, count, and seed fields.
- Candidate sidecars declare `"catalog_status":"candidate"` until tested.

- [x] **Step 1: Convert official/UI blueprints**

Use the installed ComfyUI `/object_info` and the MIT editor converter to export API Graph JSON. Reject any graph with unknown node classes.

- [x] **Step 2: Add sidecars**

Map prompt, resolution/aspect ratio, count, seed, and output image fields explicitly. Do not use array-index inference.

- [x] **Step 3: Link model files**

Add only the selected SFW model, text encoder, VAE, and checkpoint links. Do not copy weights.

- [x] **Step 4: Run preflight**

Run Gateway with the candidate workflows and verify `/v1/catalog` has no missing nodes or models.

- [x] **Step 5: Run one native generation per workflow**

Expected: valid PNG and non-empty response.

### Task 3: Add Wan video workflows and repair existing placeholders

**Files:**
- Create: `workflows/wan22-t2v.json`
- Create: `workflows/wan22-t2v.config.json`
- Create: `workflows/wan22-i2v.json`
- Create: `workflows/wan22-i2v.config.json`
- Modify: `workflows/wan21-t2v.config.json`
- Modify: `workflows/wan21-i2v.config.json`
- Modify: `deploy/comfyui-model-links.sh`

**Interfaces:**
- `wan21-t2v` and `wan21-i2v` remain production-ready after real generation.
- Wan2.2 workflows remain candidates until pass and enter production only after影策 E2E.

- [x] **Step 1: Generate API Graph from bundled NativeComfy examples**

Use the workflow JSON shipped beside the Wan2.2 model files.

- [x] **Step 2: Declare semantic sidecars**

T2V exposes prompt, aspect ratio, duration, fps, seed; I2V exposes one first frame and the same generation fields.

- [x] **Step 3: Preflight both workflows**

Expected: no missing nodes/models. Record peak VRAM risk.

- [x] **Step 4: Generate and probe one sample per workflow**

Expected: H.264 MP4 with expected dimensions and duration.

- [x] **Step 5: Keep failed Wan2.2 candidate disabled**

If OOM or graph incompatibility repeats, record it and keep it out of production.

### Task 4: Add audio candidate workflows

**Files:**
- Create: `workflows/qwen3-tts-serena.json`
- Create: `workflows/qwen3-tts-serena.config.json`
- Create: `workflows/qwen3-tts-ryan.json`
- Create: `workflows/qwen3-tts-ryan.config.json`
- Create: `workflows/indextts2-voice-clone.json`
- Create: `workflows/indextts2-voice-clone.config.json`
- Modify: `deploy/comfyui-model-links.sh`

**Interfaces:**
- Qwen custom voice fields: prompt, speaker, language, seed.
- IndexTTS2 fields: prompt, instructions, language, speed, optional reference audio.

- [x] **Step 1: Convert workflow UI examples to API Graph**

Use the installed node packages' example workflows and current `/object_info`.

- [x] **Step 2: Link IndexTTS2 model directory**

Create a symlink from `/model/HuggingFace/IndexTeam/IndexTTS-2` into `ComfyUI/models/IndexTTS-2`.

- [x] **Step 3: Preflight**

Expected: no missing custom-node classes or model files.

- [x] **Step 4: Generate Qwen custom voice and IndexTTS2 samples**

Expected: `ffprobe` recognizes non-silent audio and returns duration.

### Task 5: Add LoRA preset workflows

**Files:**
- Create: `workflows/qwen-image-2512-lightning-4step.json`
- Create: `workflows/qwen-image-2512-lightning-4step.config.json`
- Create: `workflows/qwen-image-2512-realism-lora.json`
- Create: `workflows/qwen-image-2512-realism-lora.config.json`
- Create: `workflows/z-image-turbo-photoreal-lora.json`
- Create: `workflows/z-image-turbo-photoreal-lora.config.json`
- Create: `docs/lora.md`
- Modify: `deploy/comfyui-model-links.sh`

**Interfaces:**
- Each LoRA variant is its own model ID and has a fixed `LoraLoaderModelOnly` node.
- Sidecars document trigger words and default strengths.

- [x] **Step 1: Link selected SFW LoRA files**

Use Qwen Lightning, Qwen realism, and Z-Image photoreal LoRA only.

- [x] **Step 2: Create workflow variants**

Insert `LoraLoaderModelOnly` between the base model and sampler.

- [x] **Step 3: Validate and generate**

Use the same prompt/seed as the base model for a side-by-side comparison.

- [x] **Step 4: Document the dynamic-LoRA boundary**

State that arbitrary LoRA selection requires a later Gateway `loras[]` request contract and影策 selector; the first release uses preset workflows.

### Task 6: Reconcile影策 channel models

**Files:**
- Modify through admin API only: `CHANNEL_000001`.

**Interfaces:**
- Consumes Gateway `/models` and explicit capability configs.
- Produces zero `未分类` records.

- [x] **Step 1: Back up PostgreSQL**

Run `/shortdrama/deploy/backup-orchestration-db.sh`.

- [x] **Step 2: Configure the four existing placeholders**

Set display names, capability, protocol, capability config, enabled state, and zero-price fixed request tiers.

- [x] **Step 3: Delete remaining unused placeholders**

Delete only disabled, unconfigured records not referenced by tasks or logical routes.

- [x] **Step 4: Import and configure only passed candidates**

Do not use “import all”.

- [x] **Step 5: Verify public catalog**

Every published model must be `available=true`; no empty capability or protocol may appear.

### Task 7: End-to-end acceptance and documentation

**Files:**
- Modify: `docs/production-baseline.md`
- Modify: `docs/acceptance-results.md`
- Modify: `docs/open-ai-canvas.md`
- Modify: `docs/operations.md`

- [x] **Step 1: Run image E2E per production image model**

Capture task ID, resource ID, dimensions, seed, and latency.

- [x] **Step 2: Run video E2E per production video model**

Capture task ID, codec, dimensions, fps, duration, audio stream, and latency.

- [x] **Step 3: Run audio E2E per production audio model**

Capture task ID, MIME, sample rate, channels, duration, and latency.

- [x] **Step 4: Run final verification**

Run: `go test ./... -count=1 && go vet ./...`

Run: `/shortdrama/comfyui-gateway/deploy/healthcheck.sh`

Expected: all checks pass and every production workflow is compatible.

- [x] **Step 5: Produce source package**

Create a checksummed `comfyui-gateway-production-YYYYMMDD.tar.gz` and copy it to both servers.

Release evidence:

```text
package: comfyui-gateway-production-20261125.tar.gz
gateway binary sha256: ea7410489d542e69115a6bab5790a12615de8e426c04096c001b8baabbf46542
servers: comfyui:/shortdrama/backups, dt-net1:/shortdrama/backups
```
