import fs from "node:fs";
import path from "node:path";
import process from "node:process";

const root = path.resolve(import.meta.dirname, "..");
const workflows = path.join(root, "workflows");

function readWorkflow(id) {
  return JSON.parse(fs.readFileSync(path.join(workflows, `${id}.json`), "utf8"));
}

function writeWorkflow(id, graph, config) {
  fs.writeFileSync(path.join(workflows, `${id}.json`), `${JSON.stringify(graph, null, 2)}\n`);
  fs.writeFileSync(path.join(workflows, `${id}.config.json`), `${JSON.stringify({ id, ...config }, null, 2)}\n`);
}

function clone(value) {
  return structuredClone(value);
}

function blankPrompt(graph, nodeID) {
  graph[nodeID].inputs.value = "";
}

const resolutionOptions = ["480p", "720p", "1080p"];
const commonResolutionField = (node, fallback = "720p") => ({
  id: "resolution",
  source: "resolution",
  node,
  input: "megapixels",
  name: "清晰度",
  type: "select",
  default: fallback,
  options: resolutionOptions,
});

function h3ScreenConfig(id, title, operation, nodes) {
  return {
    title,
    capability: "video",
    protocol: "local-comfyui-video",
    operations: [operation],
    pool: "h3-video",
    catalog_status: "candidate",
    fields: [
      { id: "prompt", source: "prompt", node: nodes.prompt, input: "prompt", name: "导演提示词", type: "textarea", required: true },
      {
        id: "aspect_ratio",
        source: "aspect_ratio",
        node: "115",
        input: "aspect_ratio",
        name: "画面比例",
        type: "select",
        default: "9:16 (Portrait Widescreen)",
        options: [
          "1:1 (Square)",
          "2:3 (Portrait Photo)",
          "3:2 (Photo)",
          "3:4 (Portrait Standard)",
          "4:3 (Standard)",
          "9:16 (Portrait Widescreen)",
          "16:9 (Widescreen)",
          "21:9 (Ultrawide)",
        ],
      },
      commonResolutionField("115"),
      { id: "duration", source: "duration", node: nodes.duration, input: "value", name: "时长（秒）", type: "number", default: 5, min: 5, max: 15, step: 1 },
      { id: "fps", source: "fps", node: nodes.fps, input: "fps", name: "帧率", type: "number", default: 24, min: 24, max: 24, step: 1 },
      { id: "seed", source: "seed", node: nodes.seed, input: "noise_seed", name: "种子", type: "integer", min: 0, max: 9007199254740991, step: 1, random_enabled: true },
    ],
  };
}

for (const [source, id, title] of [
  ["h3-t2v", "h3-t2v-hq", "MiniMax H3 高质量文生视频（官方 8-step）"],
  ["h3-i2v", "h3-i2v-hq", "MiniMax H3 高质量图生视频（官方 8-step）"],
]) {
  const graph = clone(readWorkflow(source));
  graph["115"].inputs.megapixels = 0.9;
  const config = h3ScreenConfig(
    id,
    title,
    source === "h3-t2v" ? "text_to_video" : "image_to_video",
    source === "h3-t2v"
      ? { prompt: "140:131", duration: "140:133", fps: "140:130", seed: "140:129" }
      : { prompt: "105:104", duration: "105:111", fps: "105:91", seed: "105:15" },
  );
  if (source === "h3-i2v") {
    config.fields.splice(1, 0, {
      id: "first_frame",
      source: "image",
      role: "first_frame",
      order: 0,
      node: "114",
      input: "image",
      name: "首帧",
      type: "image",
      required: true,
    });
  }
  writeWorkflow(id, graph, config);
}

function cinematicGraph() {
  const graph = clone(readWorkflow("h3-r2v"));
  graph["127"].inputs.unet_name = "Cobijada_H3_Hybrid_Uncensored_pruned_hybrid_int8_convrot_pruned.safetensors";
  graph["128"].inputs.clip_name = "qwen3vl_32b_minimax_h3_nvfp4_awq.safetensors";
  graph["141"].inputs.lora_name = "minimax/minimax_h3_ref2v_turbo_8step_v1.0_768p_comfyui_bf16.safetensors";
  graph["141"].inputs.strength_model = 0.75;
  graph["200"] = {
    class_type: "LoraLoaderModelOnly",
    inputs: {
      model: ["141", 0],
      lora_name: "minimax/电影感H3-loraV1.0正式版.safetensors",
      strength_model: 1,
    },
    _meta: { title: "eggs 电影感 H3 LoRA" },
  };
  graph["126"].inputs.model = ["200", 0];
  graph["123"].inputs.sampler_name = "er_sde";
  graph["124"] = {
    class_type: "ManualSigmas",
    inputs: { sigmas: "1, .9882, .973, .9524, .9231, .878, .8, .6316, .4737, .1579, 0" },
    _meta: { title: "eggs 手动 Sigma" },
  };
  graph["115"].inputs.megapixels = 0.4;
  blankPrompt(graph, "138");
  for (const node of ["137", "139", "160", "161", "162", "163", "164", "165", "166"]) {
    if (graph[node]) graph[node].inputs.image = "";
  }
  return graph;
}

const r2vFields = [
  { id: "prompt", source: "prompt", node: "138", input: "value", name: "导演提示词", type: "textarea", required: true },
  ...[
    ["137", "参考图 1", true],
    ["139", "参考图 2", true],
    ["160", "参考图 3", false],
    ["161", "参考图 4", false],
    ["162", "参考图 5", false],
    ["163", "参考图 6", false],
    ["164", "参考图 7", false],
    ["165", "参考图 8", false],
    ["166", "参考图 9", false],
  ].map(([node, name, required], order) => ({
    id: `reference_image_${order + 1}`,
    source: "image",
    role: "reference_image",
    order,
    node,
    input: "image",
    name,
    type: "image",
    ...(required ? { required: true } : {}),
  })),
  {
    id: "aspect_ratio",
    source: "aspect_ratio",
    node: "115",
    input: "aspect_ratio",
    name: "画面比例",
    type: "select",
    default: "9:16 (Portrait Widescreen)",
    options: [
      "1:1 (Square)",
      "2:3 (Portrait Photo)",
      "3:2 (Photo)",
      "3:4 (Portrait Standard)",
      "4:3 (Standard)",
      "9:16 (Portrait Widescreen)",
      "16:9 (Widescreen)",
      "21:9 (Ultrawide)",
    ],
  },
  commonResolutionField("115", "480p"),
  { id: "duration", source: "duration", node: "132", input: "value", name: "时长（秒）", type: "number", default: 5, min: 5, max: 15, step: 1 },
  { id: "fps", source: "fps", node: "130", input: "fps", name: "帧率", type: "number", default: 24, min: 24, max: 24, step: 1 },
  { id: "seed", source: "seed", node: "129", input: "noise_seed", name: "种子", type: "integer", min: 0, max: 9007199254740991, step: 1, random_enabled: true },
];

const cinematic = cinematicGraph();
writeWorkflow("h3-r2v-cinematic", cinematic, {
  title: "MiniMax H3 Cinematic 双 LoRA（eggs）",
  capability: "video",
  protocol: "local-comfyui-video",
  operations: ["reference_to_video"],
  pool: "h3-video",
  catalog_status: "candidate",
  fields: r2vFields,
});

const upscaled = clone(cinematic);
upscaled["900"] = {
  class_type: "LatentUpscaleModelLoader",
  inputs: { model_name: "minimax_h3_latent_upscaler_3d_fp16.safetensors" },
  _meta: { title: "H3 latent 放大模型" },
};
upscaled["901"] = {
  class_type: "ComfyMathExpression",
  inputs: { expression: "a * 2", "values.a": ["115", 0] },
  _meta: { title: "输出宽度 x2" },
};
upscaled["902"] = {
  class_type: "ComfyMathExpression",
  inputs: { expression: "a * 2", "values.a": ["115", 1] },
  _meta: { title: "输出高度 x2" },
};
upscaled["903"] = {
  class_type: "MiniMaxH3LatentUpscaleWithModel",
  inputs: { model: ["900", 0], samples: ["125", 0], width: ["901", 1], height: ["902", 1] },
  _meta: { title: "H3 latent 2x 放大" },
};
upscaled["121"].inputs.samples = ["903", 0];
upscaled["122"].inputs.samples = ["903", 0];
writeWorkflow("h3-r2v-cinematic-upscaled", upscaled, {
  title: "MiniMax H3 Cinematic + Latent 2x（eggs）",
  capability: "video",
  protocol: "local-comfyui-video",
  operations: ["reference_to_video"],
  pool: "h3-video",
  catalog_status: "candidate",
  fields: r2vFields,
});

const audio = readWorkflow("h3-r2v-audio");
const audioCinematic = clone(upscaled);
audioCinematic["127"].inputs.unet_name = audio["127"].inputs.unet_name;
audioCinematic["128"].inputs.clip_name = audio["128"].inputs.clip_name;
audioCinematic["152"] = clone(audio["152"]);
audioCinematic["136"].inputs = {
  ...audioCinematic["136"].inputs,
  prompt: ["138", 0],
  clip: ["128", 0],
  vae: ["119", 0],
  audio_vae: ["120", 0],
  "ref_audios.ref_audio_0": ["152", 0],
};
audioCinematic["121"].inputs.samples = ["125", 0];
audioCinematic["122"].inputs.samples = ["903", 0];

const audioCinematicFields = r2vFields.map((field) =>
  field.id === "reference_image_2" ? { ...field, required: false } : field,
);
const lastImageIndex = audioCinematicFields.findIndex((field) => field.id === "reference_image_9");
audioCinematicFields.splice(lastImageIndex + 1, 0, {
  id: "reference_audio",
  source: "audio",
  role: "reference_audio",
  order: 0,
  node: "152",
  input: "audio",
  name: "参考音色",
  type: "audio",
});

writeWorkflow("h3-r2v-audio-cinematic-upscaled", audioCinematic, {
  title: "MiniMax H3 音色电影级 + Latent 2x",
  capability: "video",
  protocol: "local-comfyui-video",
  operations: ["reference_to_video"],
  pool: "h3-video",
  catalog_status: "candidate",
  fields: audioCinematicFields,
});

const qwen = {
  "451": {
    class_type: "UNETLoader",
    inputs: { unet_name: "Qwen/qwen_image_2.1_int8_convrot.safetensors", weight_dtype: "default" },
    _meta: { title: "Qwen Image 2.1 int8" },
  },
  "452": {
    class_type: "TextEncodeQwenImage21",
    inputs: { clip: ["453", 0], prompt: "", negative_prompt: "", resolution: 1024 },
    _meta: { title: "Qwen 2.1 文本编码" },
  },
  "453": {
    class_type: "CLIPLoader",
    inputs: { clip_name: "qwen3vl_8b_int8_convrot.safetensors", type: "qwen_image", device: "default" },
    _meta: { title: "Qwen3VL 8B" },
  },
  "454": {
    class_type: "VAELoader",
    inputs: { vae_name: "qwen_image_2.1_vae_bf16.safetensors" },
    _meta: { title: "Qwen Image 2.1 VAE" },
  },
  "456": { class_type: "EmptyLatentImage", inputs: { width: 1024, height: 1024, batch_size: 1 } },
  "457": { class_type: "VAEDecode", inputs: { samples: ["458", 0], vae: ["454", 0] } },
  "458": {
    class_type: "KSampler",
    inputs: {
      model: ["451", 0],
      positive: ["452", 0],
      negative: ["452", 1],
      latent_image: ["456", 0],
      seed: 0,
      steps: 25,
      cfg: 1,
      sampler_name: "euler",
      scheduler: "simple",
      denoise: 1,
    },
  },
  "461": { class_type: "SaveImageAdvanced", inputs: { images: ["457", 0], filename_prefix: "yingce/qwen-image-21", format: "png", "format.bit_depth": "8-bit", "format.input_color_space": "sRGB" } },
};
writeWorkflow("qwen-image-21-t2i-25step", qwen, {
  title: "Qwen Image 2.1 25-step（eggs Original_03）",
  capability: "image",
  protocol: "local-comfyui-image",
  operations: ["text_to_image"],
  pool: "image",
  catalog_status: "candidate",
  fields: [
    { id: "prompt", source: "prompt", node: "452", input: "prompt", name: "提示词", type: "textarea", required: true },
    { id: "width", source: "width", node: "456", input: "width", name: "宽度", type: "integer", default: 1024, min: 256, max: 4096 },
    { id: "height", source: "height", node: "456", input: "height", name: "高度", type: "integer", default: 1024, min: 256, max: 4096 },
    { id: "count", source: "count", node: "456", input: "batch_size", name: "数量", type: "integer", default: 1, min: 1, max: 4 },
    { id: "seed", source: "seed", node: "458", input: "seed", name: "种子", type: "integer", random_enabled: true },
  ],
});

const krea = {
  unet: {
    class_type: "UNETLoader",
    inputs: { unet_name: "krea2/moodyAmateurMixKrea2_4RawStudioShot_int8.safetensors", weight_dtype: "default" },
  },
  clip: { class_type: "CLIPLoader", inputs: { clip_name: "krea2/qwen3vl_4b_fp8_scaled.safetensors", type: "krea2", device: "default" } },
  vae: { class_type: "VAELoader", inputs: { vae_name: "qwen_image_vae.safetensors" } },
  text: { class_type: "PrimitiveStringMultiline", inputs: { value: "" } },
  res: { class_type: "ResolutionSelector", inputs: { aspect_ratio: "9:16 (Portrait Widescreen)", megapixels: 1, multiple: 8 } },
  latent: { class_type: "EmptyLatentImage", inputs: { width: ["res", 0], height: ["res", 1], batch_size: 1 } },
  encode: { class_type: "CLIPTextEncode", inputs: { text: ["text", 0], clip: ["clip", 0] } },
  zero: { class_type: "ConditioningZeroOut", inputs: { conditioning: ["encode", 0] } },
  sampler: {
    class_type: "KSampler",
    inputs: { model: ["unet", 0], positive: ["encode", 0], negative: ["zero", 0], latent_image: ["latent", 0], seed: 0, steps: 10, cfg: 1, sampler_name: "euler", scheduler: "beta", denoise: 1 },
  },
  upscale: { class_type: "LatentUpscaleBy", inputs: { samples: ["sampler", 0], upscale_method: "bicubic", scale_by: 1.5 } },
  refiner: {
    class_type: "KSampler",
    inputs: { model: ["unet", 0], positive: ["encode", 0], negative: ["zero", 0], latent_image: ["upscale", 0], seed: 0, steps: 5, cfg: 1, sampler_name: "euler", scheduler: "beta", denoise: 0.5 },
  },
  decode: { class_type: "VAEDecode", inputs: { samples: ["refiner", 0], vae: ["vae", 0] } },
  save: { class_type: "SaveImage", inputs: { images: ["decode", 0], filename_prefix: "yingce/krea2-charactercard" } },
};
writeWorkflow("krea2-charactercard-two-pass", krea, {
  title: "Krea2 素人写真两阶段（eggs CharacterCard）",
  capability: "image",
  protocol: "local-comfyui-image",
  operations: ["text_to_image"],
  pool: "image",
  catalog_status: "candidate",
  fields: [
    { id: "prompt", source: "prompt", node: "text", input: "value", name: "提示词", type: "textarea", required: true },
    {
      id: "aspect_ratio",
      source: "aspect_ratio",
      node: "res",
      input: "aspect_ratio",
      name: "画面比例",
      type: "select",
      default: "9:16 (Portrait Widescreen)",
      options: ["1:1 (Square)", "2:3 (Portrait Photo)", "3:2 (Photo)", "3:4 (Portrait Standard)", "4:3 (Standard)", "9:16 (Portrait Widescreen)", "16:9 (Widescreen)", "21:9 (Ultrawide)"],
    },
    { id: "count", source: "count", node: "latent", input: "batch_size", name: "数量", type: "integer", default: 1, min: 1, max: 4 },
    { id: "seed", source: "seed", node: "sampler", input: "seed", name: "种子", type: "integer", random_enabled: true },
    { id: "seed_refiner", source: "seed", node: "refiner", input: "seed", name: "细化种子", type: "integer", random_enabled: true },
  ],
});

const imageUpscale = {
  "1": { class_type: "LoadImage", inputs: { image: "" } },
  "2": { class_type: "UpscaleModelLoader", inputs: { model_name: "OmniSR_X4_DIV2K.safetensors" } },
  "3": { class_type: "ImageUpscaleWithModel", inputs: { upscale_model: ["2", 0], image: ["1", 0] } },
  "4": { class_type: "SaveImage", inputs: { images: ["3", 0], filename_prefix: "yingce/omnisr-x4" } },
};
writeWorkflow("image-upscale-omnisr", imageUpscale, {
  title: "图片放大 OmniSR x4",
  capability: "image",
  protocol: "local-comfyui-image",
  operations: ["image_to_image"],
  pool: "image",
  catalog_status: "candidate",
  fields: [
    { id: "image", source: "image", role: "reference_image", node: "1", input: "image", name: "源图", type: "image", required: true },
  ],
});

const interpolation = {
  "1": { class_type: "LoadVideo", inputs: { file: "" } },
  "2": { class_type: "GetVideoComponents", inputs: { video: ["1", 0] } },
  "3": { class_type: "FrameInterpolationModelLoader", inputs: { model_name: "film_net_fp16.safetensors" } },
  "4": { class_type: "FrameInterpolate", inputs: { interp_model: ["3", 0], images: ["2", 0], multiplier: 2 } },
  "5": { class_type: "ComfyMathExpression", inputs: { expression: "a * 2", "values.a": ["2", 2] } },
  "6": {
    class_type: "CreateVideo",
    inputs: { images: ["4", 0], audio: ["2", 1], fps: ["5", 0], bit_depth: "auto", color_space: "sRGB", codec: "auto" },
  },
  "7": { class_type: "SaveVideo", inputs: { video: ["6", 0], filename_prefix: "yingce/frame-interpolation-2x", format: "auto", codec: "auto" } },
};
writeWorkflow("video-frame-interpolation-2x", interpolation, {
  title: "视频补帧 FILM 2x（eggs 官方模板）",
  capability: "video",
  protocol: "local-comfyui-video",
  operations: ["video_to_video"],
  pool: "video",
  catalog_status: "candidate",
  fields: [
    { id: "video", source: "video", role: "reference_video", node: "1", input: "file", name: "源视频", type: "video", required: true },
  ],
});

console.log("Generated eggs candidate workflows under", workflows);
