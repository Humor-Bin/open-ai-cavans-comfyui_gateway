package comfygateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
)

type comfyProgressEvent struct {
	Type     string `json:"type"`
	PromptID string `json:"prompt_id"`
	Data     struct {
		Value    int    `json:"value"`
		Max      int    `json:"max"`
		Node     string `json:"node"`
		PromptID string `json:"prompt_id"`
	} `json:"data"`
}

func (e comfyProgressEvent) taskID() string {
	if strings.TrimSpace(e.Data.PromptID) != "" {
		return strings.TrimSpace(e.Data.PromptID)
	}
	return strings.TrimSpace(e.PromptID)
}

func applyComfyProgressEvent(store *taskStore, promptID string, payload []byte) {
	if store == nil || promptID == "" {
		return
	}
	var event comfyProgressEvent
	if err := json.Unmarshal(payload, &event); err != nil || event.Type != "progress" || event.Data.Max <= 0 {
		return
	}
	progress := event.Data.Value * 100 / event.Data.Max
	store.UpdateProgress(promptID, progress, fmt.Sprintf("采样 %d/%d", event.Data.Value, event.Data.Max), event.Data.Node)
}

func readComfyProgressMessages(ctx context.Context, conn *websocket.Conn, store *taskStore) error {
	for {
		messageType, payload, err := conn.Read(ctx)
		if err != nil {
			status := websocket.CloseStatus(err)
			if status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway {
				return nil
			}
			return err
		}
		if messageType != websocket.MessageText {
			continue
		}
		var event comfyProgressEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			continue
		}
		applyComfyProgressEvent(store, event.taskID(), payload)
	}
}

func comfyWebSocketURL(baseURL string, clientID string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return "", err
	}
	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("ComfyUI WebSocket 地址协议无效: %s", parsed.Scheme)
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/ws"
	query := parsed.Query()
	query.Set("clientId", strings.TrimSpace(clientID))
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// StartProgress starts one reconnecting ComfyUI WebSocket reader. It is safe to
// call more than once; only the first call starts the reader.
func (s *Server) StartProgress(ctx context.Context) {
	if s == nil || s.tasks == nil || strings.TrimSpace(s.comfyBaseURL) == "" {
		return
	}
	s.progressOnce.Do(func() {
		go s.runProgressReader(ctx)
	})
}

func (s *Server) runProgressReader(ctx context.Context) {
	delay := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		wsURL, err := comfyWebSocketURL(s.comfyBaseURL, s.clientID)
		if err != nil {
			return
		}
		headers := http.Header{}
		headers.Set("Origin", s.comfyBaseURL)
		headers.Set("Referer", s.comfyBaseURL+"/")
		conn, _, dialErr := websocket.Dial(ctx, wsURL, &websocket.DialOptions{
			HTTPClient: s.httpClient,
			HTTPHeader: headers,
		})
		if dialErr == nil {
			delay = time.Second
			_ = readComfyProgressMessages(ctx, conn, s.tasks)
			_ = conn.Close(websocket.StatusNormalClosure, "")
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if delay < 30*time.Second {
			delay *= 2
		}
	}
}
