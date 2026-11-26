import type { VideoCapabilityConfig, VideoScreenSpecConfig } from "./model-capabilities";
import type { ModelProtocolWorkflow } from "./model-protocols";

export function cleanVideoScreenSpecValues(values: readonly string[]) {
    const seen = new Set<string>();
    return values
        .map((value) => value.trim())
        .filter((value) => {
            const key = value.toLowerCase();
            if (!value || seen.has(key)) return false;
            seen.add(key);
            return true;
        });
}

const knownScreenRatios = ["21:9", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "1:1"] as const;

export function videoScreenLabelRatio(value: string | undefined): string | undefined {
    const label = String(value || "").trim();
    if (!label) return undefined;
    const exact = label.match(/(?:^|[\s(（])(\d{1,2}):(\d{1,2})(?=\s|$|\)|）|\(|（)/);
    if (exact) return `${Number(exact[1])}:${Number(exact[2])}`;
    const pixels = label.match(/(\d{2,5})\s*[*xX×]\s*(\d{2,5})/);
    if (pixels) {
        const width = Number(pixels[1]);
        const height = Number(pixels[2]);
        if (width > 0 && height > 0) {
            const ratio = width / height;
            return knownScreenRatios.find((candidate) => {
                const [left, right] = candidate.split(":").map(Number);
                return Math.abs(Math.log(ratio) - Math.log(left! / right!)) < 0.03;
            });
        }
    }
    if (/竖|portrait/i.test(label)) return "9:16";
    if (/横|landscape|widescreen/i.test(label)) return "16:9";
    if (/方形|square/i.test(label)) return "1:1";
    return undefined;
}

export function videoScreenRatios(...groups: readonly (readonly string[] | undefined)[]) {
    return cleanVideoScreenSpecValues(groups.flatMap((group) => group || []).map((value) => videoScreenLabelRatio(value) || ""));
}

function selectedVideoScreenRatios(resolutions: readonly string[], fixed?: VideoScreenSpecConfig) {
    const selected = videoScreenRatios(resolutions);
    if (selected.length) return selected;
    return videoScreenRatios(fixed?.ratios, fixed?.resolutions);
}

function defaultVideoScreenRatio(profile: Pick<VideoScreenSpecConfig, "ratios" | "defaultRatio" | "resolutions" | "defaultResolution">, fixed?: VideoScreenSpecConfig) {
    const ratios = profile.ratios;
    const configured = ratios.find((value) => value.toLowerCase() === profile.defaultRatio.trim().toLowerCase());
    if (configured) return configured;
    const resolution = videoScreenLabelRatio(profile.defaultResolution);
    if (resolution && ratios.includes(resolution)) return resolution;
    const fixedDefault = videoScreenLabelRatio(fixed?.defaultResolution);
    if (fixedDefault && ratios.includes(fixedDefault)) return fixedDefault;
    return ratios[0] || "";
}

// 插件用 `*` 声明未列出工作流的默认预设；上游模型 ID 本身原样透传。
export const GENERIC_WORKFLOW_ID = "*";

export function findProtocolWorkflow(workflows: readonly ModelProtocolWorkflow[] | undefined, protocol: string | undefined, model: string) {
    const id = model.trim().replace(/^models\//, "");
    const candidates = (workflows || []).filter((item) => item.providerId === protocol);
    return candidates.find((item) => item.id === id) || candidates.find((item) => item.id === GENERIC_WORKFLOW_ID);
}

export function workflowVideoScreenSpec(workflow: ModelProtocolWorkflow): VideoScreenSpecConfig {
    const ratio = workflow.parameters.find((field) => field.mapping === "aspect_ratio" || field.name === "aspect_ratio");
    const resolution = workflow.parameters.find((field) => field.mapping === "resolution" || field.name === "resolution");
    const ratios = videoScreenRatios(ratio?.values);
    return {
        ratios,
        defaultRatio: ratios.includes(videoScreenLabelRatio(String(ratio ? workflow.defaults?.[ratio.name] || "" : "")) || "") ? videoScreenLabelRatio(String(ratio ? workflow.defaults?.[ratio.name] || "" : ""))! : ratios[0] || "",
        resolutions: cleanVideoScreenSpecValues(resolution?.values || []),
        defaultResolution: String(resolution ? workflow.defaults?.[resolution.name] || "" : "").trim(),
    };
}

export function resolveWorkflowVideoScreenSpec(profile: VideoCapabilityConfig, workflow?: ModelProtocolWorkflow): VideoCapabilityConfig {
    const fixed = workflow ? workflowVideoScreenSpec(workflow) : profile.fixedScreenSpec;
    if (!fixed) return profile;
    const previous = profile.fixedScreenSpec;
    const workflowChanged = workflow && previous && (previous.defaultResolution !== fixed.defaultResolution || previous.resolutions.length !== fixed.resolutions.length || previous.resolutions.some((value, index) => value !== fixed.resolutions[index]));
    const initializing = workflow && !profile.fixedScreenSpec;
    const available = new Map(fixed.resolutions.map((value) => [value.toLowerCase(), value]));
    const configured = cleanVideoScreenSpecValues(profile.resolutions).map((value) => available.get(value.toLowerCase()) || value);
    const initialValues = configured.filter((value) => available.has(value.toLowerCase()));
    const source = workflowChanged || (initializing && !initialValues.length) ? fixed : profile;
    const resolutions = source === fixed ? fixed.resolutions : initializing ? initialValues : configured;
    const defaultResolution = source.defaultResolution.trim();
    const fixedSpec: VideoScreenSpecConfig = {
        ...fixed,
        ratios: videoScreenRatios(fixed.ratios, fixed.resolutions),
        defaultRatio: "",
    };
    fixedSpec.defaultRatio = defaultVideoScreenRatio(fixedSpec);
    const selectedRatios = selectedVideoScreenRatios(resolutions, fixedSpec);
    const ratios = selectedRatios.length ? selectedRatios : normalizeExistingRatios(profile.ratios);
    const selected: VideoScreenSpecConfig = {
        ratios,
        defaultRatio: "",
        resolutions,
        defaultResolution: resolutions.find((value) => value.toLowerCase() === defaultResolution.toLowerCase()) || (initializing ? resolutions[0] || "" : defaultResolution),
    };
    selected.defaultRatio = defaultVideoScreenRatio(selected, fixedSpec);
    fixedSpec.defaultRatio = fixedSpec.defaultRatio || selected.defaultRatio;
    return {
        ...profile,
        ...selected,
        fixedScreenSpec: fixedSpec,
    };
}

function normalizeExistingRatios(values: readonly string[] | undefined) {
    return cleanVideoScreenSpecValues((values || []).map((value) => videoScreenLabelRatio(value) || value.trim()).filter(Boolean));
}

function videoResolutionTier(value: string) {
    return /^\s*(\d{3,4})p/i.exec(value)?.[1] || "";
}

export function alignVideoResolutionToRatio(profile: VideoCapabilityConfig, resolution: string, ratio: string) {
    const current = resolution.trim();
    const requestedRatio = videoScreenLabelRatio(ratio) || ratio.trim();
    if (!current || current === "auto" || !requestedRatio) return resolution;
    const selectedCandidates = cleanVideoScreenSpecValues(profile.resolutions);
    const candidates = selectedCandidates.some((value) => videoScreenLabelRatio(value)) ? selectedCandidates : cleanVideoScreenSpecValues([...selectedCandidates, ...(profile.fixedScreenSpec?.resolutions || [])]);
    if (!candidates.length) return resolution;
    const currentRatio = videoScreenLabelRatio(current);
    if (!currentRatio || currentRatio === requestedRatio) return resolution;
    const matching = candidates.filter((value) => videoScreenLabelRatio(value) === requestedRatio);
    if (!matching.length) return resolution;
    const tier = videoResolutionTier(current);
    return matching.find((value) => tier && videoResolutionTier(value) === tier) || matching[0]!;
}

export function updateWorkflowVideoScreenSpec(profile: VideoCapabilityConfig, workflow: ModelProtocolWorkflow | undefined, patch: Partial<VideoScreenSpecConfig>): VideoCapabilityConfig {
    const resolved = resolveWorkflowVideoScreenSpec(profile, workflow);
    if (!resolved.fixedScreenSpec) return profile;
    return resolveWorkflowVideoScreenSpec(
        {
            ...resolved,
            ...patch,
        },
        workflow,
    );
}
