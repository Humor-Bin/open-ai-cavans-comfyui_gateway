package comfygateway

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunningHubCompatibleServerFlow(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "test-image.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"20": {"class_type": "KSampler", "inputs": {"seed": 1}},
		"99": {"class_type": "SaveImage", "inputs": {"images": ["20", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "test-image.config.json"), `{
		"title": "测试图片",
		"capability": "image",
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true},
			{"id":"seed","source":"seed","node":"20","input":"seed"}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}

	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/prompt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode prompt: %v", err)
			}
			graph, _ := body["prompt"].(map[string]any)
			node, _ := graph["10"].(map[string]any)
			inputs, _ := node["inputs"].(map[string]any)
			if inputs["text"] != "电影感人物" {
				t.Fatalf("text = %#v", inputs["text"])
			}
			writeJSON(t, w, map[string]any{"prompt_id": "prompt-1"})
		case "/history/prompt-1":
			writeJSON(t, w, map[string]any{
				"prompt-1": map[string]any{
					"status": map[string]any{"status_str": "success", "completed": true},
					"outputs": map[string]any{
						"99": map[string]any{
							"images": []any{map[string]any{"filename": "result.png", "subfolder": "yingce", "type": "output"}},
						},
					},
				},
			})
		case "/view":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("image-bytes"))
		default:
			t.Fatalf("unexpected ComfyUI path: %s", r.URL.Path)
		}
	}))
	defer comfy.Close()

	server, err := NewServer(ServerOptions{
		Registry:     registry,
		Comfy:        NewComfyClient(comfy.URL, comfy.Client()),
		ComfyBaseURL: comfy.URL,
		WorkflowDirs: []string{dir},
		ClientID:     "yingce-test",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	root := getJSON(t, gateway.URL+"/")
	if root["code"].(float64) != 0 {
		t.Fatalf("root = %#v", root)
	}
	format := postJSON(t, gateway.URL+"/api/openapi/getJsonApiFormat", map[string]any{"workflowId": "test-image"})
	data := format["data"].(map[string]any)
	if _, ok := data["prompt"].(map[string]any); !ok {
		t.Fatalf("format = %#v", format)
	}

	created := postJSON(t, gateway.URL+"/task/openapi/create", map[string]any{
		"workflowId": "test-image",
		"nodeInfoList": []any{
			map[string]any{"nodeId": "10", "fieldName": "text", "fieldValue": "电影感人物"},
			map[string]any{"nodeId": "20", "fieldName": "seed", "fieldValue": "123"},
		},
	})
	if created["code"].(float64) != 0 {
		t.Fatalf("create = %#v", created)
	}
	taskData := created["data"].(map[string]any)
	if taskData["taskId"] != "prompt-1" {
		t.Fatalf("created = %#v", created)
	}

	outputs := postJSON(t, gateway.URL+"/task/openapi/outputs", map[string]any{"taskId": "prompt-1"})
	outputData := outputs["data"].(map[string]any)
	results := outputData["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("outputs = %#v", outputs)
	}
	result := results[0].(map[string]any)
	if result["mimeType"] != "image/png" || !strings.HasPrefix(result["url"].(string), "/view?") {
		t.Fatalf("result = %#v", result)
	}

	response, err := http.Get(gateway.URL + result["url"].(string))
	if err != nil {
		t.Fatalf("GET view: %v", err)
	}
	defer response.Body.Close()
	preview, _ := io.ReadAll(response.Body)
	if string(preview) != "image-bytes" {
		t.Fatalf("preview = %q", preview)
	}
}

func TestModelsHideCandidatesUnlessRequested(t *testing.T) {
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
	server, err := NewServer(ServerOptions{
		Registry: registry,
		Comfy:    NewComfyClient("http://127.0.0.1:1", http.DefaultClient),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	production := getJSON(t, gateway.URL+"/models")
	if items := production["data"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != "production" {
		t.Fatalf("default models = %#v", production)
	}
	all := getJSON(t, gateway.URL+"/models?include_candidates=1")
	if items := all["data"].([]any); len(items) != 2 {
		t.Fatalf("candidate models = %#v", all)
	}
}

func TestRunningHubCompatibleServerUpload(t *testing.T) {
	dir := t.TempDir()
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload/image" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		file, header, err := r.FormFile("image")
		if err != nil {
			t.Fatalf("FormFile: %v", err)
		}
		defer file.Close()
		if header.Filename != "x.png" {
			t.Fatalf("filename = %s", header.Filename)
		}
		writeJSON(t, w, map[string]any{"name": "x.png", "subfolder": "yingce", "type": "input"})
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, WorkflowDirs: []string{dir},
		PublicBaseURL: "http://gateway.example",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "x.png")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write([]byte("bytes")); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	request, _ := http.NewRequest(http.MethodPost, gateway.URL+"/task/openapi/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer response.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data := payload["data"].(map[string]any)
	if data["fileName"] != "yingce/x.png" {
		t.Fatalf("upload response = %#v", payload)
	}
}

func TestServerListsWorkflowsAsModels(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "image-flow.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"99": {"class_type": "SaveImage", "inputs": {"images": ["10", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "image-flow.config.json"), `{
		"title": "测试图片",
		"capability": "image",
		"operations": ["text_to_image"],
		"fields": [{"id":"prompt","source":"prompt","node":"10","input":"text","required":true}]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient("http://127.0.0.1:1", http.DefaultClient),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	for _, target := range []string{gateway.URL + "/models", gateway.URL + "/v1/models"} {
		response, err := http.Get(target)
		if err != nil {
			t.Fatalf("GET %s: %v", target, err)
		}
		var payload map[string]any
		if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
			response.Body.Close()
			t.Fatalf("decode %s: %v", target, err)
		}
		response.Body.Close()
		models := payload["data"].([]any)
		if len(models) != 1 || models[0].(map[string]any)["id"] != "image-flow" {
			t.Fatalf("%s models = %#v", target, models)
		}
	}
}

func TestNativeAPICreateAndGetTask(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "native-video.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"11": {"class_type": "LoadImage", "inputs": {"image": "default.png"}},
		"20": {"class_type": "PrimitiveFloat", "inputs": {"value": 1}},
		"99": {"class_type": "SaveVideo", "inputs": {"video": ["20", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "native-video.config.json"), `{
		"title": "原生测试视频",
		"capability": "video",
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true},
			{"id":"first_frame","source":"image","role":"first_frame","node":"11","input":"image","required":true},
			{"id":"duration","source":"duration","node":"20","input":"value"}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	media := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("reference-image"))
	}))
	defer media.Close()

	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			file, header, err := r.FormFile("image")
			if err != nil {
				t.Fatalf("FormFile: %v", err)
			}
			defer file.Close()
			if header.Filename != "reference.png" {
				t.Fatalf("filename = %s", header.Filename)
			}
			writeJSON(t, w, map[string]any{"name": "reference.png", "subfolder": "yingce", "type": "input"})
		case "/prompt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode prompt: %v", err)
			}
			graph := body["prompt"].(map[string]any)
			node := graph["11"].(map[string]any)
			if node["inputs"].(map[string]any)["image"] != "yingce/reference.png" {
				t.Fatalf("image input = %#v", node)
			}
			writeJSON(t, w, map[string]any{"prompt_id": "native-1"})
		case "/history/native-1":
			writeJSON(t, w, map[string]any{
				"native-1": map[string]any{
					"status": map[string]any{"status_str": "success", "completed": true},
					"outputs": map[string]any{
						"99": map[string]any{
							"gifs": []any{map[string]any{"filename": "clip.mp4", "subfolder": "yingce", "type": "output", "format": "video/h264-mp4"}},
						},
					},
				},
			})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, WorkflowDirs: []string{dir},
		PublicBaseURL: "http://gateway.example",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	created := postJSON(t, gateway.URL+"/v1/tasks", map[string]any{
		"workflowId":  "native-video",
		"capability":  "video",
		"operation":   "image_to_video",
		"prompt":      "人物缓慢转头",
		"duration":    5,
		"aspectRatio": "9:16",
		"images": []any{
			map[string]any{"url": media.URL + "/reference.png", "role": "first_frame"},
		},
	})
	if created["taskId"] != "native-1" {
		t.Fatalf("created = %#v", created)
	}
	status := getJSON(t, gateway.URL+"/v1/tasks/native-1")
	if status["status"] != "succeeded" {
		t.Fatalf("status = %#v", status)
	}
	outputs := status["outputs"].([]any)
	if len(outputs) != 1 || outputs[0].(map[string]any)["kind"] != "video" {
		t.Fatalf("outputs = %#v", outputs)
	}
	if url := outputs[0].(map[string]any)["url"].(string); !strings.HasPrefix(url, "http://gateway.example/view?") {
		t.Fatalf("native output URL must be absolute: %q", url)
	}
}

func TestNativeAPIAcceptsVideoSizedDataURLMedia(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "large-media.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"11": {"class_type": "LoadVideo", "inputs": {"file": ""}},
		"99": {"class_type": "SaveVideo", "inputs": {"video": ["10", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "large-media.config.json"), `{
		"title": "大媒体测试",
		"capability": "video",
		"operations": ["reference_to_video"],
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true},
			{"id":"video","source":"video","role":"reference_video","node":"11","input":"file","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			if _, _, err := r.FormFile("image"); err != nil {
				t.Fatalf("FormFile: %v", err)
			}
			writeJSON(t, w, map[string]any{"name": "large.mp4", "subfolder": "yingce", "type": "input"})
		case "/prompt":
			writeJSON(t, w, map[string]any{"prompt_id": "large-media-1"})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, WorkflowDirs: []string{dir},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	encoded := strings.Repeat("A", 2<<20)
	body, err := json.Marshal(map[string]any{
		"workflowId": "large-media",
		"capability": "video",
		"operation":  "reference_to_video",
		"prompt":     "use reference video",
		"videos": []any{
			map[string]any{"dataUrl": "data:video/mp4;base64," + encoded, "role": "reference_video"},
		},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	response, err := http.Post(gateway.URL+"/v1/tasks", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("status = %d body=%s", response.StatusCode, data)
	}
}

func TestNativeAPICancelsQueuedTask(t *testing.T) {
	dir := t.TempDir()
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{},
				"queue_pending": []any{[]any{1, "cancel-1", map[string]any{}, map[string]any{}}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{})
		default:
			t.Fatalf("unexpected path %s %s", r.Method, r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, WorkflowDirs: []string{dir},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	server.tasks.Add(&storedTask{ID: "cancel-1", WorkflowID: "workflow", Status: "queued"})
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	request, _ := http.NewRequest(http.MethodDelete, gateway.URL+"/v1/tasks/cancel-1", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	defer response.Body.Close()
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload["status"] != "cancelled" {
		t.Fatalf("payload = %#v", payload)
	}
	response, err = http.Get(gateway.URL + "/v1/tasks/cancel-1")
	if err != nil {
		t.Fatalf("GET after cancel: %v", err)
	}
	defer response.Body.Close()
	payload = map[string]any{}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode after cancel: %v", err)
	}
	if payload["status"] != "cancelled" {
		t.Fatalf("task reverted after cancel: %#v", payload)
	}
}

func TestRunningHubOutputsReportsFailedHistory(t *testing.T) {
	dir := t.TempDir()
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/history/failed-1":
			writeJSON(t, w, map[string]any{
				"failed-1": map[string]any{
					"status":  map[string]any{"status_str": "error", "completed": true},
					"outputs": map[string]any{},
				},
			})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL, WorkflowDirs: []string{dir},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	server.tasks.Add(&storedTask{ID: "failed-1", WorkflowID: "workflow", Status: "processing"})
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	outputs := postJSON(t, gateway.URL+"/task/openapi/outputs", map[string]any{"taskId": "failed-1"})
	if outputs["code"].(float64) != runningHubCodeFailed {
		t.Fatalf("outputs = %#v", outputs)
	}
}

func TestNativeAPIRejectsCapabilityMismatch(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "image-flow.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"99": {"class_type": "SaveImage", "inputs": {"images": ["10", 0]}}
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
		Comfy:    NewComfyClient("http://127.0.0.1:1", http.DefaultClient),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	response, err := http.Post(gateway.URL+"/v1/tasks", "application/json", strings.NewReader(`{
		"workflowId":"image-flow",
		"capability":"video",
		"operation":"text_to_image",
		"prompt":"test"
	}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload["reason"] != "capability_mismatch" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestNativeAPIRejectsUnsupportedOperation(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "image-flow.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"99": {"class_type": "SaveImage", "inputs": {"images": ["10", 0]}}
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
		Comfy:    NewComfyClient("http://127.0.0.1:1", http.DefaultClient),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	response, err := http.Post(gateway.URL+"/v1/tasks", "application/json", strings.NewReader(`{
		"workflowId":"image-flow",
		"operation":"reference_to_video",
		"prompt":"test"
	}`))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", response.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload["reason"] != "operation_not_supported" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestNativeTaskGETRecoversComfyHistoryAfterGatewayRestart(t *testing.T) {
	dir := t.TempDir()
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/history/recovered-1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		writeJSON(t, w, map[string]any{
			"recovered-1": map[string]any{
				"status": map[string]any{"status_str": "success", "completed": true},
				"outputs": map[string]any{
					"99": map[string]any{
						"images": []any{map[string]any{"filename": "recovered.png", "subfolder": "", "type": "output"}},
					},
				},
			},
		})
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	payload := getJSON(t, gateway.URL+"/v1/tasks/recovered-1")
	if payload["status"] != "succeeded" || payload["workflowId"] != "recovered" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestNativeRecoveredTaskCannotBeCancelled(t *testing.T) {
	dir := t.TempDir()
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected ComfyUI request: %s", r.URL.Path)
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	server.tasks.Add(&storedTask{ID: "recovered-1", WorkflowID: "recovered", Status: "processing", Recovered: true})
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	request, _ := http.NewRequest(http.MethodDelete, gateway.URL+"/v1/tasks/recovered-1", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestNativeAPIUploadsDataURLMedia(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "data-url-image.json"), `{
		"10": {"class_type": "CLIPTextEncode", "inputs": {"text": ""}},
		"11": {"class_type": "LoadImage", "inputs": {"image": ""}},
		"99": {"class_type": "SaveImage", "inputs": {"images": ["11", 0]}}
	}`)
	writeTestFile(t, filepath.Join(dir, "data-url-image.config.json"), `{
		"title": "Data URL 图片",
		"capability": "image",
		"operations": ["image_to_image"],
		"fields": [
			{"id":"prompt","source":"prompt","node":"10","input":"text","required":true},
			{"id":"source","source":"image","role":"reference_image","node":"11","input":"image","required":true}
		]
	}`)
	registry, err := LoadRegistry([]string{dir})
	if err != nil {
		t.Fatalf("LoadRegistry: %v", err)
	}
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			file, header, err := r.FormFile("image")
			if err != nil {
				t.Fatalf("FormFile: %v", err)
			}
			defer file.Close()
			data, _ := io.ReadAll(file)
			if string(data) != "png-bytes" || header.Header.Get("Content-Type") != "image/png" {
				t.Fatalf("upload = %q type=%q", data, header.Header.Get("Content-Type"))
			}
			writeJSON(t, w, map[string]any{"name": "data-url.png", "type": "input"})
		case "/prompt":
			writeJSON(t, w, map[string]any{"prompt_id": "data-url-task"})
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer comfy.Close()
	server, err := NewServer(ServerOptions{
		Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	gateway := httptest.NewServer(server.Handler())
	defer gateway.Close()

	created := postJSON(t, gateway.URL+"/v1/tasks", map[string]any{
		"workflowId": "data-url-image",
		"capability": "image",
		"operation":  "image_to_image",
		"prompt":     "test",
		"images": []any{
			map[string]any{"dataUrl": "data:image/png;base64,cG5nLWJ5dGVz", "role": "reference_image", "order": 0},
		},
	})
	if created["taskId"] != "data-url-task" {
		t.Fatalf("created = %#v", created)
	}
}

func TestNativeQueueAndTaskListExposeQueuePositionAndStage(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/history/pending-1", "/history/running-1":
			writeJSON(t, w, map[string]any{})
		case "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{[]any{1, "running-1", map[string]any{}, map[string]any{}}},
				"queue_pending": []any{
					[]any{2, "other-1", map[string]any{}, map[string]any{}},
					[]any{3, "pending-1", map[string]any{}, map[string]any{}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer comfy.Close()

	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(ServerOptions{
		Registry:     registry,
		Comfy:        NewComfyClient(comfy.URL, comfy.Client()),
		ComfyBaseURL: comfy.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	server.tasks.Add(&storedTask{ID: "pending-1", WorkflowID: "h3-t2v", Status: "queued", CreatedAt: now, UpdatedAt: now})
	server.tasks.Add(&storedTask{ID: "running-1", WorkflowID: "h3-i2v", Status: "processing", CreatedAt: now, UpdatedAt: now})

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/queue", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("queue status = %d body=%s", response.Code, response.Body.String())
	}
	var queuePayload struct {
		Running []map[string]any `json:"running"`
		Pending []map[string]any `json:"pending"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &queuePayload); err != nil {
		t.Fatal(err)
	}
	if len(queuePayload.Running) != 1 || len(queuePayload.Pending) != 2 {
		t.Fatalf("queue = %#v", queuePayload)
	}
	var pendingOne map[string]any
	for _, item := range queuePayload.Pending {
		if item["taskId"] == "pending-1" {
			pendingOne = item
		}
	}
	if pendingOne == nil || pendingOne["queueAhead"] != float64(2) || pendingOne["position"] != float64(3) {
		t.Fatalf("pending = %#v", pendingOne)
	}
	if !strings.Contains(stringValue(pendingOne["stage"]), "前面 2") {
		t.Fatalf("pending stage = %#v", pendingOne["stage"])
	}

	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/tasks", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("tasks status = %d body=%s", response.Code, response.Body.String())
	}
	var tasksPayload struct {
		Tasks []map[string]any `json:"tasks"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &tasksPayload); err != nil {
		t.Fatal(err)
	}
	if len(tasksPayload.Tasks) != 3 {
		t.Fatalf("tasks = %#v", tasksPayload.Tasks)
	}
}

func TestCatalogReportsWorkflowParametersAndMissingNodeClasses(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/object_info" {
			http.NotFound(w, r)
			return
		}
		writeJSON(t, w, map[string]any{
			"ResolutionSelector":    map[string]any{"name": "ResolutionSelector"},
			"MiniMaxH3ImageToVideo": map[string]any{"name": "MiniMaxH3ImageToVideo"},
			"CLIPLoader":            map[string]any{"name": "CLIPLoader"},
			"VAELoader":             map[string]any{"name": "VAELoader"},
		})
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(ServerOptions{Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/catalog", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("catalog status = %d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Workflows []map[string]any `json:"workflows"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Workflows) != len(registry.List()) {
		t.Fatalf("workflows = %d, want %d", len(payload.Workflows), len(registry.List()))
	}
	var h3 map[string]any
	for _, workflow := range payload.Workflows {
		if workflow["id"] == "h3-t2v" {
			h3 = workflow
			break
		}
	}
	if h3 == nil || h3["compatible"] != false || len(h3["parameters"].([]any)) == 0 {
		t.Fatalf("h3 catalog = %#v", h3)
	}
	missing, _ := h3["missingNodeClasses"].([]any)
	if len(missing) == 0 {
		t.Fatalf("missing node classes = %#v", h3["missingNodeClasses"])
	}
}

func TestModelsExposeCatalogDefaultsForPlatformSync(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(ServerOptions{Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/models", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("models status = %d", response.Code)
	}
	var payload struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	var h3 map[string]any
	for _, model := range payload.Data {
		if model["id"] == "h3-i2v" {
			h3 = model
			break
		}
	}
	if h3 == nil || h3["model_type"] != "video" || h3["min_images"] != float64(1) || h3["max_images"] != float64(1) {
		t.Fatalf("h3 model = %#v", h3)
	}
	if h3["protocol"] != "autodl-comfyui" {
		t.Fatalf("protocol = %#v", h3["protocol"])
	}
	endpoints, _ := h3["supported_endpoint_types"].([]any)
	if len(endpoints) != 1 || endpoints[0] != "autodl-comfyui" {
		t.Fatalf("endpoint types = %#v", h3["supported_endpoint_types"])
	}
	defaults, _ := h3["default_parameters"].(map[string]any)
	if defaults["duration_seconds"] != "5" || defaults["resolution"] != "480p" || defaults["aspect_ratio"] != "9:16" {
		t.Fatalf("defaults = %#v", defaults)
	}
	options, _ := h3["options"].(map[string]any)
	if len(options["aspect_ratio"].([]any)) != 8 || len(options["duration_seconds"].([]any)) != 11 {
		t.Fatalf("options = %#v", options)
	}
}

func TestWorkflowCatalogDefaultsUsesDeclaredResolutionOptions(t *testing.T) {
	workflow := &Workflow{
		Title:      "测试视频",
		Capability: CapabilityVideo,
		Protocol:   "local-comfyui-video",
		Fields: []WorkflowField{
			{
				ID:      "resolution",
				Source:  FieldSourceResolution,
				Default: "720p",
				Options: []string{"480p", "720p", "1080p"},
			},
		},
	}
	defaults := workflowCatalogDefaults(workflow)
	parameters := defaults["default_parameters"].(map[string]any)
	if parameters["resolution"] != "720p" {
		t.Fatalf("default resolution = %#v", parameters["resolution"])
	}
	options := defaults["options"].(map[string]any)["resolution"].([]map[string]any)
	if len(options) != 3 || options[0]["value"] != "480p" || options[2]["value"] != "1080p" {
		t.Fatalf("resolution options = %#v", options)
	}
	if defaults["protocol"] != "local-comfyui-video" {
		t.Fatalf("protocol = %#v", defaults["protocol"])
	}
}

func TestNativeEventsOnceReturnsTaskSnapshot(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/history/pending-1":
			writeJSON(t, w, map[string]any{})
		case "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{},
				"queue_pending": []any{[]any{1, "pending-1", map[string]any{}, map[string]any{}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(ServerOptions{Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	server.tasks.Add(&storedTask{ID: "pending-1", WorkflowID: "h3-t2v", Status: "queued", CreatedAt: now, UpdatedAt: now})

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/events?once=1", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("events status = %d body=%s", response.Code, response.Body.String())
	}
	if contentType := response.Header().Get("Content-Type"); !strings.Contains(contentType, "text/event-stream") {
		t.Fatalf("content type = %q", contentType)
	}
	body := response.Body.String()
	if !strings.Contains(body, "event: snapshot") || !strings.Contains(body, `"queueAhead":0`) || !strings.Contains(body, `"taskId":"pending-1"`) {
		t.Fatalf("events body = %s", body)
	}
}

func TestNativeTaskFailsAfterPromptDisappearsFromComfyQueue(t *testing.T) {
	comfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/history/"):
			writeJSON(t, w, map[string]any{})
		case r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{"queue_running": []any{}, "queue_pending": []any{}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer comfy.Close()
	registry, err := LoadRegistry([]string{filepath.Join("..", "..", "workflows")})
	if err != nil {
		t.Fatal(err)
	}
	server, err := NewServer(ServerOptions{Registry: registry, Comfy: NewComfyClient(comfy.URL, comfy.Client()), ComfyBaseURL: comfy.URL})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	server.tasks.Add(&storedTask{ID: "lost-1", WorkflowID: "h3-t2v", Status: "queued", Stage: "排队中", CreatedAt: now.Add(-time.Minute), UpdatedAt: now})

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/tasks/lost-1", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("task status = %d body=%s", response.Code, response.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["status"] != "failed" || !strings.Contains(stringValue(payload["error"]), "找不到") {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestWorkflowModelBindingsDetectMissingFile(t *testing.T) {
	graph := map[string]any{
		"1": map[string]any{
			"class_type": "UNETLoader",
			"inputs":     map[string]any{"unet_name": "missing.safetensors"},
		},
	}
	objectInfo := map[string]any{
		"UNETLoader": map[string]any{
			"input": map[string]any{
				"required": map[string]any{
					"unet_name": []any{[]any{"available.safetensors"}, map[string]any{}},
				},
			},
		},
	}
	files, missing := workflowModelBindings(graph, objectInfo)
	if len(files) != 1 || len(missing) != 1 {
		t.Fatalf("files=%#v missing=%#v", files, missing)
	}
	if files[0]["value"] != "missing.safetensors" || missing[0]["nodeId"] != "1" {
		t.Fatalf("files=%#v missing=%#v", files, missing)
	}
}

func getJSON(t *testing.T, target string) map[string]any {
	t.Helper()
	response, err := http.Get(target)
	if err != nil {
		t.Fatalf("GET %s: %v", target, err)
	}
	defer response.Body.Close()
	var value map[string]any
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatalf("decode %s: %v", target, err)
	}
	return value
}

func postJSON(t *testing.T, target string, body map[string]any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(body)
	response, err := http.Post(target, "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST %s: %v", target, err)
	}
	defer response.Body.Close()
	var value map[string]any
	if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
		t.Fatalf("decode %s: %v", target, err)
	}
	return value
}
