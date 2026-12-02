export type CreationAttachmentCounts = {
    image: number;
    video: number;
    audio: number;
};

export type CreationMinimumReferences = CreationAttachmentCounts;

export type CreationSubmitReadinessInput = {
    prompt: string;
    interactionBusy: boolean;
    attachmentCounts: CreationAttachmentCounts;
    minimumReferences: CreationMinimumReferences;
    validationError: string;
    settingsError: string;
};

export type CreationSubmitReadiness = {
    canSubmit: boolean;
    reason: string;
    blockingKind: "" | "prompt" | "busy" | "reference" | "model" | "settings";
};

const referenceLabels = {
    image: ["张参考图片", "张"],
    video: ["个参考视频", "个"],
    audio: ["个参考音频", "个"],
} as const;

function missingReferenceReason(counts: CreationAttachmentCounts, minimums: CreationMinimumReferences) {
    for (const kind of ["image", "video", "audio"] as const) {
        const missing = Math.max(0, minimums[kind] - counts[kind]);
        if (missing > 0) {
            const [requiredUnit, missingUnit] = referenceLabels[kind];
            return `当前视频模型至少需要 ${minimums[kind]} ${requiredUnit}，还需添加 ${missing} ${missingUnit}`;
        }
    }
    return "";
}

/**
 * 创作发送按钮的唯一准入门槛。错误原因必须可直接展示，不能再把缺素材
 * 统一表现成“输入创作想法后即可生成”。
 */
export function creationSubmitReadiness(input: CreationSubmitReadinessInput): CreationSubmitReadiness {
    if (!input.prompt.trim()) {
        return { canSubmit: false, reason: "输入创作想法后即可生成", blockingKind: "prompt" };
    }
    if (input.interactionBusy) {
        return { canSubmit: false, reason: "当前正在处理，请稍候", blockingKind: "busy" };
    }
    const referenceError = missingReferenceReason(input.attachmentCounts, input.minimumReferences);
    if (referenceError) {
        return { canSubmit: false, reason: referenceError, blockingKind: "reference" };
    }
    if (input.validationError) {
        return { canSubmit: false, reason: input.validationError, blockingKind: "model" };
    }
    if (input.settingsError) {
        return { canSubmit: false, reason: input.settingsError, blockingKind: "settings" };
    }
    return { canSubmit: true, reason: "", blockingKind: "" };
}
