package comfygateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSignedViewRejectsTampering(t *testing.T) {
	server := &Server{viewSecret: "view-secret", viewTTL: time.Minute}
	path := server.signedViewPath(ComfyOutput{Filename: "result.png", Type: "output"})
	parsed, err := url.Parse(path)
	if err != nil {
		t.Fatalf("parse signed view: %v", err)
	}
	if !server.validViewSignature(parsed.Query()) {
		t.Fatal("fresh signed view should be valid")
	}
	query := cloneValues(parsed.Query())
	query.Set("filename", "other.png")
	if server.validViewSignature(query) {
		t.Fatal("tampered view signature should fail")
	}
}

func TestGatewayBearerAuthentication(t *testing.T) {
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry,
		Comfy:    NewComfyClient("http://127.0.0.1:1", http.DefaultClient),
		APIToken: "prod-secret",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	response, err := http.Get(gateway.URL + "/v1/models")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", response.StatusCode)
	}

	request, _ := http.NewRequest(http.MethodGet, gateway.URL+"/v1/models", nil)
	request.Header.Set("Authorization", "Bearer prod-secret")
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("authorized GET: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("authorized status = %d", response.StatusCode)
	}
}

func TestAutoDLCompatCancelsOwnedTask(t *testing.T) {
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	var interrupted atomic.Bool
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{},
				"queue_pending": []any{[]any{1, "autodl-cancel-1", map[string]any{}, map[string]any{}}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{})
		default:
			t.Fatalf("unexpected ComfyUI request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	server.tasks.Add(&storedTask{ID: "autodl-cancel-1", WorkflowID: "workflow", Status: "queued"})
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	request, _ := http.NewRequest(http.MethodDelete, gateway.URL+"/api/v1/comfyui/comfyui_workflow/result/autodl-cancel-1", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("status = %d body=%s", response.StatusCode, data)
	}
	var payload struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Data.Status != "cancelled" || interrupted.Load() {
		t.Fatalf("payload = %#v interrupted = %v", payload, interrupted.Load())
	}
}

func TestAutoDLCompatReturnsProgress(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/history/progress-1":
			writeJSON(t, w, map[string]any{})
		case r.Method == http.MethodGet && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{[]any{1, "progress-1", map[string]any{}, map[string]any{}}},
				"queue_pending": []any{},
			})
		default:
			t.Fatalf("unexpected ComfyUI request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: &Registry{workflows: map[string]*Workflow{}},
		Comfy:    NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	server.tasks.Add(&storedTask{
		ID: "progress-1", WorkflowID: "workflow", Status: "processing",
		Progress: 40, ProgressText: "采样 8/20", NodeID: "42",
	})
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	request, _ := http.NewRequest(http.MethodGet, gateway.URL+"/api/v1/comfyui/comfyui_workflow/result/progress-1", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer response.Body.Close()
	var payload struct {
		Data struct {
			Status       string `json:"status"`
			Progress     int    `json:"progress"`
			ProgressText string `json:"progress_text"`
			NodeID       string `json:"node_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Data.Status != "processing" || payload.Data.Progress != 40 || payload.Data.ProgressText != "采样 8/20" || payload.Data.NodeID != "42" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestMusicTasksCreateACEAndReturnAudio(t *testing.T) {
	var submitted map[string]any
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/prompt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode prompt: %v", err)
			}
			submitted, _ = body["prompt"].(map[string]any)
			writeJSON(t, w, map[string]any{"prompt_id": "music-1"})
		case "/history/music-1":
			writeJSON(t, w, map[string]any{
				"music-1": map[string]any{
					"status": map[string]any{"status_str": "success", "completed": true},
					"outputs": map[string]any{
						"1": map[string]any{"audio": []any{
							map[string]any{"filename": "song.mp3", "subfolder": "yingce", "type": "output", "format": "audio/mpeg"},
						}},
					},
				},
			})
		default:
			t.Fatalf("unexpected ComfyUI request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, APIToken: "music-token",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	body := `{
		"model":"ace-step-1.5-turbo",
		"lyrics":"[Verse]\n灯火落在江面",
		"tags":"Mandarin pop, warm female alto",
		"voiceDescription":"低音区温暖、略带沙哑",
		"durationSeconds":30,
		"language":"zh",
		"bpm":96,
		"keyScale":"D major",
		"seed":42
	}`
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/v1/audio/music/tasks", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer music-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("create status=%d body=%s", response.StatusCode, data)
	}
	if submitted == nil {
		t.Fatal("workflow was not submitted")
	}
	encode := submitted["7"].(map[string]any)["inputs"].(map[string]any)
	if encode["lyrics"] != "[Verse]\n灯火落在江面" || encode["bpm"] != float64(96) || encode["language"] != "zh" || encode["duration"] != float64(30) {
		t.Fatalf("ACE encode inputs = %#v", encode)
	}
	concat := submitted["12"].(map[string]any)["inputs"].(map[string]any)
	if concat["delimiter"] != ", voice: " {
		t.Fatalf("voice concat = %#v", concat)
	}

	request, _ = http.NewRequest(http.MethodGet, gateway.URL+"/v1/audio/music/tasks/music-1", nil)
	request.Header.Set("Authorization", "Bearer music-token")
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("poll: %v", err)
	}
	defer response.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode poll: %v", err)
	}
	if payload["status"] != "succeeded" || strings.TrimSpace(fmt.Sprint(payload["audio_url"])) == "" {
		t.Fatalf("poll payload = %#v", payload)
	}
}

func TestMusicTasksCreateACEReferenceVoice(t *testing.T) {
	var uploaded bool
	var submitted map[string]any
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			uploaded = true
			writeJSON(t, w, map[string]any{"name": "voice.wav", "subfolder": "yingce"})
		case "/prompt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode prompt: %v", err)
			}
			submitted, _ = body["prompt"].(map[string]any)
			writeJSON(t, w, map[string]any{"prompt_id": "music-ref-1"})
		default:
			t.Fatalf("unexpected ComfyUI request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, APIToken: "music-token",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	body := `{
		"model":"ace-step-1.5-turbo-voice-ref",
		"lyrics":"line",
		"tags":"cinematic pop",
		"durationSeconds":30,
		"referenceAudio":"data:audio/wav;base64,UklGRg=="
	}`
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/v1/audio/music/tasks", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer music-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted || !uploaded || submitted == nil {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("create status=%d uploaded=%v body=%s", response.StatusCode, uploaded, data)
	}
	audio := submitted["15"].(map[string]any)["inputs"].(map[string]any)["audio"]
	if audio != "yingce/voice.wav" {
		t.Fatalf("reference audio = %#v", audio)
	}
	if submitted["7"].(map[string]any)["inputs"].(map[string]any)["generate_audio_codes"] != false {
		t.Fatal("ACE reference workflow must disable generated audio codes")
	}
}

func TestMusicTasksRejectReferenceForMiniMax(t *testing.T) {
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient("http://127.0.0.1:1", http.DefaultClient), APIToken: "music-token",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()
	body := `{"model":"minimax-music3","lyrics":"line","tags":"pop","referenceAudio":"data:audio/wav;base64,UklGRg=="}`
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/v1/audio/music/tasks", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer music-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("status=%d body=%s", response.StatusCode, data)
	}
}

func TestGatewayClientIPAllowlist(t *testing.T) {
	prefixes, err := parseAllowedClientIPs([]string{"39.97.254.223", "10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{allowedPrefixes: prefixes}
	handler := server.requireClientIP(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	allowed := httptest.NewRequest(http.MethodGet, "/v1/tasks", nil)
	allowed.RemoteAddr = "39.97.254.223:40000"
	recorder := httptest.NewRecorder()
	handler(recorder, allowed)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("allowed status = %d", recorder.Code)
	}

	denied := httptest.NewRequest(http.MethodGet, "/v1/tasks", nil)
	denied.RemoteAddr = "192.0.2.10:40000"
	recorder = httptest.NewRecorder()
	handler(recorder, denied)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("denied status = %d", recorder.Code)
	}
}

func TestOpenAIImageCompatibilityReturnsBase64(t *testing.T) {
	var submitted atomic.Bool
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/prompt":
			submitted.Store(true)
			writeJSON(t, w, map[string]any{"prompt_id": "image-1"})
		case "/history/image-1":
			writeJSON(t, w, map[string]any{
				"image-1": map[string]any{
					"status": map[string]any{"status_str": "success", "completed": true},
					"outputs": map[string]any{
						"20": map[string]any{"images": []any{
							map[string]any{"filename": "image.png", "subfolder": "test", "type": "output"},
						}},
					},
				},
			})
		case "/view":
			_, _ = io.WriteString(w, "png-bytes")
		default:
			t.Fatalf("unexpected ComfyUI path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()

	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "image-flow.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"20": {"class_type": "SaveImage", "inputs": {"images": ["10", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "image-flow.config.json"), `{
		"title": "测试图片",
		"capability": "image",
		"operations": ["text_to_image"],
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry,
		Comfy:    NewComfyClient(comfy.URL, comfy.Client()),
		APIToken: "gateway-token",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	requestBody, _ := json.Marshal(map[string]any{
		"model": "image-flow", "prompt": "test", "response_format": "b64_json",
	})
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/v1/images/generations", bytes.NewReader(requestBody))
	request.Header.Set("Authorization", "Bearer gateway-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("status=%d body=%s", response.StatusCode, body)
	}
	var payload struct {
		Data []struct {
			B64 string `json:"b64_json"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !submitted.Load() || len(payload.Data) != 1 || payload.Data[0].B64 != base64.StdEncoding.EncodeToString([]byte("png-bytes")) {
		t.Fatalf("payload = %#v submitted=%v", payload, submitted.Load())
	}
}

func TestAutoDLCompatibilityMapsFirstFrameAndReturnsResult(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			writeJSON(t, w, map[string]any{"name": "first.png", "subfolder": "gateway"})
		case "/prompt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode prompt: %v", err)
			}
			graph := body["prompt"].(map[string]any)
			image := graph["2"].(map[string]any)["inputs"].(map[string]any)["image"]
			if image != "gateway/first.png" {
				t.Fatalf("image = %#v", image)
			}
			writeJSON(t, w, map[string]any{"prompt_id": "video-1"})
		case "/history/video-1":
			writeJSON(t, w, map[string]any{
				"video-1": map[string]any{
					"status": map[string]any{"status_str": "success", "completed": true},
					"outputs": map[string]any{
						"30": map[string]any{"videos": []any{
							map[string]any{"filename": "clip.mp4", "subfolder": "", "type": "output", "format": "video/mp4"},
						}},
					},
				},
			})
		default:
			t.Fatalf("unexpected ComfyUI path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()

	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "video-flow.json"), `{
		"1": {"class_type": "PrimitiveStringMultiline", "inputs": {"value": ""}},
		"2": {"class_type": "LoadImage", "inputs": {"image": ""}},
		"30": {"class_type": "SaveVideo", "inputs": {"video": ["2", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "video-flow.config.json"), `{
		"title": "测试视频",
		"capability": "video",
		"operations": ["image_to_video"],
		"fields": [
			{"id":"prompt","source":"prompt","node":"1","input":"value","required":true},
			{"id":"first_frame","source":"image","role":"first_frame","node":"2","input":"image","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry,
		Comfy:    NewComfyClient(comfy.URL, comfy.Client()),
		APIToken: "gateway-token",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	body := `{
		"prompt":"镜头缓慢推进",
		"first_frame":"data:image/png;base64,` + base64.StdEncoding.EncodeToString([]byte("image")) + `"
	}`
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/api/v1/comfyui/comfyui_workflow/video-flow", strings.NewReader(body))
	request.Header.Set("Authorization", "gateway-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("create status=%d body=%s", response.StatusCode, payload)
	}

	request, _ = http.NewRequest(http.MethodGet, gateway.URL+"/api/v1/comfyui/comfyui_workflow/result/video-1", nil)
	request.Header.Set("Authorization", "gateway-token")
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("poll: %v", err)
	}
	defer response.Body.Close()
	var payload struct {
		Data struct {
			Status  string `json:"status"`
			Results []struct {
				URL  string `json:"url"`
				Type string `json:"type"`
			} `json:"results"`
		} `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode poll: %v", err)
	}
	if payload.Data.Status != "succeeded" || len(payload.Data.Results) != 1 || payload.Data.Results[0].Type != "video" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestNormalizeAutoDLImageRolesUsesDeclaredFrameOrder(t *testing.T) {
	workflow := &Workflow{Fields: []WorkflowField{
		{Source: FieldSourcePrompt},
		{Source: FieldSourceImage, Role: "first_frame"},
		{Source: FieldSourceImage, Role: "last_frame"},
	}}
	request := NativeCreateRequest{Images: []NativeMedia{
		{Role: "reference_image", Order: 0, DataURL: "data:image/png;base64,AA=="},
		{Role: "reference_image", Order: 1, DataURL: "data:image/png;base64,BB=="},
	}}

	normalizeAutoDLImageRoles(workflow, &request)

	if request.Images[0].Role != "first_frame" || request.Images[1].Role != "last_frame" {
		t.Fatalf("roles = %q, %q", request.Images[0].Role, request.Images[1].Role)
	}
}

func TestAutoDLNativeRequestDerivesAspectRatioFromResolutionLabel(t *testing.T) {
	tests := []struct {
		resolution string
		want       string
	}{
		{"480p竖", "9:16"},
		{"480p横", "16:9"},
		{"480p(1:1)", "1:1"},
		{"480p竖(480*864)", "9:16"},
		{"480p 2:3", "2:3"},
		{"480p 21:9", "21:9"},
	}
	for _, test := range tests {
		request, err := autoDLNativeRequest("video-flow", map[string]any{
			"prompt":     "test",
			"resolution": test.resolution,
		})
		if err != nil {
			t.Fatalf("%s: %v", test.resolution, err)
		}
		if request.AspectRatio != test.want || request.Resolution != strings.ToLower(test.resolution) {
			t.Fatalf("%s = ratio %q resolution %q", test.resolution, request.AspectRatio, request.Resolution)
		}
	}
}

func TestAutoDLNativeRequestPreservesHigherWorkflowResolution(t *testing.T) {
	for _, resolution := range []string{"720p", "1080p"} {
		request, err := autoDLNativeRequest("candidate-video", map[string]any{
			"prompt":     "cinematic test",
			"resolution": resolution,
		})
		if err != nil {
			t.Fatalf("%s: %v", resolution, err)
		}
		if request.Resolution != resolution {
			t.Fatalf("requested %s, got %q", resolution, request.Resolution)
		}
	}
}

func TestAutoDLNativeRequestKeepsExplicitAspectRatio(t *testing.T) {
	request, err := autoDLNativeRequest("video-flow", map[string]any{
		"prompt":       "test",
		"resolution":   "480p横",
		"aspect_ratio": "3:4",
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.AspectRatio != "3:4" {
		t.Fatalf("aspect ratio = %q", request.AspectRatio)
	}
}

func TestNormalizeAutoDLImageRolesPreservesReferenceWorkflows(t *testing.T) {
	workflow := &Workflow{Fields: []WorkflowField{
		{Source: FieldSourceImage, Role: "reference_image"},
		{Source: FieldSourceImage, Role: "first_frame"},
	}}
	request := NativeCreateRequest{Images: []NativeMedia{
		{Role: "reference_image", DataURL: "data:image/png;base64,AA=="},
	}}

	normalizeAutoDLImageRoles(workflow, &request)

	if request.Images[0].Role != "reference_image" {
		t.Fatalf("role = %q, want reference_image", request.Images[0].Role)
	}
}
