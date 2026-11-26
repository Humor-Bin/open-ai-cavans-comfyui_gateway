import { afterAll, beforeEach, expect, mock, test } from "bun:test";
import { Window } from "happy-dom";

let refreshCalls = 0;

mock.module("../src/lib/user-session.ts", () => ({
    refreshSystemChannels: async () => {
        refreshCalls += 1;
        const { createModelChannel, defaultConfig, normalizeConfigSnapshot, useConfigStore } = await import("../src/stores/use-config-store");
        const textChannel = createModelChannel({
            id: "deepseek",
            name: "系统模型",
            scope: "system",
            models: ["deepseek-flash"],
            modelCosts: [
                {
                    model: "deepseek-flash",
                    displayName: "DeepSeek Flash",
                    channelLabel: "deepseek-flash",
                    capability: "text",
                    protocol: "chat-completion",
                    billingMode: "fixed_request",
                    unitPriceMicrocredits: 0,
                },
            ],
        });
        const config = useConfigStore.getState().config;
        useConfigStore.getState().replaceConfig(normalizeConfigSnapshot({ config: { ...defaultConfig, ...config, channels: [textChannel] } }).config);
    },
}));

const dom = new Window({ url: "http://localhost/" });
const originals = new Map<string, PropertyDescriptor | undefined>();
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
    HTMLElement: dom.HTMLElement,
    SVGElement: dom.SVGElement,
    Element: dom.Element,
    Node: dom.Node,
    Event: dom.Event,
    CustomEvent: dom.CustomEvent,
    ShadowRoot: dom.ShadowRoot,
    MutationObserver: dom.MutationObserver,
    ResizeObserver: dom.ResizeObserver,
    getComputedStyle: dom.getComputedStyle.bind(dom),
    IS_REACT_ACT_ENVIRONMENT: true,
})) {
    originals.set(key, Object.getOwnPropertyDescriptor(globalThis, key));
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value });
}

const { act } = await import("react");
const { createRoot } = await import("react-dom/client");
const { ModelPicker } = await import("../src/components/model-picker");
const { createModelChannel, defaultConfig, normalizeConfigSnapshot, selectableModelsByCapability, useConfigStore } = await import("../src/stores/use-config-store");

beforeEach(() => {
    refreshCalls = 0;
});

afterAll(() => {
    dom.happyDOM.abort();
    for (const [key, descriptor] of originals) {
        if (descriptor) Object.defineProperty(globalThis, key, descriptor);
        else Reflect.deleteProperty(globalThis, key);
    }
});

test("文本选择器缺少模型时自动刷新系统目录", async () => {
    const imageChannel = createModelChannel({
        id: "images",
        name: "系统模型",
        scope: "system",
        models: ["image-test"],
        modelCosts: [{ model: "image-test", displayName: "图片模型", capability: "image", protocol: "openai-image", billingMode: "fixed_request", unitPriceMicrocredits: 0 }],
    });
    const staleConfig = normalizeConfigSnapshot({ config: { ...defaultConfig, channels: [imageChannel] } }).config;
    const previous = useConfigStore.getState().config;
    useConfigStore.setState({ config: staleConfig });
    const host = document.createElement("div");
    document.body.append(host);
    const root = createRoot(host);
    try {
        await act(async () =>
            root.render(
                <ModelPicker
                    config={staleConfig}
                    capability="text"
                    onChange={() => {
                        // The test observes the refreshed store instead of selecting a model.
                    }}
                />,
            ),
        );
        expect(refreshCalls).toBe(1);
        expect(selectableModelsByCapability(useConfigStore.getState().config, "text")).toEqual(["deepseek::deepseek-flash"]);
    } finally {
        await act(async () => root.unmount());
        host.remove();
        useConfigStore.setState({ config: previous });
    }
});
