package comfygateway

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindWritesPromptMediaNumbersAndSeed(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	seed := int64(42)
	width := 768
	height := 1344
	duration := 5.0

	graph, err := Bind(workflow, BindValues{
		Prompt: "人物缓慢转头",
		Images: []MediaValue{
			{Name: "first.png", Role: "first_frame"},
			{Name: "reference.png", Role: "reference_image"},
		},
		Duration:    &duration,
		Width:       &width,
		Height:      &height,
		Seed:        &seed,
		AspectRatio: "9:16",
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if got := graphInputString(t, graph, "10", "text"); got != "人物缓慢转头" {
		t.Fatalf("prompt = %q", got)
	}
	if got := graphInputString(t, graph, "11", "image"); got != "first.png" {
		t.Fatalf("first frame = %q", got)
	}
	if got := graphInputString(t, graph, "12", "image"); got != "reference.png" {
		t.Fatalf("reference = %q", got)
	}
	if got := graphInputNumber(t, graph, "20", "value"); got != "5" {
		t.Fatalf("duration = %q", got)
	}
	if got := graphInputNumber(t, graph, "21", "width"); got != "768" {
		t.Fatalf("width = %q", got)
	}
	if got := graphInputNumber(t, graph, "21", "height"); got != "1344" {
		t.Fatalf("height = %q", got)
	}
	if got := graphInputNumber(t, graph, "30", "noise_seed"); got != "42" {
		t.Fatalf("seed = %q", got)
	}
	if got := graphInputString(t, graph, "21", "aspect_ratio"); got != "9:16 (Portrait Widescreen)" {
		t.Fatalf("aspect ratio = %q", got)
	}
}

func TestBindMapsVideoResolutionProfiles(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	tests := []struct {
		resolution string
		want       string
	}{
		{resolution: "480p", want: "0.4"},
		{resolution: "720p", want: "0.9"},
		{resolution: "1080p", want: "2"},
		{resolution: "480p 9:16", want: "0.4"},
		{resolution: "720p 16:9", want: "0.9"},
		{resolution: "1080p 1:1", want: "2"},
	}
	for _, test := range tests {
		t.Run(test.resolution, func(t *testing.T) {
			graph, err := Bind(workflow, BindValues{
				Prompt:     "雨夜人物回头",
				Images:     []MediaValue{{Name: "first.png", Role: "first_frame"}},
				Resolution: test.resolution,
			})
			if err != nil {
				t.Fatalf("Bind: %v", err)
			}
			if got := graphInputNumber(t, graph, "21", "megapixels"); got != test.want {
				t.Fatalf("resolution megapixels = %q, want %s", got, test.want)
			}
		})
	}
}

func TestBindDoesNotMutateRegisteredGraph(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	before, _ := json.Marshal(workflow.Graph)
	seed := int64(7)
	if _, err := Bind(workflow, BindValues{
		Prompt: "new",
		Images: []MediaValue{{Name: "first.png", Role: "first_frame"}},
		Seed:   &seed,
	}); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	after, _ := json.Marshal(workflow.Graph)
	if string(before) != string(after) {
		t.Fatalf("registered graph mutated:\nbefore=%s\nafter=%s", before, after)
	}
}

func TestBindPrunesUnboundOptionalMediaNodes(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "optional.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"11": {"class_type": "LoadImage", "inputs": {"image": ""}},
		"12": {"class_type": "LoadImage", "inputs": {"image": ""}},
		"20": {"class_type": "MiniMaxH3ReferenceToVideo", "inputs": {
			"prompt": ["10", 0],
			"ref_images.ref_image_0": ["11", 0],
			"ref_images.ref_image_1": ["12", 0]
		}},
		"99": {"class_type": "SaveVideo", "inputs": {"video": ["20", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "optional.config.json"), `{
		"title": "可选参考图",
		"capability": "video",
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true},
			{"id":"image_0","source":"image","role":"reference_image","order":0,"node":"11","input":"image","required":true},
			{"id":"image_1","source":"image","role":"reference_image","order":1,"node":"12","input":"image"}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	workflow, err := registry.Get("optional")
	if err != nil {
		t.Fatal(err)
	}
	graph, err := Bind(workflow, BindValues{
		Prompt: "test",
		Images: []MediaValue{{Name: "one.png", Role: "reference_image", Order: 0}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if _, exists := graph["12"]; exists {
		t.Fatalf("unbound optional LoadImage was not pruned: %+v", graph["12"])
	}
	node := mustGraphNode(t, graph, "20")
	inputs := node["inputs"].(map[string]any)
	if _, exists := inputs["ref_images.ref_image_1"]; exists {
		t.Fatalf("unbound optional link was not pruned: %+v", inputs)
	}
	if graphInputString(t, graph, "11", "image") != "one.png" {
		t.Fatalf("bound optional image changed: %+v", graph["11"])
	}
}

func TestBindRejectsMissingRequiredPrompt(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	_, err := Bind(workflow, BindValues{})
	if err == nil || !strings.Contains(err.Error(), "提示词") {
		t.Fatalf("error = %v, want missing prompt", err)
	}
}

func TestBindRejectsMissingMediaSlot(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	_, err := Bind(workflow, BindValues{
		Prompt: "test",
		Images: []MediaValue{{Name: "reference.png", Role: "reference_image"}},
	})
	if err == nil || !strings.Contains(err.Error(), "first_frame") {
		t.Fatalf("error = %v, want missing first_frame", err)
	}
}

func TestBindRejectsUnknownNodeInput(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	workflow.Fields = append(workflow.Fields, WorkflowField{
		ID: "bad", Source: FieldSourcePrompt, Node: "missing", Input: "text", Required: true,
	})
	_, err := Bind(workflow, BindValues{
		Prompt: "test",
		Images: []MediaValue{{Name: "first.png", Role: "first_frame"}},
	})
	if err == nil || !strings.Contains(err.Error(), "missing.text") {
		t.Fatalf("error = %v, want missing node input", err)
	}
}

func TestBindRejectsMediaRoleNotDeclaredByWorkflow(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	_, err := Bind(workflow, BindValues{
		Prompt: "test",
		Images: []MediaValue{{Name: "unexpected.png", Role: "last_frame"}},
	})
	if err == nil || !strings.Contains(err.Error(), "last_frame") {
		t.Fatalf("error = %v, want undeclared media role", err)
	}
}

func TestBindRejectsMediaKindNotDeclaredByWorkflow(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	_, err := Bind(workflow, BindValues{
		Prompt: "test",
		Videos: []MediaValue{{Name: "unexpected.mp4", Role: "reference_image"}},
	})
	if err == nil || !strings.Contains(err.Error(), "视频") {
		t.Fatalf("error = %v, want undeclared media kind", err)
	}
}

func TestBindRejectsAspectRatioOutsideWorkflowOptions(t *testing.T) {
	workflow := loadBindTestWorkflow(t)
	_, err := Bind(workflow, BindValues{
		Prompt:      "test",
		Images:      []MediaValue{{Name: "first.png", Role: "first_frame"}},
		AspectRatio: "4:5",
	})
	if err == nil || !strings.Contains(err.Error(), "4:5") {
		t.Fatalf("error = %v, want unsupported aspect ratio", err)
	}
}

func TestBindWritesAudioVoiceControls(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "voice.json"), `{
		"10": {"class_type": "PrimitiveStringMultiline", "inputs": {"value": ""}},
		"11": {"class_type": "PrimitiveString", "inputs": {"value": ""}},
		"12": {"class_type": "PrimitiveString", "inputs": {"value": ""}},
		"13": {"class_type": "PrimitiveFloat", "inputs": {"value": 1}},
		"14": {"class_type": "PrimitiveString", "inputs": {"value": "Neutral"}},
		"15": {"class_type": "LoadAudio", "inputs": {"audio": ""}},
		"99": {"class_type": "SaveAudio", "inputs": {"audio": ["14", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "voice.config.json"), `{
		"title": "音色测试",
		"capability": "audio",
		"operations": ["voice_clone"],
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"value","required":true},
			{"id":"instructions","source":"instructions","node":"11","input":"value"},
			{"id":"language","source":"language","node":"12","input":"value"},
			{"id":"speed","source":"speed","node":"13","input":"value","type":"number"},
			{"id":"emotion","source":"emotion","node":"14","input":"value"},
			{"id":"reference_audio","source":"audio","role":"reference_audio","node":"15","input":"audio","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	workflow, err := registry.Get("voice")
	if err != nil {
		t.Fatal(err)
	}
	speed := 0.92
	graph, err := Bind(workflow, BindValues{
		Prompt:       "悲伤地说出这句台词",
		Instructions: "低沉、贴近耳边",
		Language:     "Chinese",
		Speed:        &speed,
		Emotion:      "Sad",
		Audios:       []MediaValue{{Name: "voice.wav", Role: "reference_audio"}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if got := graphInputString(t, graph, "11", "value"); got != "低沉、贴近耳边" {
		t.Fatalf("instructions = %q", got)
	}
	if got := graphInputString(t, graph, "12", "value"); got != "Chinese" {
		t.Fatalf("language = %q", got)
	}
	if got := graphInputNumber(t, graph, "13", "value"); got != "0.92" {
		t.Fatalf("speed = %q", got)
	}
	if got := graphInputString(t, graph, "14", "value"); got != "Sad" {
		t.Fatalf("emotion = %q", got)
	}
}

func TestBindWritesMusicControlsAndReferenceAudio(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "music.json"), `{
		"10": {"class_type": "PrimitiveStringMultiline", "inputs": {"value": ""}},
		"11": {"class_type": "PrimitiveStringMultiline", "inputs": {"value": ""}},
		"12": {"class_type": "PrimitiveStringMultiline", "inputs": {"value": ""}},
		"13": {"class_type": "PrimitiveInt", "inputs": {"value": 120}},
		"14": {"class_type": "PrimitiveString", "inputs": {"value": "E minor"}},
		"15": {"class_type": "PrimitiveFloat", "inputs": {"value": 120}},
		"16": {"class_type": "LoadAudio", "inputs": {"audio": ""}},
		"99": {"class_type": "SaveAudio", "inputs": {"audio": ["10", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "music.config.json"), `{
		"title": "歌曲测试",
		"capability": "audio",
		"operations": ["text_to_music", "music_with_reference_voice"],
		"fields": [
			{"id":"lyrics","source":"lyrics","node":"10","input":"value","required":true},
			{"id":"tags","source":"tags","node":"11","input":"value","required":true},
			{"id":"voice_description","source":"voice_description","node":"12","input":"value"},
			{"id":"bpm","source":"bpm","node":"13","input":"value","type":"integer"},
			{"id":"keyscale","source":"keyscale","node":"14","input":"value"},
			{"id":"duration","source":"duration","node":"15","input":"value"},
			{"id":"reference_audio","source":"audio","role":"reference_audio","node":"16","input":"audio","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	workflow, err := registry.Get("music")
	if err != nil {
		t.Fatal(err)
	}
	duration := 30.0
	bpm := int64(96)
	graph, err := Bind(workflow, BindValues{
		Lyrics:           "[Verse]\n灯火落在江面",
		Tags:             "Mandarin pop, warm female alto",
		VoiceDescription: "低音区温暖、略带沙哑的年轻女声",
		BPM:              &bpm,
		KeyScale:         "D major",
		Duration:         &duration,
		Audios:           []MediaValue{{Name: "voice.wav", Role: "reference_audio"}},
	})
	if err != nil {
		t.Fatalf("Bind: %v", err)
	}
	if got := graphInputString(t, graph, "10", "value"); got != "[Verse]\n灯火落在江面" {
		t.Fatalf("lyrics = %q", got)
	}
	if got := graphInputString(t, graph, "11", "value"); got != "Mandarin pop, warm female alto" {
		t.Fatalf("tags = %q", got)
	}
	if got := graphInputString(t, graph, "12", "value"); got != "低音区温暖、略带沙哑的年轻女声" {
		t.Fatalf("voice description = %q", got)
	}
	if got := graphInputNumber(t, graph, "13", "value"); got != "96" {
		t.Fatalf("bpm = %q", got)
	}
	if got := graphInputString(t, graph, "14", "value"); got != "D major" {
		t.Fatalf("keyscale = %q", got)
	}
	if got := graphInputNumber(t, graph, "15", "value"); got != "30" {
		t.Fatalf("duration = %q", got)
	}
	if got := graphInputString(t, graph, "16", "audio"); got != "voice.wav" {
		t.Fatalf("reference audio = %q", got)
	}
}

func loadBindTestWorkflow(t *testing.T) *Workflow {
	t.Helper()
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "test.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"11": {"class_type": "LoadImage", "inputs": {"image": "default-first.png"}},
		"12": {"class_type": "LoadImage", "inputs": {"image": "default-reference.png"}},
		"20": {"class_type": "PrimitiveFloat", "inputs": {"value": 1}},
		"21": {"class_type": "ResolutionSelector", "inputs": {"width": 512, "height": 512, "aspect_ratio": "1:1 (Square)", "megapixels": 0.4}},
		"30": {"class_type": "RandomNoise", "inputs": {"noise_seed": 1}},
		"99": {"class_type": "SaveVideo", "inputs": {"video": ["30", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "test.config.json"), `{
		"title": "测试视频",
		"capability": "video",
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","name":"提示词","required":true},
			{"id":"first_frame","source":"image","role":"first_frame","node":"11","input":"image","name":"首帧","required":true},
			{"id":"reference","source":"image","role":"reference_image","node":"12","input":"image","name":"参考图"},
			{"id":"duration","source":"duration","node":"20","input":"value","name":"时长"},
			{"id":"width","source":"width","node":"21","input":"width","name":"宽度"},
			{"id":"height","source":"height","node":"21","input":"height","name":"高度"},
			{"id":"resolution","source":"resolution","node":"21","input":"megapixels","name":"清晰度","type":"select","default":"480p","options":["480p","720p","1080p"]},
			{"id":"aspect_ratio","source":"aspect_ratio","node":"21","input":"aspect_ratio","name":"比例","options":["1:1 (Square)","9:16 (Portrait Widescreen)","16:9 (Widescreen)"]},
			{"id":"seed","source":"seed","node":"30","input":"noise_seed","name":"种子"}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	workflow, err := registry.Get("test")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return workflow
}

func graphInputString(t *testing.T, graph map[string]any, nodeID string, input string) string {
	t.Helper()
	node := mustGraphNode(t, graph, nodeID)
	value, _ := node["inputs"].(map[string]any)[input].(string)
	return value
}

func graphInputNumber(t *testing.T, graph map[string]any, nodeID string, input string) string {
	t.Helper()
	node := mustGraphNode(t, graph, nodeID)
	switch value := node["inputs"].(map[string]any)[input].(type) {
	case json.Number:
		return value.String()
	case float64:
		return fmt.Sprintf("%v", value)
	case int:
		return fmt.Sprintf("%d", value)
	case int64:
		return fmt.Sprintf("%d", value)
	default:
		t.Fatalf("%s.%s = %#v, want numeric value", nodeID, input, node["inputs"].(map[string]any)[input])
		return ""
	}
}

func mustGraphNode(t *testing.T, graph map[string]any, nodeID string) map[string]any {
	t.Helper()
	node, ok := graph[nodeID].(map[string]any)
	if !ok {
		t.Fatalf("node %s missing", nodeID)
	}
	if _, ok := node["inputs"].(map[string]any); !ok {
		t.Fatalf("node %s inputs invalid", nodeID)
	}
	return node
}
