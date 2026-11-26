import { describe, expect, test } from "bun:test";
import { resolveDramaVideoChoice, type DramaVideoOptionLike } from "@/lib/drama/model-choice";

const options: DramaVideoOptionLike[] = [
    { choice: { channelId: "channel", modelKey: "h3-r2v" }, label: "H3 R2V", videoRatios: ["9:16"] },
    { choice: { channelId: "channel", modelKey: "h3-i2v" }, label: "H3 I2V", tailFrameChain: true, videoRatios: ["9:16"] },
];

describe("resolveDramaVideoChoice", () => {
    test("does not preserve a reference-only selection in tail-frame mode", () => {
        const choice = resolveDramaVideoChoice(options, { channelId: "channel", modelKey: "h3-r2v" }, { channelId: "channel", modelKey: "h3-i2v" }, "9:16", "tail_frame");
        expect(choice?.modelKey).toBe("h3-i2v");
    });

    test("keeps a reference-only model in parallel mode", () => {
        const choice = resolveDramaVideoChoice(options, { channelId: "channel", modelKey: "h3-r2v" }, { channelId: "channel", modelKey: "h3-i2v" }, "9:16", "parallel");
        expect(choice?.modelKey).toBe("h3-r2v");
    });

    test("returns no choice when no model supports the requested continuity and ratio", () => {
        const choice = resolveDramaVideoChoice(options, undefined, undefined, "16:9", "tail_frame");
        expect(choice).toBeUndefined();
    });
});
