package comfygateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

const defaultComfyRequestTimeout = 2 * time.Minute

type ComfyClient struct {
	baseURL    string
	httpClient *http.Client
}

type ComfyOutput struct {
	NodeID    string     `json:"nodeId"`
	Kind      Capability `json:"kind"`
	Filename  string     `json:"filename"`
	Subfolder string     `json:"subfolder,omitempty"`
	Type      string     `json:"type,omitempty"`
	MIMEType  string     `json:"mimeType,omitempty"`
	URL       string     `json:"url"`
}

type ComfyHistory struct {
	PromptID  string        `json:"promptId"`
	Status    string        `json:"status"`
	Completed bool          `json:"completed"`
	Outputs   []ComfyOutput `json:"outputs"`
}

type ComfyQueue struct {
	Running []string `json:"running"`
	Pending []string `json:"pending"`
}

type ComfyUpstreamError struct {
	Operation  string
	StatusCode int
	Body       string
}

func (e *ComfyUpstreamError) Error() string {
	body := strings.TrimSpace(e.Body)
	if len(body) > 1200 {
		body = body[:1200] + "..."
	}
	if body == "" {
		return fmt.Sprintf("ComfyUI %s 失败：HTTP %d", e.Operation, e.StatusCode)
	}
	return fmt.Sprintf("ComfyUI %s 失败：HTTP %d：%s", e.Operation, e.StatusCode, body)
}

func NewComfyClient(baseURL string, client *http.Client) *ComfyClient {
	if client == nil {
		client = &http.Client{Timeout: defaultComfyRequestTimeout}
	}
	return &ComfyClient{
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		httpClient: client,
	}
}

func (c *ComfyClient) HTTPClient() *http.Client {
	if c == nil {
		return nil
	}
	return c.httpClient
}

func (c *ComfyClient) DecorateRequest(req *http.Request) {
	if c == nil || req == nil || c.baseURL == "" {
		return
	}
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("Referer", c.baseURL+"/")
}

func (c *ComfyClient) Upload(ctx context.Context, filename string, mimeType string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("上传文件为空")
	}
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "input.bin"
	}
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "application/octet-stream"
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("type", "input")
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", mimeHeaderValue("form-data", map[string]string{
		"name":     "image",
		"filename": filename,
	}))
	header.Set("Content-Type", mimeType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return "", fmt.Errorf("创建 ComfyUI 上传内容失败: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return "", fmt.Errorf("写入 ComfyUI 上传内容失败: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("关闭 ComfyUI 上传内容失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/upload/image", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	var response struct {
		Name      string `json:"name"`
		Subfolder string `json:"subfolder"`
		Type      string `json:"type"`
	}
	if err := c.doJSON(req, "upload", &response); err != nil {
		return "", err
	}
	name := strings.TrimSpace(response.Name)
	if name == "" {
		return "", errors.New("ComfyUI upload 响应缺少文件名")
	}
	if subfolder := strings.Trim(strings.TrimSpace(response.Subfolder), "/"); subfolder != "" {
		if !strings.HasPrefix(strings.TrimLeft(name, "/"), subfolder+"/") {
			name = path.Join(subfolder, name)
		}
	}
	return name, nil
}

func (c *ComfyClient) Submit(ctx context.Context, graph map[string]any, clientID string) (string, error) {
	if len(graph) == 0 {
		return "", errors.New("ComfyUI prompt 节点图为空")
	}
	payload := map[string]any{"prompt": graph}
	if strings.TrimSpace(clientID) != "" {
		payload["client_id"] = strings.TrimSpace(clientID)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/prompt", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	var response struct {
		PromptID string `json:"prompt_id"`
		Error    any    `json:"error"`
	}
	if err := c.doJSON(req, "prompt", &response); err != nil {
		return "", err
	}
	if strings.TrimSpace(response.PromptID) == "" {
		return "", fmt.Errorf("ComfyUI prompt 响应缺少 prompt_id: %v", response.Error)
	}
	return response.PromptID, nil
}

func (c *ComfyClient) History(ctx context.Context, promptID string) (ComfyHistory, bool, error) {
	promptID = strings.TrimSpace(promptID)
	if promptID == "" {
		return ComfyHistory{}, false, errors.New("prompt_id 不能为空")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/history/"+url.PathEscape(promptID), nil)
	if err != nil {
		return ComfyHistory{}, false, err
	}
	var payload map[string]historyRecord
	if err := c.doJSON(req, "history", &payload); err != nil {
		return ComfyHistory{}, false, err
	}
	record, found := payload[promptID]
	if !found {
		return ComfyHistory{}, false, nil
	}
	outputs, err := c.collectHistoryOutputs(record.Outputs)
	if err != nil {
		return ComfyHistory{}, true, err
	}
	status := strings.TrimSpace(record.Status.StatusStr)
	return ComfyHistory{
		PromptID:  promptID,
		Status:    status,
		Completed: record.Status.Completed || status == "success" || status == "error",
		Outputs:   outputs,
	}, true, nil
}

func (c *ComfyClient) Queue(ctx context.Context) (ComfyQueue, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/queue", nil)
	if err != nil {
		return ComfyQueue{}, err
	}
	var payload struct {
		Running []any `json:"queue_running"`
		Pending []any `json:"queue_pending"`
	}
	if err := c.doJSON(req, "queue", &payload); err != nil {
		return ComfyQueue{}, err
	}
	return ComfyQueue{
		Running: promptIDsFromQueue(payload.Running),
		Pending: promptIDsFromQueue(payload.Pending),
	}, nil
}

func (c *ComfyClient) ObjectInfo(ctx context.Context) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/object_info", nil)
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err := c.doJSON(req, "object_info", &payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// Cancel only targets the exact prompt submitted by this Gateway. ComfyUI's
// interrupt endpoint requires the prompt ID for current versions; the gateway
// never falls back to a global interrupt request.
func (c *ComfyClient) Cancel(ctx context.Context, promptID string) (bool, error) {
	promptID = strings.TrimSpace(promptID)
	if promptID == "" {
		return false, errors.New("prompt_id 不能为空")
	}
	queue, err := c.Queue(ctx)
	if err != nil {
		return false, err
	}
	if containsString(queue.Pending, promptID) {
		if err := c.postJSON(ctx, "/queue", map[string]any{"delete": []string{promptID}}, "cancel_pending"); err != nil {
			return false, err
		}
		return true, nil
	}
	if containsString(queue.Running, promptID) {
		if err := c.postJSON(ctx, "/interrupt", map[string]any{"prompt_id": promptID}, "cancel_running"); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

func (c *ComfyClient) ViewURL(output ComfyOutput) string {
	query := url.Values{}
	query.Set("filename", output.Filename)
	if strings.TrimSpace(output.Subfolder) != "" {
		query.Set("subfolder", output.Subfolder)
	}
	kind := strings.TrimSpace(output.Type)
	if kind == "" {
		kind = "output"
	}
	query.Set("type", kind)
	return c.baseURL + "/view?" + query.Encode()
}

func (c *ComfyClient) postJSON(ctx context.Context, path string, payload any, operation string) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	c.DecorateRequest(req)
	req.Header.Set("Accept", "application/json")
	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("连接 ComfyUI %s 失败: %w", operation, err)
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if readErr != nil {
		return fmt.Errorf("读取 ComfyUI %s 响应失败: %w", operation, readErr)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &ComfyUpstreamError{Operation: operation, StatusCode: response.StatusCode, Body: string(body)}
	}
	// ComfyUI's targeted /interrupt endpoint acknowledges with HTTP 200 and an
	// empty body, unlike its other JSON APIs.
	if len(bytes.TrimSpace(body)) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var target any
	if err := decoder.Decode(&target); err != nil {
		return fmt.Errorf("解析 ComfyUI %s 响应失败: %w", operation, err)
	}
	return nil
}

func (c *ComfyClient) doJSON(req *http.Request, operation string, target any) error {
	c.DecorateRequest(req)
	req.Header.Set("Accept", "application/json")
	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("连接 ComfyUI %s 失败: %w", operation, err)
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if readErr != nil {
		return fmt.Errorf("读取 ComfyUI %s 响应失败: %w", operation, readErr)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &ComfyUpstreamError{Operation: operation, StatusCode: response.StatusCode, Body: string(body)}
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("解析 ComfyUI %s 响应失败: %w", operation, err)
	}
	return nil
}

type historyRecord struct {
	Status  historyStatus          `json:"status"`
	Outputs map[string]historyNode `json:"outputs"`
}

type historyStatus struct {
	StatusStr string `json:"status_str"`
	Completed bool   `json:"completed"`
}

type historyNode map[string][]historyOutput

func (n *historyNode) UnmarshalJSON(data []byte) error {
	var raw map[string][]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	result := make(historyNode, len(raw))
	for key, items := range raw {
		outputs := make([]historyOutput, 0, len(items))
		for _, item := range items {
			var output historyOutput
			if err := json.Unmarshal(item, &output); err != nil || strings.TrimSpace(output.Filename) == "" {
				// ComfyUI 会在同一输出对象旁附带 animated、preview 等非文件标记。
				continue
			}
			outputs = append(outputs, output)
		}
		result[key] = outputs
	}
	*n = result
	return nil
}

type historyOutput struct {
	Filename  string `json:"filename"`
	Subfolder string `json:"subfolder"`
	Type      string `json:"type"`
	Format    string `json:"format"`
}

func (c *ComfyClient) collectHistoryOutputs(nodes map[string]historyNode) ([]ComfyOutput, error) {
	nodeIDs := make([]string, 0, len(nodes))
	for nodeID := range nodes {
		nodeIDs = append(nodeIDs, nodeID)
	}
	sort.Slice(nodeIDs, func(i, j int) bool { return numericLess(nodeIDs[i], nodeIDs[j]) })

	result := make([]ComfyOutput, 0)
	for _, nodeID := range nodeIDs {
		node := nodes[nodeID]
		keys := make([]string, 0, len(node))
		for key := range node {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, outputKey := range keys {
			for _, item := range node[outputKey] {
				if strings.TrimSpace(item.Filename) == "" {
					continue
				}
				if itemType := strings.TrimSpace(item.Type); itemType != "" && !strings.EqualFold(itemType, "output") {
					continue
				}
				kind, mimeType := classifyComfyOutput(outputKey, item.Format, item.Filename)
				if kind == "" {
					continue
				}
				output := ComfyOutput{
					NodeID:    nodeID,
					Kind:      kind,
					Filename:  item.Filename,
					Subfolder: item.Subfolder,
					Type:      item.Type,
					MIMEType:  mimeType,
				}
				output.URL = c.ViewURL(output)
				result = append(result, output)
			}
		}
	}
	return result, nil
}

func classifyComfyOutput(outputKey string, format string, filename string) (Capability, string) {
	format = strings.ToLower(strings.TrimSpace(format))
	extension := strings.ToLower(path.Ext(filename))
	switch {
	case strings.Contains(format, "mp4") || strings.Contains(format, "webm") || strings.Contains(format, "video"):
		return CapabilityVideo, "video/mp4"
	case strings.Contains(format, "audio/") || strings.Contains(format, "audio"):
		return CapabilityAudio, strings.TrimSpace(format)
	case extension == ".mp4" || extension == ".webm" || extension == ".mov" || extension == ".m4v":
		return CapabilityVideo, map[string]string{".mp4": "video/mp4", ".webm": "video/webm", ".mov": "video/quicktime", ".m4v": "video/mp4"}[extension]
	case extension == ".mp3" || extension == ".wav" || extension == ".flac" || extension == ".ogg" || extension == ".m4a":
		return CapabilityAudio, map[string]string{".mp3": "audio/mpeg", ".wav": "audio/wav", ".flac": "audio/flac", ".ogg": "audio/ogg", ".m4a": "audio/mp4"}[extension]
	case strings.Contains(strings.ToLower(outputKey), "audio"):
		return CapabilityAudio, "audio/wav"
	case strings.Contains(strings.ToLower(outputKey), "image") || strings.Contains(strings.ToLower(outputKey), "gif"):
		if extension == ".png" {
			return CapabilityImage, "image/png"
		}
		if extension == ".webp" {
			return CapabilityImage, "image/webp"
		}
		return CapabilityImage, "image/jpeg"
	default:
		return "", ""
	}
}

func promptIDsFromQueue(items []any) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		switch value := item.(type) {
		case []any:
			for _, child := range value {
				if text, ok := child.(string); ok && strings.TrimSpace(text) != "" {
					result = append(result, text)
					break
				}
			}
		case map[string]any:
			for _, key := range []string{"prompt_id", "promptId", "id"} {
				if text, ok := value[key].(string); ok && strings.TrimSpace(text) != "" {
					result = append(result, text)
					break
				}
			}
		case string:
			if strings.TrimSpace(value) != "" {
				result = append(result, value)
			}
		}
	}
	return result
}

func numericLess(left string, right string) bool {
	leftNumber, leftErr := strconv.ParseInt(left, 10, 64)
	rightNumber, rightErr := strconv.ParseInt(right, 10, 64)
	if leftErr == nil && rightErr == nil {
		return leftNumber < rightNumber
	}
	return left < right
}

func mimeHeaderValue(disposition string, params map[string]string) string {
	parts := []string{disposition}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf(`%s="%s"`, key, strings.ReplaceAll(params[key], `"`, `\"`)))
	}
	return strings.Join(parts, "; ")
}
