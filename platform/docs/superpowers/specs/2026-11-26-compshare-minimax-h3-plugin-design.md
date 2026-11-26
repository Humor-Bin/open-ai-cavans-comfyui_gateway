# Compshare MiniMax H3 Standalone Plugin Design

**Status:** Implemented as a standalone package; live integration deferred

**Goal:** Ship an independently maintained `.yingce-plugin` package for Compshare MiniMax H3 video, image, and IndexTTS generation APIs without deploying or integrating the host in this phase.

## Scope

Create one plugin package with three Provider contributions:

| Provider | Capability | Model |
| --- | --- | --- |
| `compshare-h3-video` | video | `MiniMax-H3`, `minimax-h3-lite` |
| `compshare-h3-image` | image | `MiniMax-H3-Image` |
| `compshare-indextts` | audio | `indextts2.5`, `indextts2` |

All providers use `https://cp.compshare.cn`, Bearer authentication, and the same MiniMax H3 module API key.

The plugin is delivered in `plugin-packages/compshare-minimax-h3/`. No backend, web, Compose, or deployment files are changed in this phase.

## Current Runtime Boundary

The current declarative runtime can execute:

- all video creation, polling, cancellation, and result extraction when reference media are public HTTP(S) URLs or Data URLs;
- text-to-image creation, polling, cancellation, and result extraction;
- text-to-speech with a preset or custom `voice_id`.

The current runtime cannot execute:

- image reference uploads because Compshare requires `POST upload_urls -> PUT binary -> POST assets -> asset_id`;
- TTS reference-audio or voice-cloning uploads for the same reason;
- voice list/create/delete management through the generation adapter.

The package must reject unsupported reference-image and reference-audio inputs explicitly rather than silently dropping them. Full upload support is a later host-contract change.

## Provider Contracts

### Video

- Create: `POST /minimax/v2/video_generation`
- Poll: `GET /minimax/v2/query/video_generation/{{taskId}}`
- Cancel: `DELETE /minimax/v2/video_generation/{{taskId}}`
- Request: text plus image, video, and audio content blocks with explicit roles.
- Output controls: duration 4-30 seconds, fixed-case resolution, fixed ratio list, watermark, mute audio, Context-IR.
- Extract `task.content.url`, `task.usage`, and the real final resolution.
- Map `scheduled`, `moderating`, and `queued` to pending; `running` to processing; `blocked` to failed.

### Image

- Create: `POST /image/v1/tasks`
- Poll: `GET /image/v1/tasks/{{taskId}}`
- Cancel: `POST /image/v1/tasks/{{taskId}}/cancel`
- Create requires `Idempotency-Key`.
- One PNG per task, with 1K/2K/4K and the documented 10 aspect ratios.
- Extract `task.output_url` and task point usage.
- Reject reference images in this package version until host asset-upload support exists.

### Audio

- Create: `POST /audio/v1/speech/jobs`
- Poll: `GET /audio/v1/speech/jobs/{{taskId}}`
- Cancel: `POST /audio/v1/speech/jobs/{{taskId}}/cancel`
- Create requires `Idempotency-Key`.
- Models: `indextts2.5`, `indextts2`.
- Voice source: preset or custom `voice_id`.
- Output is WAV.
- Extract `task.output_url`, point usage, and task metadata.
- Reject reference-audio inputs and the `asset` voice source in this package version.

## Packaging

The package source contains:

- `manifest.json`
- `README.md`
- `docs/interface.md`
- `contract.test.mjs`

The build artifact is `plugin-packages/compshare-minimax-h3.yingce-plugin`.

## Verification

- Parse the manifest with a Node contract test.
- Assert exact Provider IDs, capability assignments, endpoints, auth, headers, model names, and explicit unsupported-input messages.
- Assert no API key or callback secret values exist in the package.
- Build the ZIP artifact and verify required entries and manifest identity.
- Run a Go protocol-package smoke test if a Go toolchain or Go container is available.

Live Compshare requests are explicitly deferred until the user supplies a configured test channel and debug feedback.

