import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const root = dirname(fileURLToPath(import.meta.url));

async function manifest() {
    return JSON.parse(await readFile(join(root, "manifest.json"), "utf8"));
}

test("Gateway video provider preserves every native media input and output", async () => {
    const value = await manifest();
    const provider = value.contributes?.providers?.find((item) => item.id === "local-comfyui-video");
    assert.ok(provider, "local-comfyui-video provider is required");
    assert.deepEqual(provider.capabilities, ["video"]);
    assert.equal(provider.baseUrl, "http://117.50.85.34:8188");
    assert.equal(provider.requiresPublicMediaUrls, false);
    assert.equal(provider.detachedPolling, true);
    assert.equal(provider.create.path, "/v1/tasks");
    assert.equal(provider.poll.path, "/v1/tasks/{{taskId}}");
    assert.equal(provider.cancel.path, "/v1/tasks/{{taskId}}");

    for (const kind of ["images", "videos", "audios"]) {
        const mapping = provider.create.body[kind];
        assert.ok(mapping.$map, `${kind} must be an explicit media projection`);
        assert.deepEqual(mapping.$map.in, {
            id: { $ref: "media.id" },
            url: { $ref: "media.url" },
            dataUrl: { $ref: "media.dataUrl" },
            role: { $ref: "media.role" },
            order: { $ref: "media.order" },
            mimeType: { $ref: "media.mimeType" },
        });
    }
    assert.deepEqual(provider.create.body.aspectRatio, { $omitEmpty: { $ref: "request.aspectRatio" } });
    assert.deepEqual(provider.create.body.resolution, { $omitEmpty: { $ref: "request.resolution" } });
    assert.deepEqual(provider.create.body.fps, { $omitEmpty: { $ref: "request.output.fps" } });

    assert.deepEqual(provider.response.videos, {
        $map: {
            from: {
                $filter: {
                    from: { $ref: "response.outputs" },
                    as: "item",
                    where: { $eq: [{ $ref: "item.kind" }, "video"] },
                },
            },
            as: "item",
            in: { url: { $ref: "item.url" } },
        },
    });
    assert.equal(provider.response.resultEphemeral, true);
});

test("Gateway provider keeps short-drama reference and tail-frame contracts", async () => {
    const value = await manifest();
    const provider = value.contributes?.providers?.find((item) => item.id === "local-comfyui-video");
    assert.equal(provider.videoReferences.layout, "images");
    assert.equal(provider.videoReferences.token, "@图片{n}");
    assert.equal(provider.videoReferences.dramaTailFrame, "parallel-only");
    assert.equal(provider.videoReferences.models["h3-i2v"], 1);
    assert.equal(provider.videoReferences.models["h3-i2v-first-last"], 2);
    assert.equal(provider.videoReferences.models["h3-r2v-multimodal"], 9);
});
