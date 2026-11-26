import { afterEach, expect, test } from "bun:test";
import { createHash } from "node:crypto";
import { sha256Hex } from "../src/lib/sha256";
import { generationAssetId } from "../src/stores/use-asset-store";

const originalCrypto = Object.getOwnPropertyDescriptor(globalThis, "crypto");

afterEach(() => {
    if (originalCrypto) Object.defineProperty(globalThis, "crypto", originalCrypto);
    else Reflect.deleteProperty(globalThis, "crypto");
});

test("生成素材 ID 在 HTTP IP 等无 Web Crypto 的页面中仍然确定且稳定", async () => {
    Object.defineProperty(globalThis, "crypto", {
        configurable: true,
        writable: true,
        value: {},
    });
    const effectKey = "materialize:task-123:0";
    const expected = `generation_${createHash("sha256").update(effectKey).digest("hex")}`;
    await expect(generationAssetId(effectKey)).resolves.toBe(expected);
    await expect(generationAssetId(effectKey)).resolves.toBe(expected);
});

test("无 Web Crypto 的 SHA-256 回退覆盖空串、多字节和跨块输入", async () => {
    Object.defineProperty(globalThis, "crypto", {
        configurable: true,
        writable: true,
        value: {},
    });
    for (const value of ["", "abc", "短剧生成-你好", "x".repeat(200)]) {
        const expected = createHash("sha256").update(value).digest("hex");
        await expect(sha256Hex(value)).resolves.toBe(expected);
    }
});
