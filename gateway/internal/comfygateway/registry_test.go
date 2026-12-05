package comfygateway

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRegistryLoadsAPIWorkflowAndConfig(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "qwen-t2i.json"), `{
		"1": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"2": {"class_type": "SaveImage", "inputs": {"images": ["1", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "qwen-t2i.config.json"), `{
		"title": "Qwen 文生图",
		"capability": "image",
		"pool": "image",
		"fields": [{
			"id": "prompt",
			"source": "prompt",
			"node": "1",
			"input": "text",
			"name": "提示词",
			"type": "textarea",
			"required": true
		}]
	}`)

	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	workflow, err := registry.Get("qwen-t2i")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if workflow.Title != "Qwen 文生图" || workflow.Capability != CapabilityImage || workflow.Pool != "image" {
		t.Fatalf("workflow metadata = %#v", workflow)
	}
	if len(workflow.Fields) != 1 || workflow.Fields[0].Source != FieldSourcePrompt {
		t.Fatalf("fields = %#v", workflow.Fields)
	}
	if len(workflow.Digest) != 64 {
		t.Fatalf("digest = %q", workflow.Digest)
	}
	list := registry.List()
	if len(list) != 1 || list[0].ID != "qwen-t2i" || list[0].OutputKind != CapabilityImage {
		t.Fatalf("list = %#v", list)
	}
}

func TestRegistryCatalogStatusDefaultsAndOverrides(t *testing.T) {
	dir := t.TempDir()
	graph := `{
		"1": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"2": {"class_type": "SaveImage", "inputs": {"images": ["1", 0]}}
	}`
	writeTestFile(t, filepath.Join(dir, "production.json"), graph)
	writeTestFile(t, filepath.Join(dir, "production.config.json"), `{
		"capability": "image",
		"fields": [{"id":"prompt","source":"prompt","node":"1","input":"text","required":true}]
	}`)
	writeTestFile(t, filepath.Join(dir, "candidate.json"), graph)
	writeTestFile(t, filepath.Join(dir, "candidate.config.json"), `{
		"capability": "image",
		"catalog_status": "candidate",
		"fields": [{"id":"prompt","source":"prompt","node":"1","input":"text","required":true}]
	}`)

	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	production, _ := registry.Get("production")
	candidate, _ := registry.Get("candidate")
	if production.CatalogStatus != CatalogStatusProduction || candidate.CatalogStatus != CatalogStatusCandidate {
		t.Fatalf("catalog status = %q / %q", production.CatalogStatus, candidate.CatalogStatus)
	}
}

func TestRegistryRejectsInvalidCatalogStatus(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "bad.json"), `{
		"1": {"class_type": "SaveImage", "inputs": {"images": ["0", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "bad.config.json"), `{
		"capability": "image",
		"catalog_status": "preview"
	}`)

	_, err := LoadRegistry([]string{dir})
	if err == nil || !strings.Contains(err.Error(), "catalog_status") {
		t.Fatalf("error = %v, want invalid catalog_status", err)
	}
}

func TestRegistryRejectsUIGraph(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "legacy.json"), `{
		"nodes": [{"id": 1, "type": "SaveImage"}],
		"links": []
	}`)

	_, err := LoadRegistry([]string{dir})
	if err == nil || !strings.Contains(err.Error(), "API Graph") {
		t.Fatalf("error = %v, want API Graph rejection", err)
	}
}

func TestRegistryRejectsDuplicateWorkflowID(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	graph := `{
		"1": {"class_type": "SaveImage", "inputs": {"images": ["0", 0]}}
	}`
	writeTestFile(t, filepath.Join(first, "same.json"), graph)
	writeTestFile(t, filepath.Join(second, "same.json"), graph)

	_, err := LoadRegistry([]string{first, second})
	if err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("error = %v, want duplicate workflow error", err)
	}
}

func TestRegistryRejectsWorkflowWithoutOutputNode(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "missing-output.json"), `{
		"1": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}}
	}`)

	_, err := LoadRegistry([]string{dir})
	if err == nil || !strings.Contains(err.Error(), "输出节点") {
		t.Fatalf("error = %v, want output node rejection", err)
	}
}

func TestRegistryDoesNotLoadConfigAsWorkflow(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "only.config.json"), `{
		"title": "配置",
		"capability": "image"
	}`)

	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	if len(registry.List()) != 0 {
		t.Fatalf("workflows = %#v, want none", registry.List())
	}
}

func TestRegistryRejectsFieldWithMissingNodeInput(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "invalid-field.json"), `{
		"1": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"2": {"class_type": "SaveImage", "inputs": {"images": ["1", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "invalid-field.config.json"), `{
		"title": "无效字段",
		"capability": "image",
		"fields": [
			{"id": "prompt", "source": "prompt", "node": "1", "input": "missing", "required": true}
		]
	}`)

	_, err := LoadRegistry([]string{dir})
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("error = %v, want missing node input rejection", err)
	}
}

func TestRepositoryWorkflowsLoadWithOfficialModelsAndOperations(t *testing.T) {
	dir := filepath.Join("..", "..", "workflows")
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry(%s): %v", dir, err)
	}
	expected := map[string][]string{
		"qwen-image-2512-t2i":             {"text_to_image"},
		"qwen-image-edit-2511":            {"image_to_image"},
		"qwen-image-edit-2511-multi":      {"image_to_image"},
		"h3-t2v":                          {"text_to_video"},
		"h3-i2v":                          {"image_to_video"},
		"h3-r2v":                          {"reference_to_video"},
		"h3-i2v-first-last":               {"image_to_video"},
		"h3-r2v-audio":                    {"reference_to_video"},
		"h3-r2v-multimodal":               {"reference_to_video"},
		"sdxl-base-t2i":                   {"text_to_image"},
		"flux1-schnell-t2i":               {"text_to_image"},
		"wan21-t2v":                       {"text_to_video"},
		"wan21-i2v":                       {"image_to_video"},
		"qwen3-tts-voice-design":          {"text_to_speech"},
		"sdxl-juggernaut-t2i":             {"text_to_image"},
		"flux1-dev-t2i":                   {"text_to_image"},
		"z-image-turbo-t2i":               {"text_to_image"},
		"krea2-turbo-t2i":                 {"text_to_image"},
		"qwen-image-2512-lightning-4step": {"text_to_image"},
		"qwen-image-2512-realism-lora":    {"text_to_image"},
		"z-image-turbo-photoreal-lora":    {"text_to_image"},
		"wan22-t2v":                       {"text_to_video"},
		"wan22-i2v":                       {"image_to_video"},
		"qwen3-tts-serena":                {"text_to_speech"},
		"qwen3-tts-ryan":                  {"text_to_speech"},
		"indextts2-voice-clone":           {"voice_clone"},
		"h3-r2v-cinematic":                {"reference_to_video"},
		"h3-r2v-cinematic-upscaled":       {"reference_to_video"},
		"h3-r2v-audio-cinematic-upscaled": {"reference_to_video"},
		"h3-r2v-audio-cinematic-upscaled-source-audio": {"reference_to_video"},
		"h3-first-frame-audio-cinematic-tail-chain":    {"image_to_video"},
		"h3-mv-audio-spine-multishot":                  {"reference_to_video"},
		"h3-t2v-hq":                                    {"text_to_video"},
		"h3-i2v-hq":                                    {"image_to_video"},
		"h3-t2v-quality20":                             {"text_to_video"},
		"h3-i2v-quality20":                             {"image_to_video"},
		"h3-i2v-first-last-quality20":                  {"image_to_video"},
		"h3-r2v-quality20":                             {"reference_to_video"},
		"h3-r2v-audio-quality20":                       {"reference_to_video"},
		"h3-r2v-multimodal-quality20":                  {"reference_to_video"},
		"h3-r2v-cinematic-quality20":                   {"reference_to_video"},
		"qwen-image-21-t2i-25step":                     {"text_to_image"},
		"krea2-charactercard-two-pass":                 {"text_to_image"},
		"image-upscale-omnisr":                         {"image_to_image"},
		"video-frame-interpolation-2x":                 {"video_to_video"},
		"mv-video-interpolate-2x-long":                 {"video_to_video"},
		"mv-video-upscale-2x-long":                     {"video_to_video"},
		"mv-video-enhance-2x-long":                     {"video_to_video"},
		"mv-lipsync-wan22-s2v":                         {"reference_to_video"},
		"ace-step-1.5-turbo":                           {"text_to_music"},
		"ace-step-1.5-turbo-voice-ref":                 {"music_with_reference_voice"},
		"minimax-music3":                               {"text_to_music"},
	}
	list := registry.List()
	if len(list) != len(expected) {
		t.Fatalf("workflows = %#v, want %d", list, len(expected))
	}
	for id, operations := range expected {
		workflow, err := registry.Get(id)
		if err != nil {
			t.Fatalf("Get(%s): %v", id, err)
		}
		if !reflect.DeepEqual(workflow.Operations, operations) {
			t.Fatalf("%s operations = %#v, want %#v", id, workflow.Operations, operations)
		}
		for _, rawNode := range workflow.Graph {
			node, _ := rawNode.(map[string]any)
			input, _ := node["inputs"].(map[string]any)
			if value, ok := input["image"].(string); ok && value != "" {
				t.Fatalf("%s leaves author media path %q", id, value)
			}
		}
	}

	assertWorkflowModel(t, registry, "qwen-image-2512-t2i", "238:226", "unet_name", "Qwen-Image_ComfyUI/qwen_image_2512_fp8_e4m3fn.safetensors")
	assertWorkflowModel(t, registry, "qwen-image-edit-2511", "170:161", "unet_name", "Qwen-Image-Edit_ComfyUI/qwen_image_edit_2511_fp8mixed.safetensors")
	assertWorkflowModel(t, registry, "h3-t2v", "140:127", "unet_name", "minimax_h3_fl2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-i2v", "105:6", "unet_name", "minimax_h3_fl2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-r2v", "127", "unet_name", "minimax_h3_ref2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-i2v-first-last", "105:6", "unet_name", "minimax_h3_fl2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-r2v-audio", "127", "unet_name", "minimax_h3_ref2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-r2v-audio-cinematic-upscaled", "127", "unet_name", "minimax_h3_ref2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "h3-r2v-multimodal", "127", "unet_name", "minimax_h3_ref2va_pruned_int8_convrot.safetensors")
	assertWorkflowModel(t, registry, "sdxl-base-t2i", "10", "ckpt_name", "SDXL/sd_xl_base_1.0.safetensors")
	assertWorkflowModel(t, registry, "flux1-schnell-t2i", "10", "unet_name", "flux1-schnell.sft")
	assertWorkflowModel(t, registry, "wan21-t2v", "10", "unet_name", "wan2.1/wan2.1_t2v_1.3B_fp16.safetensors")
	assertWorkflowModel(t, registry, "wan21-i2v", "10", "unet_name", "wan2.1/wan2.1_i2v_480p_14B_fp8_e4m3fn.safetensors")
}

func TestWorkflowConfigCanSelectLocalComfyProtocol(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "native.json"), `{
		"1": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"2": {"class_type": "SaveImage", "inputs": {"images": ["1", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "native.config.json"), `{
		"title": "本地原生协议",
		"capability": "image",
		"protocol": "local-comfyui-image",
		"fields": [
			{"id": "prompt", "source": "prompt", "node": "1", "input": "text", "required": true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := registry.Get("native")
	if err != nil {
		t.Fatal(err)
	}
	if workflow.Protocol != "local-comfyui-image" {
		t.Fatalf("protocol = %q", workflow.Protocol)
	}
}

func assertWorkflowModel(t *testing.T, registry *Registry, workflowID string, nodeID string, input string, want string) {
	t.Helper()
	workflow, err := registry.Get(workflowID)
	if err != nil {
		t.Fatalf("Get(%s): %v", workflowID, err)
	}
	node, _ := workflow.Graph[nodeID].(map[string]any)
	inputs, _ := node["inputs"].(map[string]any)
	if got := inputs[input]; got != want {
		t.Fatalf("%s %s.%s = %#v, want %q", workflowID, nodeID, input, got, want)
	}
}

func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
