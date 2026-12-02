import assert from "node:assert/strict";
import test from "node:test";

import { creationSubmitReadiness } from "../src/pages/create/creation-submit-readiness.ts";

test("enables a valid one-image I2V request", () => {
    const result = creationSubmitReadiness({
        prompt: "镜头缓慢推进",
        interactionBusy: false,
        attachmentCounts: { image: 1, video: 0, audio: 0 },
        minimumReferences: { image: 1, video: 0, audio: 0 },
        validationError: "",
        settingsError: "",
    });

    assert.equal(result.canSubmit, true);
    assert.equal(result.reason, "");
});

test("explains the missing second image for a two-reference R2V model", () => {
    const result = creationSubmitReadiness({
        prompt: "角色转身",
        interactionBusy: false,
        attachmentCounts: { image: 1, video: 0, audio: 0 },
        minimumReferences: { image: 2, video: 0, audio: 0 },
        validationError: "",
        settingsError: "",
    });

    assert.equal(result.canSubmit, false);
    assert.equal(result.reason, "当前视频模型至少需要 2 张参考图片，还需添加 1 张");
});

test("explains the missing video for multimodal reference generation", () => {
    const result = creationSubmitReadiness({
        prompt: "保持角色外观",
        interactionBusy: false,
        attachmentCounts: { image: 1, video: 0, audio: 0 },
        minimumReferences: { image: 1, video: 1, audio: 0 },
        validationError: "",
        settingsError: "",
    });

    assert.equal(result.canSubmit, false);
    assert.equal(result.reason, "当前视频模型至少需要 1 个参考视频，还需添加 1 个");
});

test("distinguishes an empty prompt from a model input contract failure", () => {
    const emptyPrompt = creationSubmitReadiness({
        prompt: " ",
        interactionBusy: false,
        attachmentCounts: { image: 0, video: 0, audio: 0 },
        minimumReferences: { image: 1, video: 0, audio: 0 },
        validationError: "",
        settingsError: "",
    });
    const invalidSettings = creationSubmitReadiness({
        prompt: "角色转身",
        interactionBusy: false,
        attachmentCounts: { image: 1, video: 0, audio: 0 },
        minimumReferences: { image: 1, video: 0, audio: 0 },
        validationError: "",
        settingsError: "不支持当前分辨率",
    });

    assert.equal(emptyPrompt.canSubmit, false);
    assert.equal(emptyPrompt.reason, "输入创作想法后即可生成");
    assert.equal(invalidSettings.canSubmit, false);
    assert.equal(invalidSettings.reason, "不支持当前分辨率");
});
