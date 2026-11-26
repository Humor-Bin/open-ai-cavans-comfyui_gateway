package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"yingce/backend/internal/protocol"
)

func TestLocalComfyUIProtocolRunsThroughGateway(t *testing.T) {
	t.Setenv("CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS", "127.0.0.1")
	var gateway *httptest.Server
	gateway = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/tasks":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode create: %v", err)
			}
			if body["workflowId"] != "qwen-image-edit-2511" || body["operation"] != "image_to_image" {
				t.Fatalf("create body = %#v", body)
			}
			images, _ := body["images"].([]any)
			if len(images) != 1 || images[0].(map[string]any)["dataUrl"] == "" {
				t.Fatalf("images = %#v", body["images"])
			}
			writeTestJSON(t, w, map[string]any{"taskId": "task-1", "status": "queued"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/tasks/task-1":
			writeTestJSON(t, w, map[string]any{
				"taskId": "task-1",
				"status": "succeeded",
				"outputs": []any{map[string]any{
					"kind": "image", "url": gateway.URL + "/view?filename=result.png&type=output", "mimeType": "image/png",
				}},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/view":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png-result"))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer gateway.Close()

	adapter, ok := protocol.Builtins().Resolve("local-comfyui-image")
	if !ok {
		t.Fatal("local-comfyui-image is not registered")
	}
	input := canvasGenerationInput{
		Mode:   "image",
		Prompt: "把背景换成雨夜",
		Config: providerConfig{
			BaseURL: gateway.URL, APIKey: "local", Model: "qwen-image-edit-2511",
			InterfaceType: "local-comfyui-image", Size: "3:4",
		},
		ReferenceImages: []providerMedia{{ID: "source", DataURL: "data:image/png;base64,c291cmNl", MimeType: "image/png"}},
	}
	_, err := runProtocolAdapterTask(context.Background(), input, adapter)
	var pending providerStatePendingError
	if !errors.As(err, &pending) || pending.TaskID != "task-1" || !pending.Detached {
		t.Fatalf("first run error = %v", err)
	}
	ctx := context.WithValue(context.Background(), providerAnalyticsKey{}, providerAnalyticsContext{ProviderRequestID: "task-1"})
	result, err := runProtocolAdapterTask(ctx, input, adapter)
	if err != nil {
		t.Fatalf("resume runProtocolAdapterTask: %v", err)
	}
	images, _ := result["images"].([]interface{})
	if result["mode"] != "image" || len(images) != 1 {
		t.Fatalf("result = %#v", result)
	}
	if image := images[0].(map[string]interface{}); !strings.HasPrefix(image["dataUrl"].(string), "data:image/png;base64,") {
		t.Fatalf("image = %#v", image)
	}
}

func writeTestJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode JSON: %v", err)
	}
}
