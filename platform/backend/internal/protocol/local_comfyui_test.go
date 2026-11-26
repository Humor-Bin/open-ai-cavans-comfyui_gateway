package protocol_test

import (
	"context"
	"encoding/json"
	"testing"

	"yingce/backend/internal/protocol"
)

func TestLocalComfyUIImageAdapterBuildsNativeCreateRequest(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-image")
	if !ok {
		t.Fatal("local-comfyui-image is not registered")
	}
	if adapter.Metadata().Execution != "declarative" {
		t.Fatalf("execution = %q, want declarative", adapter.Metadata().Execution)
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		BaseURL: "http://127.0.0.1:8799",
		Request: protocol.GenerationRequest{
			Capability:  protocol.CapabilityImage,
			Model:       "qwen-image-edit-2511",
			Prompt:      "把背景换成雨夜",
			AspectRatio: "3:4",
			ImageCount:  1,
			Operation:   "image_to_image",
			Images: []protocol.MediaReference{{
				ID: "source", DataURL: "data:image/png;base64,AAAA", Role: "edit_source", Order: 0,
			}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	if spec.Method != "POST" || spec.Path != "/v1/tasks" {
		t.Fatalf("request = %s %s", spec.Method, spec.Path)
	}
	body := spec.Body.(map[string]any)
	if body["workflowId"] != "qwen-image-edit-2511" || body["capability"] != "image" || body["operation"] != "image_to_image" {
		t.Fatalf("body = %#v", body)
	}
	if body["width"] != 1024 || body["height"] != 1360 || body["count"] != 1 {
		t.Fatalf("dimensions/count = %#v", body)
	}
	images, _ := body["images"].([]any)
	if len(images) != 1 {
		t.Fatalf("images = %#v", body["images"])
	}
	image := images[0].(map[string]any)
	if image["dataUrl"] != "data:image/png;base64,AAAA" || image["role"] != "reference_image" {
		t.Fatalf("image = %#v", image)
	}
}

func TestLocalComfyUIVideoAdapterBuildsFirstFrameAndDuration(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability:  protocol.CapabilityVideo,
			Model:       "h3-i2v",
			Prompt:      "人物缓慢转头",
			AspectRatio: "9:16",
			Duration:    5,
			Operation:   "image_to_video",
			Images: []protocol.MediaReference{{
				ID: "first", URL: "data:image/png;base64,AAAA", Role: "first_frame", Order: 0,
			}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	body := spec.Body.(map[string]any)
	if body["workflowId"] != "h3-i2v" || body["duration"] != 5 {
		t.Fatalf("body = %#v", body)
	}
	if _, exists := body["fps"]; exists {
		t.Fatalf("fps must keep the workflow default unless explicitly requested: %#v", body)
	}
	images := body["images"].([]any)
	image := images[0].(map[string]any)
	if image["dataUrl"] != "data:image/png;base64,AAAA" || image["role"] != "first_frame" {
		t.Fatalf("image = %#v", image)
	}
}

func TestLocalComfyUIVideoAdapterSendsExplicitFPS(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability: protocol.CapabilityVideo,
			Model:      "h3-t2v",
			Prompt:     "测试显式帧率",
			Output:     protocol.OutputOptions{FPS: 24},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	if fps := spec.Body.(map[string]any)["fps"]; fps != 24.0 {
		t.Fatalf("fps = %#v", fps)
	}
}

func TestLocalComfyUIVideoAdapterInfersReferenceOperationForVideoAndAudio(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability: protocol.CapabilityVideo,
			Model:      "h3-r2v-multimodal",
			Prompt:     "保持参考视频动作，并使用参考音色演唱",
			Videos: []protocol.MediaReference{{
				ID: "motion", DataURL: "data:video/mp4;base64,AAAA", Kind: "video", Role: "reference_video", Order: 0,
			}},
			Audios: []protocol.MediaReference{{
				ID: "voice", DataURL: "data:audio/wav;base64,BBBB", Kind: "audio", Role: "reference_audio", Order: 0,
			}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	body := spec.Body.(map[string]any)
	if body["operation"] != "reference_to_video" {
		t.Fatalf("operation = %#v", body["operation"])
	}
	videos, _ := body["videos"].([]any)
	audios, _ := body["audios"].([]any)
	if len(videos) != 1 || videos[0].(map[string]any)["role"] != "reference_video" {
		t.Fatalf("videos = %#v", body["videos"])
	}
	if len(audios) != 1 || audios[0].(map[string]any)["role"] != "reference_audio" {
		t.Fatalf("audios = %#v", body["audios"])
	}
}

func TestLocalComfyUIVideoAdapterNormalizesStaleOperationForVideoAndAudio(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability: protocol.CapabilityVideo,
			Model:      "h3-r2v-multimodal",
			Prompt:     "使用参考素材生成带音轨的视频",
			Operation:  "image_to_video",
			Videos:     []protocol.MediaReference{{DataURL: "data:video/mp4;base64,AAAA", Role: "reference_video"}},
			Audios:     []protocol.MediaReference{{DataURL: "data:audio/wav;base64,BBBB", Role: "reference_audio"}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	body := spec.Body.(map[string]any)
	if body["operation"] != "reference_to_video" {
		t.Fatalf("operation = %#v", body["operation"])
	}
}

func TestLocalComfyUIAudioAdapterBuildsVoiceControlsAndReferenceAudio(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-audio")
	if !ok {
		t.Fatal("local-comfyui-audio is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability: protocol.CapabilityAudio,
			Model:      "indextts2-voice-clone",
			Prompt:     "这句台词需要有克制的悲伤。",
			Extra: map[string]any{
				"audioLanguage":     "Chinese",
				"audioSpeed":        "0.92",
				"audioInstructions": "低沉、贴近耳边",
			},
			ProviderOptions: map[string]map[string]any{
				"local-comfyui-audio": {"emotion": "Sad"},
			},
			Audios: []protocol.MediaReference{{
				DataURL: "data:audio/wav;base64,AAAA", Kind: "audio", Role: "reference_audio", Order: 0,
			}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	body := spec.Body.(map[string]any)
	if body["instructions"] != "低沉、贴近耳边" || body["language"] != "Chinese" || body["speed"] != 0.92 || body["emotion"] != "Sad" {
		t.Fatalf("body = %#v", body)
	}
	audios, _ := body["audios"].([]any)
	if len(audios) != 1 || audios[0].(map[string]any)["role"] != "reference_audio" {
		t.Fatalf("audios = %#v", body["audios"])
	}
}

func TestLocalComfyUIMediaDoesNotSendDisplayNameAsUploadedFile(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{
		Request: protocol.GenerationRequest{
			Capability: protocol.CapabilityVideo,
			Model:      "h3-r2v-multimodal",
			Prompt:     "使用连接的素材生成",
			Operation:  "reference_to_video",
			Images: []protocol.MediaReference{{
				Name: "竖屏短剧女主定妆照", DataURL: "data:image/png;base64,AAAA", Role: "reference_image",
			}},
			Videos: []protocol.MediaReference{{
				Name: "参考视频", DataURL: "data:video/mp4;base64,BBBB", Role: "reference_video",
			}},
			Audios: []protocol.MediaReference{{
				Name: "参考音色", DataURL: "data:audio/wav;base64,CCCC", Role: "reference_audio",
			}},
		},
	})
	if err != nil {
		t.Fatalf("BuildCreate: %v", err)
	}
	body := spec.Body.(map[string]any)
	for _, key := range []string{"images", "videos", "audios"} {
		items := body[key].([]any)
		if len(items) != 1 {
			t.Fatalf("%s = %#v", key, body[key])
		}
		if _, exists := items[0].(map[string]any)["name"]; exists {
			t.Fatalf("%s display name leaked as uploaded ComfyUI filename: %#v", key, items[0])
		}
	}
}

func TestLocalComfyUIParsesCreateAndPoll(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-image")
	if !ok {
		t.Fatal("local-comfyui-image is not registered")
	}
	created, err := adapter.ParseCreate(context.Background(), []byte(`{"taskId":"prompt-1","status":"queued"}`))
	if err != nil {
		t.Fatalf("ParseCreate: %v", err)
	}
	if created.TaskID != "prompt-1" || created.Status != protocol.StatusPending {
		t.Fatalf("created = %#v", created)
	}
	poll, err := adapter.BuildPoll(context.Background(), protocol.PollContext{TaskID: "prompt-1"})
	if err != nil {
		t.Fatalf("BuildPoll: %v", err)
	}
	if poll.Method != "GET" || poll.Path != "/v1/tasks/prompt-1" {
		t.Fatalf("poll = %s %s", poll.Method, poll.Path)
	}
	state, err := adapter.ParsePoll(context.Background(), protocol.PollContext{TaskID: "prompt-1"}, []byte(`{
		"taskId":"prompt-1",
		"status":"succeeded",
		"outputs":[{"kind":"image","url":"/view?filename=result.png&type=output","mimeType":"image/png","nodeId":"60"}]
	}`))
	if err != nil {
		t.Fatalf("ParsePoll: %v", err)
	}
	if state.Status != protocol.StatusSucceeded || len(state.Result.Images) != 1 {
		raw, _ := json.Marshal(state)
		t.Fatalf("state = %s", raw)
	}
	if state.Result.Images[0].URL != "/view?filename=result.png&type=output" || state.Result.Images[0].MIMEType != "image/png" {
		t.Fatalf("image = %#v", state.Result.Images[0])
	}
}

func TestLocalComfyUIPollPreservesQueueStageAndPosition(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	poll, err := adapter.ParsePoll(context.Background(), protocol.PollContext{TaskID: "queued-1"}, []byte(`{
		"taskId":"queued-1",
		"status":"queued",
		"stage":"排队中 · 前面 2 项",
		"queueAhead":2,
		"position":3
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if poll.Status != protocol.StatusPending || poll.Stage != "排队中 · 前面 2 项" || poll.QueueAhead != 2 {
		t.Fatalf("poll = %#v", poll)
	}
}

func TestLocalComfyUIBuildsTargetedCancel(t *testing.T) {
	adapter, ok := protocol.Builtins().Resolve("local-comfyui-video")
	if !ok {
		t.Fatal("local-comfyui-video is not registered")
	}
	spec, err := adapter.BuildCancel(context.Background(), protocol.PollContext{TaskID: "prompt-2"})
	if err != nil {
		t.Fatalf("BuildCancel: %v", err)
	}
	if spec.Method != "DELETE" || spec.Path != "/v1/tasks/prompt-2" {
		t.Fatalf("cancel = %s %s", spec.Method, spec.Path)
	}
}
