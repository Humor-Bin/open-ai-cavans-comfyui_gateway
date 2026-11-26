package comfygateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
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
