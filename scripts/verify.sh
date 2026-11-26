#!/usr/bin/env bash
set -euo pipefail

root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
go_image="${GO_IMAGE:-yingce-go-cgo-test:latest}"
bun_image="${BUN_IMAGE:-oven/bun:1.3.5}"

node --test "$root/gateway/integrations/yingce-comfyui-gateway/contract.test.mjs"

docker run --rm -v "$root/gateway:/src" -w /src "$go_image" \
  sh -c '/usr/local/go/bin/go test ./... -count=1 -timeout=10m && /usr/local/go/bin/go vet ./...'

docker run --rm -v "$root/platform:/workspace" -w /workspace/web "$bun_image" \
  sh -c 'bun run typecheck && bun test --timeout 30000 \
    test/model-capabilities.test.ts \
    test/video-generation-options.test.ts \
    test/workbench-video-submission.test.ts \
    test/video-api-contracts.test.ts \
    test/canvas-model-policy.test.ts \
    test/create-library-button.test.ts \
    test/video-screen-specs.test.tsx && bun run build'

docker run --rm -v "$root/platform:/workspace" -w /workspace/backend \
  -e CGO_ENABLED=1 -e GOPROXY=https://goproxy.cn,direct "$go_image" \
  /usr/local/go/bin/go test ./internal/app \
  -run 'TestVideoReferenceMinimumsSurviveNormalizationAndValidation|TestLocalComfyUIImageWorkflowCapabilitiesMatchSidecars|TestLocalComfyUIVideoWorkflowCapabilitiesMatchSidecars|TestLocalComfyUIVideoNormalizesWorkflowImageRoles|TestLocalComfyUIVideoRequestCarriesWorkflowFPS|TestLocalComfyUIVideoRejectsFPSOutsideWorkflowContract|TestValidateVideoTaskRequiresMultimodal' \
  -count=1 -timeout=10m

"$root/scripts/audit-contracts.py" \
  "$root/contracts/platform-model-catalog.json" \
  "$root/contracts/gateway-catalog.json"
