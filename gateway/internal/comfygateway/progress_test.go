package comfygateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestApplyComfyProgressEvent(t *testing.T) {
	store := &taskStore{tasks: map[string]*storedTask{
		"prompt-1": {ID: "prompt-1", Status: "processing"},
	}}

	applyComfyProgressEvent(store, "prompt-1", []byte(`{"type":"progress","data":{"value":8,"max":20,"node":"42"}}`))

	task := store.Get("prompt-1")
	if task == nil {
		t.Fatal("task missing")
	}
	if task.Progress != 40 || task.ProgressText != "采样 8/20" || task.NodeID != "42" {
		t.Fatalf("progress task = %+v", task)
	}
}

func TestNativeTaskPayloadIncludesProgress(t *testing.T) {
	server := &Server{tasks: &taskStore{tasks: map[string]*storedTask{
		"prompt-1": {
			ID:           "prompt-1",
			Status:       "processing",
			Progress:     35,
			ProgressText: "采样 7/20",
			NodeID:       "42",
		},
	}}}

	payload := server.nativeTaskPayload(server.tasks.Get("prompt-1"))

	if payload["progress"] != 35 || payload["progressText"] != "采样 7/20" || payload["nodeId"] != "42" {
		t.Fatalf("payload = %#v", payload)
	}
}

func TestReadComfyProgressMessages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("Accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "done")
		err = conn.Write(r.Context(), websocket.MessageText, []byte(
			`{"type":"progress","data":{"value":12,"max":20,"node":"42","prompt_id":"prompt-1"}}`,
		))
		if err != nil {
			t.Errorf("Write: %v", err)
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")

	store := &taskStore{tasks: map[string]*storedTask{
		"prompt-1": {ID: "prompt-1", Status: "processing"},
	}}
	if err := readComfyProgressMessages(ctx, conn, store); err != nil {
		t.Fatalf("readComfyProgressMessages: %v", err)
	}
	task := store.Get("prompt-1")
	if task.Progress != 60 || task.ProgressText != "采样 12/20" || task.NodeID != "42" {
		t.Fatalf("progress task = %+v", task)
	}
}

func TestComfyWebSocketURL(t *testing.T) {
	got, err := comfyWebSocketURL("http://comfy.internal:18188", "client-1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ws://comfy.internal:18188/ws?clientId=client-1" {
		t.Fatalf("url = %q", got)
	}
	got, err = comfyWebSocketURL("https://comfy.example", "client 2")
	if err != nil {
		t.Fatal(err)
	}
	if got != "wss://comfy.example/ws?clientId=client+2" {
		t.Fatalf("secure url = %q", got)
	}
}
