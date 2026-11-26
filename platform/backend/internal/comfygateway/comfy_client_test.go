package comfygateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestComfyClientUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/upload/image" || r.Method != http.MethodPost {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		file, header, err := r.FormFile("image")
		if err != nil {
			t.Fatalf("FormFile: %v", err)
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if header.Filename != "reference.png" || string(data) != "png-bytes" {
			t.Fatalf("upload = %s %q", header.Filename, data)
		}
		writeJSON(t, w, map[string]any{"name": "yingce/reference.png", "subfolder": "yingce", "type": "input"})
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	name, err := client.Upload(context.Background(), "reference.png", "image/png", []byte("png-bytes"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if name != "yingce/reference.png" {
		t.Fatalf("name = %q", name)
	}
}

func TestComfyClientSubmit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/prompt" || r.Method != http.MethodPost {
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
		if got, want := r.Header.Get("Origin"), "http://"+r.Host; got != want {
			t.Fatalf("origin = %q, want %q", got, want)
		}
		if got, want := r.Header.Get("Referer"), "http://"+r.Host+"/"; got != want {
			t.Fatalf("referer = %q, want %q", got, want)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body["client_id"] != "yingce" {
			t.Fatalf("client_id = %#v", body["client_id"])
		}
		if _, ok := body["prompt"].(map[string]any); !ok {
			t.Fatalf("prompt = %#v", body["prompt"])
		}
		writeJSON(t, w, map[string]any{"prompt_id": "prompt-1", "number": 1})
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	promptID, err := client.Submit(context.Background(), map[string]any{
		"1": map[string]any{"class_type": "SaveImage", "inputs": map[string]any{}},
	}, "yingce")
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if promptID != "prompt-1" {
		t.Fatalf("promptID = %q", promptID)
	}
}

func TestComfyClientHistory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/history/prompt-1" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		writeJSON(t, w, map[string]any{
			"prompt-1": map[string]any{
				"status": map[string]any{"status_str": "success", "completed": true},
				"outputs": map[string]any{
					"7": map[string]any{
						"images": []any{map[string]any{"filename": "frame.png", "subfolder": "yingce", "type": "output"}},
					},
					"8": map[string]any{
						"gifs":     []any{map[string]any{"filename": "clip.mp4", "subfolder": "", "type": "output", "format": "video/h264-mp4"}},
						"animated": []any{true},
					},
				},
			},
		})
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	history, found, err := client.History(context.Background(), "prompt-1")
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if !found || !history.Completed || history.Status != "success" {
		t.Fatalf("history = %#v found=%v", history, found)
	}
	if len(history.Outputs) != 2 {
		t.Fatalf("outputs = %#v", history.Outputs)
	}
	if history.Outputs[0].Kind != CapabilityImage || history.Outputs[0].URL == "" {
		t.Fatalf("image output = %#v", history.Outputs[0])
	}
	if history.Outputs[1].Kind != CapabilityVideo || history.Outputs[1].MIMEType != "video/mp4" {
		t.Fatalf("video output = %#v", history.Outputs[1])
	}
}

func TestComfyClientHistoryIgnoresInputMediaPreviews(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, map[string]any{
			"prompt-1": map[string]any{
				"status": map[string]any{"status_str": "success", "completed": true},
				"outputs": map[string]any{
					"100": map[string]any{
						"images": []any{map[string]any{"filename": "reference-video.bin", "type": "input"}},
					},
					"101": map[string]any{
						"gifs": []any{map[string]any{"filename": "result.mp4", "type": "output", "format": "video/h264-mp4"}},
					},
				},
			},
		})
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	history, found, err := client.History(context.Background(), "prompt-1")
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	if !found || len(history.Outputs) != 1 {
		t.Fatalf("history = %#v found=%v", history, found)
	}
	if history.Outputs[0].NodeID != "101" || history.Outputs[0].Kind != CapabilityVideo {
		t.Fatalf("output = %#v", history.Outputs[0])
	}
}

func TestComfyClientQueue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/queue" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		writeJSON(t, w, map[string]any{
			"queue_running": []any{[]any{1, "running-id", map[string]any{}, map[string]any{}}},
			"queue_pending": []any{[]any{2, "pending-id", map[string]any{}, map[string]any{}}},
		})
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	queue, err := client.Queue(context.Background())
	if err != nil {
		t.Fatalf("Queue: %v", err)
	}
	if len(queue.Running) != 1 || queue.Running[0] != "running-id" {
		t.Fatalf("running = %#v", queue.Running)
	}
	if len(queue.Pending) != 1 || queue.Pending[0] != "pending-id" {
		t.Fatalf("pending = %#v", queue.Pending)
	}
}

func TestComfyClientCancelPendingTask(t *testing.T) {
	deleted := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{},
				"queue_pending": []any{[]any{2, "pending-id", map[string]any{}, map[string]any{}}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/queue":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode queue delete: %v", err)
			}
			items, _ := body["delete"].([]any)
			if len(items) != 1 || items[0] != "pending-id" {
				t.Fatalf("delete body = %#v", body)
			}
			deleted = true
			writeJSON(t, w, map[string]any{})
		default:
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	cancelled, err := client.Cancel(context.Background(), "pending-id")
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if !cancelled || !deleted {
		t.Fatalf("cancelled=%v deleted=%v", cancelled, deleted)
	}
}

func TestComfyClientCancelRunningTaskUsesTargetedInterrupt(t *testing.T) {
	interrupted := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/queue":
			writeJSON(t, w, map[string]any{
				"queue_running": []any{[]any{1, "running-id", map[string]any{}, map[string]any{}}},
				"queue_pending": []any{},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/interrupt":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode interrupt: %v", err)
			}
			if body["prompt_id"] != "running-id" {
				t.Fatalf("interrupt body = %#v", body)
			}
			interrupted = true
			writeJSON(t, w, map[string]any{})
		default:
			t.Fatalf("request = %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	cancelled, err := client.Cancel(context.Background(), "running-id")
	if err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	if !cancelled || !interrupted {
		t.Fatalf("cancelled=%v interrupted=%v", cancelled, interrupted)
	}
}

func TestComfyClientUpstreamErrorPreservesStatusAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"error":"invalid prompt"}`)
	}))
	defer server.Close()

	client := NewComfyClient(server.URL, server.Client())
	_, err := client.Submit(context.Background(), map[string]any{
		"1": map[string]any{"class_type": "SaveImage", "inputs": map[string]any{}},
	}, "")
	if err == nil {
		t.Fatal("Submit error = nil")
	}
	if !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "invalid prompt") {
		t.Fatalf("error = %v", err)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode: %v", err)
	}
}
