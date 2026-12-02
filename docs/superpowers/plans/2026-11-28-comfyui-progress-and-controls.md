# ComfyUI 实时进度与生成控制实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为本地 ComfyUI 视频生成增加真实进度、当前完成后暂停、停止当前生成和停止项目全部后续生成，并部署到内网平台。

**Architecture:** ComfyUI Gateway 订阅 ComfyUI WebSocket 事件并写入任务状态；平台后端继续使用现有 provider progress 与任务取消链路；短剧服务增加 draining/stop-all 编排；制作台增加控制按钮和进度文案。现有 ComfyUI 工作流协议不变。

**Tech Stack:** Go 1.25、ComfyUI WebSocket/HTTP、PostgreSQL、React 19、TypeScript、Bun、Docker Compose

**Spec:** 本轮对话中用户已批准的“ComfyUI 实时进度与生成控制方案”

## Global Constraints

- 不修改 ComfyUI 工作流 JSON 或模型协议。
- 所有新行为必须先写失败测试，再写最小实现。
- 普通云端渠道仍禁止用户在提交上游后取消；强制停止只对具备精确取消能力的本地 ComfyUI 开放。
- 停止操作必须幂等、保留审计状态，不能把不确定的远端取消伪装成已取消。
- 后端构建基线为 `/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/.local/cache/production-schema110-source`，不能使用 schema 106 的旧本地后端覆盖生产数据库。
- 网关源码基线为 `/home/caoxiaowei/Project/yingce-local-comfyui/gateway`。
- 前端源码基线为 `/home/caoxiaowei/Project/open-ai-canvas/open-ai-canvas-main/web`。

---

### Task 1: Gateway 记录 ComfyUI 实时进度

**Files:**
- Create: `gateway/internal/comfygateway/progress.go`
- Create: `gateway/internal/comfygateway/progress_test.go`
- Modify: `gateway/internal/comfygateway/server.go`
- Modify: `gateway/internal/comfygateway/server_test.go`
- Modify: `gateway/go.mod`
- Modify: `gateway/go.sum`

**Interfaces:**
- Consumes: ComfyUI `/ws?clientId=<id>` text messages with `type=progress`, `executing`, `execution_error`, `execution_interrupted`.
- Produces: `storedTask.Progress int`, `storedTask.ProgressText string`, `storedTask.NodeID string`; JSON fields `progress`, `progressText`, `nodeId` on every task response and SSE snapshot.

- [ ] **Step 1: Write the failing parser test**

```go
func TestApplyComfyProgressEvent(t *testing.T) {
	store := &taskStore{tasks: map[string]*storedTask{
		"prompt-1": {ID: "prompt-1", Status: "processing"},
	}}
	applyComfyProgressEvent(store, "prompt-1", `{"type":"progress","data":{"value":8,"max":20,"node":"42"}}`)
	task := store.Get("prompt-1")
	if task.Progress != 40 || task.ProgressText != "采样 8/20" || task.NodeID != "42" {
		t.Fatalf("progress task = %+v", task)
	}
}
```

- [ ] **Step 2: Run it and confirm RED**

Run:

```bash
docker run --rm -v "$PWD/gateway:/workspace" -w /workspace yingce-go-cgo-test:latest go test ./internal/comfygateway -run TestApplyComfyProgressEvent -count=1
```

Expected: FAIL because `applyComfyProgressEvent` does not exist.

- [ ] **Step 3: Implement progress event state**

Add `taskStore.UpdateProgress(id, progress, text, nodeID)` and parse `progress.value/max`. Clamp to `0..100`, ignore unknown task IDs, keep status unchanged.

- [ ] **Step 4: Write the failing response-contract test**

```go
func TestNativeTaskPayloadIncludesProgress(t *testing.T) {
	server := &Server{tasks: &taskStore{tasks: map[string]*storedTask{
		"p": {ID: "p", Status: "processing", Progress: 35, ProgressText: "采样 7/20", NodeID: "42"},
	}}}
	payload := server.nativeTaskPayload(server.tasks.Get("p"))
	if payload["progress"] != 35 || payload["progressText"] != "采样 7/20" || payload["nodeId"] != "42" {
		t.Fatalf("payload = %#v", payload)
	}
}
```

- [ ] **Step 5: Run RED, implement payload fields, run GREEN**

Use the same Docker test command with `TestNativeTaskPayloadIncludesProgress`.

- [ ] **Step 6: Add the WebSocket listener test**

```go
func TestComfyProgressReaderAppliesProgressFrame(t *testing.T) {
	// Start an httptest WebSocket server that sends one progress frame.
	// The reader must only apply frames for the registered prompt ID.
}
```

Use `github.com/coder/websocket`, reconnect with exponential backoff, and stop cleanly when the server context closes.

- [ ] **Step 7: Wire listener lifecycle**

Start one progress reader from `NewServer`; use the same `ClientID` passed to `Submit`. A failed WebSocket connection must not fail HTTP task submission. When disconnected, keep last known progress and expose `Stage="进度连接中断，等待重连"`.

- [ ] **Step 8: Run gateway tests**

Run:

```bash
docker run --rm -v "$PWD/gateway:/workspace" -w /workspace yingce-go-cgo-test:latest go test ./... -count=1
```

Expected: PASS.

### Task 2: 平台后端传播 ComfyUI 进度

**Files:**
- Modify: `.local/cache/production-schema110-source/backend/internal/protocol/local_comfyui_test.go`
- Verify: `.local/cache/production-schema110-source/backend/internal/app/provider_progress_test.go`
- Verify: `.local/cache/production-schema110-source/backend/internal/app/drama_service.go`

**Interfaces:**
- Consumes: Gateway JSON `progress`.
- Produces: existing `tasks.progress` receives provider-reported percentage through `syncProviderTaskProgress`; `DramaJobView.progress` exposes the same value.

- [ ] **Step 1: Add failing local ComfyUI poll contract test**

```go
func TestParseLocalComfyUIPollKeepsProgressPayload(t *testing.T) {
	state, err := parseLocalComfyUIPoll(context.Background(), PollContext{TaskID: "p"}, []byte(`{"taskId":"p","status":"processing","stage":"上游生成中","progress":42}`))
	if err != nil || state.Status != StatusProcessing || state.Stage != "上游生成中" {
		t.Fatalf("state=%+v err=%v", state, err)
	}
}
```

This test guards the full response body from being lost before the existing provider progress parser runs.

- [ ] **Step 2: Run the backend test and confirm behavior**

Run:

```bash
docker run --rm -v "$PWD/.local/cache/production-schema110-source:/workspace" -w /workspace/backend yingce-go-cgo-test:latest go test ./internal/protocol -run TestParseLocalComfyUIPollKeepsProgressPayload -count=1
```

If the current body passes through unchanged, keep the test as a regression contract; otherwise update only the local ComfyUI parse path needed to preserve it.

- [ ] **Step 3: Add `Progress` to `DramaJobView`**

Modify the production backend copy:

- `DramaJobView.Progress int json:"progress,omitempty"`.
- `attachDramaProviderStages` also reads running task progress via a new repository query or a combined `RunningTaskStagesAndProgress`.
- Episode segment views copy `VideoJob.Progress`.

- [ ] **Step 4: Write failing service test**

Create a running task with `Progress=63`, call `DramaSummary`, and assert the related `VideoJob.Progress == 63`.

- [ ] **Step 5: Run RED and implement**

Run the targeted app test. Implement the smallest query/mapping change and re-run to GREEN.

### Task 3: 完成后暂停与停止接口

**Files:**
- Modify: `.local/cache/production-schema110-source/backend/internal/model/models_drama.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/database/migrations.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/app/drama_types.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/app/drama_actions.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/app/drama_orchestrator.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/handler/drama_routes.go`
- Modify: `.local/cache/production-schema110-source/backend/internal/repository/repository_drama.go`
- Test: `.local/cache/production-schema110-source/backend/internal/app/drama_controls_test.go`
- Test: `.local/cache/production-schema110-source/backend/internal/database/migrations_test.go`

**Interfaces:**
- `POST /api/dramas/:id/pause-after-current` requests draining and returns `DramaSummary`.
- `POST /api/dramas/:id/stop` with `{"scope":"current"|"all"}` returns `{cancelledJobs,cancelledTasks,confirmedTasks,uncertainTasks}`.
- New `DramaProduction.PauseAfterActive bool`.

- [ ] **Step 1: Write failing pause-after-current test**

```go
func TestPauseAfterCurrentKeepsRunningAndCancelsQueued(t *testing.T) {
	summary, err := svc.PauseDramaAfterCurrent("usr-drama", project)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Production.Status != model.DramaStatusRunning || !summary.Production.PauseAfterActive {
		t.Fatalf("production = %+v", summary.Production)
	}
	if got := queuedJobCount(t, db, project); got != 0 {
		t.Fatalf("queued jobs = %d", got)
	}
}
```

- [ ] **Step 2: Run RED**

Run the focused app test and verify the method/field do not exist.

- [ ] **Step 3: Add schema migration 111**

Add `pause_after_active boolean not null default false` to `drama_productions`, update `CurrentSchemaVersion` to 111, and add a migration test for fresh and existing databases.

- [ ] **Step 4: Implement drain semantics**

`PauseDramaAfterCurrent` must:

1. Set `pause_after_active=true`.
2. Cancel all queued `DramaJob` rows.
3. Cancel task rows that are still pre-submission.
4. Leave running local ComfyUI prompt untouched.
5. Keep production status `running` while one or more local tasks are processing.

Modify `tickDrama` so `pause_after_active` prevents plan/dispatch. When no active task remains, set `status=paused`, `pause_after_active=false`, `pause_reason="当前生成已结束，制作已暂停"`.

- [ ] **Step 5: Write failing stop-current test**

The test creates one submitted local ComfyUI task and one queued task. `StopDrama(scope=current)` must interrupt only the submitted task, cancel the queued task, and leave production paused.

- [ ] **Step 6: Implement force cancel for local ComfyUI**

Add an internal cancellation intent for project stop that bypasses the user pre-submission guard only when the task's channel protocol is `local-comfyui-*`. Continue using the existing provider cancellation worker and task audit fields. If the gateway is unreachable, return `uncertainTasks>0` instead of claiming success.

- [ ] **Step 7: Write failing stop-all test**

`StopDrama(scope=all)` must cancel every queued drama job and every active task for the project, set production paused, and be idempotent on repeated calls.

- [ ] **Step 8: Run backend gate tests**

Run:

```bash
docker run --rm -v "$PWD/.local/cache/production-schema110-source:/workspace" -w /workspace/backend yingce-go-cgo-test:latest go test ./internal/app ./internal/handler ./internal/database -count=1
```

Expected: PASS.

### Task 4: 制作台进度和控制按钮

**Files:**
- Modify: `web/src/services/api/drama.ts`
- Modify: `web/src/pages/projects/detail.tsx`
- Modify: `web/src/pages/projects/studio/segment-parts.tsx`
- Modify: `web/src/pages/projects/studio/segment-dialog.tsx`
- Modify: `web/src/pages/projects/studio/queue-bar.tsx`
- Test: `web/src/lib/generation-task-display.test.ts`
- Test: `web/src/services/api/drama.test.ts`

**Interfaces:**
- Consumes: `DramaJob.progress`, `PauseAfterActive`, and control API responses.
- Produces: visible `xx% · 采样 x/y`, “完成当前后暂停”, “停止当前”, “停止全部” controls.

- [ ] **Step 1: Write failing display test**

```ts
test("local ComfyUI video progress displays percent and sampling stage", () => {
  expect(generationTaskShowsProgress({ status: "running", stage: "上游生成中", progress: 42 })).toBe(true);
});
```

- [ ] **Step 2: Run RED and implement display predicate**

Run:

```bash
cd web && bun test src/lib/generation-task-display.test.ts
```

Keep indeterminate display for missing progress.

- [ ] **Step 3: Add API methods**

```ts
export function pauseDramaAfterCurrent(projectId: string) {
  return http.post<DramaSummary>(`${base(projectId)}/pause-after-current`);
}

export function stopDrama(projectId: string, scope: "current" | "all") {
  return http.post<DramaStopReceipt>(`${base(projectId)}/stop`, { scope });
}
```

- [ ] **Step 4: Add controls**

Top bar:

- Primary pause remains.
- Adjacent dropdown: “完成当前后暂停”, “停止当前”, “停止全部后续”.

Current segment dialog:

- Show percentage and `progressText`.
- “停止当前” is enabled only for local ComfyUI jobs known to support cancellation.
- Confirmation text must explain that a running ComfyUI prompt will be interrupted and queued prompts will be deleted.

- [ ] **Step 5: Show progress in storyboard and queue**

Segment card and queue row display:

```text
生成视频中 · 采样 8/20 · 40%
```

When progress is absent, show only the stage and elapsed time.

- [ ] **Step 6: Run web tests and build**

Run:

```bash
cd web && bun test src/lib/generation-task-display.test.ts src/services/api/drama.test.ts
cd web && bun run typecheck
cd web && bun run build
```

Expected: PASS.

### Task 5: 构建、升级数据库并部署内网

**Files:**
- Build only: gateway and production schema source
- Deploy: `/srv/open-ai-canvas/deploy/docker-compose.yml`
- Env: `/srv/open-ai-canvas/.env`

- [ ] **Step 1: Build gateway, backend, and web images with immutable tags**

Use Docker builder images, copy resulting images to the VM, and tag:

```text
open-ai-canvas-backend:progress-controls-20261128
open-ai-canvas-comfyui-gateway:progress-controls-20261128
open-ai-canvas-web:progress-controls-20261128
```

- [ ] **Step 2: Back up the current database**

Create a PostgreSQL custom-format dump under `/srv/open-ai-canvas/backups/` and verify `pg_restore --list` succeeds.

- [ ] **Step 3: Run schema migration 111**

Run the new backend image migration command and require schema `111/4`.

- [ ] **Step 4: Switch Compose image tags**

Update only the three image variables in `/srv/open-ai-canvas/.env`, then:

```bash
docker compose --env-file .env -f deploy/docker-compose.yml up -d backend comfyui-gateway web
```

- [ ] **Step 5: Verify progress and controls**

Verify:

- `/api/health` reports ready and schema `111/4`.
- Internal and public 3100 health endpoints return 200.
- A local ComfyUI task exposes nonzero `progress` and `progressText`.
- “完成当前后暂停” stops new dispatches and pauses after the running prompt ends.
- “停止当前” deletes the current local prompt and marks the task cancelled.
- “停止全部后续” leaves zero queued jobs/tasks for the project.
- Cancel is idempotent and an unreachable ComfyUI returns an uncertain receipt instead of false success.
