import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const root = dirname(fileURLToPath(import.meta.url));
const packageRoot = join(root, "..");
const manifest = JSON.parse(await readFile(join(root, "manifest.json"), "utf8"));
const providers = new Map(manifest.contributes.providers.map((provider) => [provider.id, provider]));

function provider(id) {
  const value = providers.get(id);
  assert.ok(value, `missing provider ${id}`);
  return value;
}

function validationMessages(value) {
  return value.validations.map((rule) => rule.message);
}

test("package identity and shared authentication are stable", () => {
  assert.equal(manifest.apiVersion, "yingce.plugin/v2");
  assert.equal(manifest.id, "compshare-minimax-h3");
  assert.equal(manifest.version, "0.1.0");
  assert.deepEqual([...providers.keys()].sort(), ["compshare-h3-image", "compshare-h3-video", "compshare-indextts"]);
  assert.deepEqual(manifest.configuration.fields, [
    {
      name: "apiKey",
      type: "secret",
      label: "MiniMax H3 模块 API Key",
      required: true,
      description: "使用视频工作台生成的 sk-ml- API Key。",
    },
  ]);
  for (const value of providers.values()) {
    assert.equal(value.baseUrl, "https://cp.compshare.cn");
    assert.deepEqual(value.auth, { type: "bearer", field: "apiKey" });
    assert.ok(value.scopes.includes("admin.system-channel"));
    assert.ok(value.scopes.includes("user.custom-channel"));
  }
});

test("video contract preserves H3 content roles and lifecycle", () => {
  const value = provider("compshare-h3-video");
  assert.deepEqual(value.capabilities, ["video"]);
  assert.equal(value.create.method, "POST");
  assert.equal(value.create.path, "/minimax/v2/video_generation");
  assert.equal(value.poll.method, "GET");
  assert.equal(value.poll.path, "/minimax/v2/query/video_generation/{{taskId}}");
  assert.equal(value.cancel.method, "DELETE");
  assert.equal(value.cancel.path, "/minimax/v2/video_generation/{{taskId}}");
  assert.equal(value.create.headers["Idempotency-Key"]["$ref"], "request.extra.idempotencyKey");
  const videoBody = JSON.stringify(value.create.body);
  assert.ok(videoBody.includes("\"image_url\""));
  assert.ok(videoBody.includes("\"video_url\""));
  assert.ok(videoBody.includes("\"audio_url\""));
  assert.ok(videoBody.includes("\"reference_video\""));
  assert.ok(videoBody.includes("\"reference_audio\""));
  assert.ok(videoBody.includes("\"role\""));
  assert.ok(JSON.stringify(value.create.body).includes("\"mute_audio\""));
  assert.ok(JSON.stringify(value.create.body).includes("\"use_context_ir\""));
  assert.ok(validationMessages(value).some((message) => message.includes("合计最多 12")));
  assert.ok(validationMessages(value).some((message) => message.includes("首尾帧") && message.includes("混用")));
  assert.ok(validationMessages(value).some((message) => message.includes("4-30")));
  assert.equal(value.response.resultEphemeral, true);
});

test("image contract requires idempotency and rejects unimplemented asset references", () => {
  const value = provider("compshare-h3-image");
  assert.deepEqual(value.capabilities, ["image"]);
  assert.equal(value.create.method, "POST");
  assert.equal(value.create.path, "/image/v1/tasks");
  assert.equal(value.poll.path, "/image/v1/tasks/{{taskId}}");
  assert.equal(value.cancel.method, "POST");
  assert.equal(value.cancel.path, "/image/v1/tasks/{{taskId}}/cancel");
  assert.equal(value.create.headers["Idempotency-Key"]["$ref"], "request.extra.idempotencyKey");
  assert.equal(value.idempotentCreate, true);
  assert.ok(value.parameters.some((parameter) => parameter.name === "model" && parameter.description.includes("MiniMax-H3-Image")));
  assert.ok(validationMessages(value).some((message) => message.includes("assetUpload")));
  assert.ok(value.imageParameters.some((parameter) => parameter.name === "imageResolution" && parameter.default === "1K"));
  assert.ok(value.imageParameters.some((parameter) => parameter.name === "optimizePrompt"));
  assert.equal(value.response.resultEphemeral, true);
});

test("TTS contract supports preset/custom voice IDs and rejects asset uploads", () => {
  const value = provider("compshare-indextts");
  assert.deepEqual(value.capabilities, ["audio"]);
  assert.equal(value.create.method, "POST");
  assert.equal(value.create.path, "/audio/v1/speech/jobs");
  assert.equal(value.poll.path, "/audio/v1/speech/jobs/{{taskId}}");
  assert.equal(value.cancel.method, "POST");
  assert.equal(value.cancel.path, "/audio/v1/speech/jobs/{{taskId}}/cancel");
  assert.equal(value.create.headers["Idempotency-Key"]["$ref"], "request.extra.idempotencyKey");
  assert.equal(value.idempotentCreate, true);
  assert.ok(JSON.stringify(value.create.body).includes("\"voice\""));
  assert.ok(validationMessages(value).some((message) => message.includes("indextts2.5")));
  assert.ok(validationMessages(value).some((message) => message.includes("2000")));
  assert.ok(validationMessages(value).some((message) => message.includes("voice_id")));
  assert.ok(validationMessages(value).some((message) => message.includes("assetUpload")));
  assert.equal(value.response.resultEphemeral, true);
});

test("source contains no credential or callback secret", async () => {
  for (const file of ["manifest.json", "README.md", "docs/interface.md"]) {
    const source = await readFile(join(root, file), "utf8");
    assert.doesNotMatch(source, /sk-ml-[A-Za-z0-9_-]{16,}/);
    assert.doesNotMatch(source, /X-Callback-Token:\s*[A-Za-z0-9_-]{8,}/);
  }
});

test("built package contains the manifest and documentation", () => {
  const archive = join(packageRoot, "compshare-minimax-h3.yingce-plugin");
  const entries = execFileSync("unzip", ["-Z1", archive], { encoding: "utf8" }).trim().split("\n");
  assert.deepEqual(entries.sort(), ["LICENSE", "README.md", "docs/interface.md", "manifest.json"].sort());
  const packagedManifest = JSON.parse(execFileSync("unzip", ["-p", archive, "manifest.json"], { encoding: "utf8" }));
  assert.equal(packagedManifest.id, manifest.id);
  assert.equal(packagedManifest.version, manifest.version);
  assert.equal(packagedManifest.documentation, manifest.documentation);
});

