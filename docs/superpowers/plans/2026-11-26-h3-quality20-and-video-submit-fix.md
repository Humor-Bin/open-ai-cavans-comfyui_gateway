# H3 20-Step Quality Presets and Video Submission Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add reproducible 20-step H3 quality presets for stable video generation and make the creation composer explain and correctly handle video reference requirements.

**Architecture:** Keep fast 4/8-step models unchanged and publish fixed 20-step candidates through Gateway workflow sidecars. Preserve the existing creation flow; extract its submit-readiness calculation into a pure helper so required image/video/audio counts have regression coverage.

**Tech Stack:** ComfyUI API Graph JSON, Gateway workflow sidecars, TypeScript, React 19, Bun tests, Go Gateway.

**Spec:** `docs/model-step-contract.md`

## Global Constraints

- Do not expose arbitrary `steps` to browser requests.
- Do not overwrite fast production workflows when adding quality presets.
- Use the same prompt, seed, duration, ratio, and resolution when comparing quality tiers.
- A disabled submit button must expose the actual missing-reference reason.
- Never auto-route a user-selected model to a different product without an explicit choice.

---

### Task 1: Add H3 20-step Gateway workflows

**Files:**
- Create: `gateway/workflows/h3-t2v-quality20.json`
- Create: `gateway/workflows/h3-t2v-quality20.config.json`
- Create: `gateway/workflows/h3-i2v-quality20.json`
- Create: `gateway/workflows/h3-i2v-quality20.config.json`
- Create: `gateway/workflows/h3-r2v-quality20.json`
- Create: `gateway/workflows/h3-r2v-quality20.config.json`
- Test: `scripts/test_quality_workflows.py`

**Interfaces:**
- Consumes: existing H3 workflow field bindings and model paths.
- Produces: candidate workflow IDs accepted by `/v1/catalog`.

- [ ] Write a test that requires exactly 20 basic-scheduler steps, Turbo disabled, and the expected media references.
- [ ] Run the test and confirm the new workflow IDs are missing.
- [ ] Clone the existing H3 graphs, disable the Turbo switch, and publish 20-step candidate sidecars.
- [ ] Run the test and the existing workflow-step report.

### Task 2: Add Cinematic 20-step candidate

**Files:**
- Create: `gateway/workflows/h3-r2v-cinematic-quality20.json`
- Create: `gateway/workflows/h3-r2v-cinematic-quality20.config.json`
- Modify: `scripts/test_quality_workflows.py`

**Interfaces:**
- Consumes: base H3 R2V model, cinematic LoRA, and existing reference-image bindings.
- Produces: a 20-step BasicScheduler candidate without arbitrary ManualSigmas.

- [ ] Extend the failing test to require a 20-step Cinematic candidate with the cinematic LoRA active.
- [ ] Run it and confirm RED.
- [ ] Create the workflow by wiring the base model through the cinematic LoRA to scheduler and guider.
- [ ] Run it and confirm GREEN.

### Task 3: Make video submit readiness explicit

**Files:**
- Create: `web/src/pages/create/creation-submit-readiness.ts`
- Create: `web/test/creation-submit-readiness.test.ts`
- Modify: `web/src/pages/create/creation-workspace.tsx`

**Interfaces:**
- Consumes: current mode, prompt, interaction state, attachment counts, model requirements, and settings errors.
- Produces: `{ canSubmit, reason }`, where `reason` always states missing prompt, missing image/video/audio, or settings incompatibility.

- [ ] Add failing tests for 1-image I2V, 1-of-2 R2V, image-only multimodal, and missing prompt.
- [ ] Run the tests and confirm they fail because the helper does not exist.
- [ ] Implement the helper and use its result for disabled state, title, and visible alert.
- [ ] Run the focused tests and production TypeScript build.

### Task 4: Synchronize contracts, deploy, and verify

**Files:**
- Modify: `docs/model-step-contract.md`
- Modify: `platform/docs/local-comfyui/model-workflow-contract-matrix.md`
- Modify: `platform/docs/local-comfyui/execution-log.md`
- Modify: `contracts/gateway-catalog.json`
- Modify: `SOURCE_MANIFEST.sha256`

- [ ] Export Gateway contracts and synchronize model/channel metadata.
- [ ] Preflight all Gateway workflows.
- [ ] Deploy Gateway workflow files and the updated web build.
- [ ] Run one real 20-step H3 smoke task.
- [ ] Verify the creation page shows a precise reason for insufficient references and enables valid single-image I2V.
