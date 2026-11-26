# Compshare MiniMax H3 Standalone Plugin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build and package an independent Compshare MiniMax H3 plugin with video, image, and IndexTTS Provider contracts.

**Architecture:** One `.yingce-plugin` package contains three declarative Providers sharing one Base URL and secret. Video is fully executable with URL/Data URL media. Image and audio are safe partial integrations that reject reference-asset flows until the host adds multi-step upload support.

**Tech Stack:** `yingce.plugin/v2` JSON Manifest, Node.js package contract tests, ZIP plugin packaging.

**Spec:** `docs/superpowers/specs/2026-11-26-compshare-minimax-h3-plugin-design.md`

## Global Constraints

- Do not modify backend, web, Compose, or deployment files.
- Package ID is `compshare-minimax-h3`.
- Base URL is `https://cp.compshare.cn`.
- API key field is `apiKey`, type `secret`.
- Provider IDs are `compshare-h3-video`, `compshare-h3-image`, and `compshare-indextts`.
- Do not execute live paid generation.

---

### Task 1: Create the Manifest

**Files:**
- Create: `plugin-packages/compshare-minimax-h3/manifest.json`

**Interfaces:**
- Produces: three `contributes.providers[]` entries consumed by the declarative runtime.
- Produces: explicit unsupported-reference validations for image and audio.

- [x] Create the manifest with the three Provider IDs and documented endpoints.
- [x] Keep video media roles, duration/resolution/ratio controls, and asynchronous result mapping.
- [x] Add image/audio required `Idempotency-Key` headers and idempotent-create flags.
- [x] Add explicit validation failures for image references, audio references, and the `asset` voice source.

### Task 2: Write Package Documentation

**Files:**
- Create: `plugin-packages/compshare-minimax-h3/README.md`
- Create: `plugin-packages/compshare-minimax-h3/docs/interface.md`

**Interfaces:**
- Consumes: Manifest Provider IDs and endpoint contracts.
- Produces: operator-facing setup and limitation documentation embedded into the Manifest.

- [x] Document Base URL, `sk-ml-` key requirement, Provider selection, and model IDs.
- [x] Document current executable scope and host-dependent asset-upload gaps.
- [x] Document all related Compshare endpoints, including config, assets, voice, and pricing endpoints that are not generation adapters.
- [x] Document provider options, failures, cancellation, result persistence, and billing separation.

### Task 3: Add Contract Tests

**Files:**
- Create: `plugin-packages/compshare-minimax-h3/contract.test.mjs`

**Interfaces:**
- Consumes: `manifest.json` and the built `.yingce-plugin` file.
- Produces: executable assertions for identity, endpoint, auth, validation, and archive structure.

- [x] Assert the package contains exactly the three expected Providers.
- [x] Assert all create/poll/cancel methods and paths.
- [x] Assert Base URL, Bearer auth, model names, and idempotency headers.
- [x] Assert explicit rejection messages for unsupported image/audio reference assets.
- [x] Assert the built archive includes `manifest.json`, `README.md`, and `docs/interface.md`.

### Task 4: Generate Documentation and Artifact

**Files:**
- Modify: `plugin-packages/compshare-minimax-h3/manifest.json`
- Create: `plugin-packages/compshare-minimax-h3.yingce-plugin`

**Interfaces:**
- Consumes: source Manifest, README, and interface document.
- Produces: canonical embedded documentation and ZIP artifact.

- [x] Run `node plugin-packages/embed-documentation.mjs compshare-minimax-h3`.
- [x] Create the deterministic package ZIP with `manifest.json`, `README.md`, `docs/interface.md`, and `LICENSE`.
- [x] Run `node --test plugin-packages/compshare-minimax-h3/contract.test.mjs`.
- [x] Unzip-list the artifact and verify required entries.
- [x] Run a Go package parse smoke test if Go or a Go Docker image is available.

