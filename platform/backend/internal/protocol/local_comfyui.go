package protocol

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	LocalComfyUIImage = "local-comfyui-image"
	LocalComfyUIVideo = "local-comfyui-video"
	LocalComfyUIAudio = "local-comfyui-audio"
)

// LocalComfyUIAdapters returns the trusted host adapters that are available
// without installing a plugin package.
func LocalComfyUIAdapters() []Adapter {
	return []Adapter{
		localComfyUIAdapter(LocalComfyUIImage, "本地 ComfyUI 图片", CapabilityImage),
		localComfyUIAdapter(LocalComfyUIVideo, "本地 ComfyUI 视频", CapabilityVideo),
		localComfyUIAdapter(LocalComfyUIAudio, "本地 ComfyUI 音频", CapabilityAudio),
	}
}

func localComfyUIAdapter(id, name string, capability Capability) Adapter {
	info := metadata(id, name, "影策本地 ComfyUI", capability, "POST /v1/tasks", "GET /v1/tasks/{task_id}", "application/json")
	info.Description = "通过影策 ComfyUI Gateway 执行已验证的本地工作流；模型标识即工作流 ID。"
	info.Execution = "declarative"
	info.DetachedPolling = true
	info.Parameters = localComfyUIParameters(capability)
	return builtinAdapter{
		info: info,
		create: func(request GenerationRequest) (RequestSpec, error) {
			body, err := localComfyUICreateBody(id, capability, request)
			if err != nil {
				return RequestSpec{}, err
			}
			return jsonSpec(http.MethodPost, "/v1/tasks", body), nil
		},
		parseCreate: parseLocalComfyUICreate,
		poll: func(context PollContext) (RequestSpec, error) {
			if strings.TrimSpace(context.TaskID) == "" {
				return RequestSpec{}, errors.New("ComfyUI 任务 ID 不能为空")
			}
			return RequestSpec{Method: http.MethodGet, Path: "/v1/tasks/" + url.PathEscape(strings.TrimSpace(context.TaskID))}, nil
		},
		parsePoll: parseLocalComfyUIPoll,
		cancel: func(context PollContext) (RequestSpec, error) {
			if strings.TrimSpace(context.TaskID) == "" {
				return RequestSpec{}, errors.New("ComfyUI 任务 ID 不能为空")
			}
			return RequestSpec{Method: http.MethodDelete, Path: "/v1/tasks/" + url.PathEscape(strings.TrimSpace(context.TaskID))}, nil
		},
	}
}

func localComfyUIParameters(capability Capability) []Parameter {
	parameters := []Parameter{
		{Name: "model", Type: "string", Required: true, Mapping: "workflowId", Description: "模型标识即 Gateway 工作流 ID。"},
		{Name: "prompt", Type: "string", Required: true, Mapping: "prompt"},
		{Name: "images", Type: "media[]", Mapping: "images", Description: "图片、首帧或蒙版，按 role 和 order 写入工作流槽位。"},
		{Name: "videos", Type: "media[]", Mapping: "videos"},
		{Name: "audios", Type: "media[]", Mapping: "audios"},
	}
	switch capability {
	case CapabilityImage:
		parameters = append(parameters,
			Parameter{Name: "aspectRatio", Type: "string", Mapping: "width/height"},
			Parameter{Name: "imageCount", Type: "integer", Mapping: "count"},
		)
	case CapabilityVideo:
		parameters = append(parameters,
			Parameter{Name: "aspectRatio", Type: "string", Mapping: "aspectRatio"},
			Parameter{Name: "duration", Type: "integer", Mapping: "duration"},
			Parameter{Name: "resolution", Type: "string", Mapping: "resolution"},
			Parameter{Name: "fps", Type: "number", Mapping: "fps"},
		)
	case CapabilityAudio:
		parameters = append(parameters,
			Parameter{Name: "format", Type: "string", Mapping: "format"},
			Parameter{Name: "instructions", Type: "string", Mapping: "instructions"},
			Parameter{Name: "language", Type: "string", Mapping: "language"},
			Parameter{Name: "speed", Type: "number", Mapping: "speed"},
			Parameter{Name: "emotion", Type: "string", Mapping: "emotion"},
		)
	}
	return parameters
}

func localComfyUICreateBody(protocolID string, capability Capability, request GenerationRequest) (map[string]any, error) {
	workflowID := strings.TrimSpace(request.Model)
	if workflowID == "" {
		return nil, errors.New("本地 ComfyUI 工作流 ID 不能为空")
	}
	operation := strings.TrimSpace(request.Operation)
	if operation == "" {
		operation = inferLocalComfyUIOperation(capability, request)
	}
	if capability == CapabilityVideo && (len(request.Videos) > 0 || len(request.Audios) > 0) {
		operation = "reference_to_video"
	}
	body := map[string]any{
		"workflowId": workflowID,
		"capability": string(capability),
		"operation":  operation,
		"prompt":     strings.TrimSpace(request.Prompt),
	}
	images, mask := localComfyUIMedia(request.Images)
	if len(images) > 0 {
		body["images"] = images
	}
	if mask != nil {
		body["mask"] = mask
	}
	if videos := localComfyUIMediaValues(request.Videos); len(videos) > 0 {
		body["videos"] = videos
	}
	if audios := localComfyUIMediaValues(request.Audios); len(audios) > 0 {
		body["audios"] = audios
	}
	if seed := localComfyUISeed(request.ProviderOptions[protocolID]); seed > 0 {
		body["seed"] = seed
	}
	switch capability {
	case CapabilityImage:
		width, height := localComfyUIImageDimensions(request.AspectRatio)
		if width > 0 && height > 0 {
			body["width"] = width
			body["height"] = height
		}
		if request.ImageCount > 0 {
			body["count"] = request.ImageCount
		}
	case CapabilityVideo:
		if value := strings.TrimSpace(request.AspectRatio); value != "" {
			body["aspectRatio"] = value
		}
		if value := strings.TrimSpace(request.Resolution); value != "" {
			body["resolution"] = value
		}
		if request.Duration > 0 {
			body["duration"] = request.Duration
		}
		if request.Output.FPS > 0 {
			body["fps"] = request.Output.FPS
		}
	case CapabilityAudio:
		if value := strings.TrimSpace(request.Output.Format); value != "" {
			body["format"] = value
		}
		options := request.ProviderOptions[protocolID]
		if value := firstNonEmpty(strings.TrimSpace(optionString(options, "instructions")), strings.TrimSpace(stringValue(request.Extra["audioInstructions"])), strings.TrimSpace(request.Instructions)); value != "" {
			body["instructions"] = value
		}
		if value := firstNonEmpty(strings.TrimSpace(optionString(options, "language")), strings.TrimSpace(stringValue(request.Extra["audioLanguage"]))); value != "" {
			body["language"] = value
		}
		if value, ok := optionFloat(options, "speed"); ok {
			body["speed"] = value
		} else if value, ok := localComfyUIFloat(request.Extra["audioSpeed"]); ok {
			body["speed"] = value
		}
		if value := strings.TrimSpace(optionString(options, "emotion")); value != "" {
			body["emotion"] = value
		}
	}
	return body, nil
}

func optionString(options map[string]any, key string) string {
	if options == nil {
		return ""
	}
	return strings.TrimSpace(stringValue(options[key]))
}

func optionFloat(options map[string]any, key string) (float64, bool) {
	if options == nil {
		return 0, false
	}
	return localComfyUIFloat(options[key])
}

func localComfyUIFloat(value any) (float64, bool) {
	switch item := value.(type) {
	case float64:
		return item, item > 0
	case float32:
		return float64(item), item > 0
	case int:
		return float64(item), item > 0
	case int64:
		return float64(item), item > 0
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(item), 64)
		return parsed, err == nil && parsed > 0
	default:
		return 0, false
	}
}

func inferLocalComfyUIOperation(capability Capability, request GenerationRequest) string {
	switch capability {
	case CapabilityImage:
		if len(request.Images) > 0 {
			return "image_to_image"
		}
		return "text_to_image"
	case CapabilityVideo:
		hasReference := false
		for _, image := range request.Images {
			switch strings.TrimSpace(image.Role) {
			case "first_frame", "last_frame":
				return "image_to_video"
			case "reference_image", "":
				hasReference = true
			}
		}
		if hasReference || len(request.Videos) > 0 || len(request.Audios) > 0 {
			return "reference_to_video"
		}
		return "text_to_video"
	case CapabilityAudio:
		if len(request.Audios) > 0 {
			return "voice_clone"
		}
		return "text_to_speech"
	default:
		return ""
	}
}

func localComfyUIMedia(values []MediaReference) ([]any, map[string]any) {
	images := make([]any, 0, len(values))
	var mask map[string]any
	for index, value := range values {
		item := localComfyUIMediaValue(value, "image", index)
		if item == nil {
			continue
		}
		if strings.TrimSpace(value.Role) == "mask" {
			mask = item
			continue
		}
		images = append(images, item)
	}
	return images, mask
}

func localComfyUIMediaValues(values []MediaReference) []any {
	result := make([]any, 0, len(values))
	for index, value := range values {
		kind := strings.TrimSpace(value.Kind)
		if item := localComfyUIMediaValue(value, kind, index); item != nil {
			result = append(result, item)
		}
	}
	return result
}

func localComfyUIMediaValue(value MediaReference, kind string, index int) map[string]any {
	dataURL := strings.TrimSpace(value.DataURL)
	rawURL := strings.TrimSpace(value.URL)
	if dataURL == "" && strings.HasPrefix(strings.ToLower(rawURL), "data:") {
		dataURL = rawURL
		rawURL = ""
	}
	if dataURL == "" && rawURL == "" {
		return nil
	}
	role := strings.TrimSpace(value.Role)
	if role == "" || role == "edit_source" {
		role = "reference_image"
	}
	item := map[string]any{"kind": kind, "mimeType": strings.TrimSpace(value.MIMEType), "role": role, "order": value.Order}
	if dataURL != "" {
		item["dataUrl"] = dataURL
	} else {
		item["url"] = rawURL
	}
	if value.ID != "" {
		item["id"] = value.ID
	}
	if item["order"] == 0 {
		item["order"] = index
	}
	return item
}

func localComfyUISeed(options map[string]any) int64 {
	if options != nil {
		for _, key := range []string{"seed", "randomSeed"} {
			switch value := options[key].(type) {
			case float64:
				if value > 0 {
					return int64(value)
				}
			case int:
				if value > 0 {
					return int64(value)
				}
			case int64:
				if value > 0 {
					return value
				}
			case string:
				if parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64); err == nil && parsed > 0 {
					return parsed
				}
			}
		}
	}
	var buffer [8]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return 0
	}
	return int64(binary.LittleEndian.Uint64(buffer[:]) & 0x7fffffffffffffff)
}

func localComfyUIImageDimensions(value string) (int, int) {
	value = strings.ToLower(strings.TrimSpace(value))
	if width, height, ok := localComfyUIPixelDimensions(value); ok {
		return width, height
	}
	ratio := value
	if cut := strings.Index(ratio, " ("); cut >= 0 {
		ratio = strings.TrimSpace(ratio[:cut])
	}
	presets := map[string][2]int{
		"1:1": {1024, 1024}, "3:2": {1536, 1024}, "2:3": {1024, 1536},
		"4:3": {1360, 1024}, "3:4": {1024, 1360}, "16:9": {1824, 1024},
		"9:16": {1024, 1824}, "21:9": {2048, 878},
	}
	if dimensions, ok := presets[ratio]; ok {
		return dimensions[0], dimensions[1]
	}
	return 1024, 1024
}

func localComfyUIPixelDimensions(value string) (int, int, bool) {
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == 'x' || r == '*' })
	if len(parts) != 2 {
		return 0, 0, false
	}
	width, widthErr := strconv.Atoi(strings.TrimSpace(parts[0]))
	height, heightErr := strconv.Atoi(strings.TrimSpace(parts[1]))
	if widthErr != nil || heightErr != nil || width <= 0 || height <= 0 {
		return 0, 0, false
	}
	return width, height, true
}

func parseLocalComfyUICreate(body map[string]any) (CreateResult, error) {
	taskID := strings.TrimSpace(stringValue(body["taskId"]))
	if taskID == "" {
		taskID = strings.TrimSpace(stringValue(body["task_id"]))
	}
	if taskID == "" {
		return CreateResult{}, errors.New("ComfyUI Gateway 创建响应缺少 taskId")
	}
	return CreateResult{TaskID: taskID, Status: protocolStatus(body["status"]), Stage: strings.TrimSpace(stringValue(body["status"]))}, nil
}

func parseLocalComfyUIPoll(_ PollContext, body map[string]any) (PollResult, error) {
	taskID := strings.TrimSpace(stringValue(body["taskId"]))
	status := protocolStatus(body["status"])
	stage := strings.TrimSpace(stringValue(body["stage"]))
	queueAhead := intValue(body["queueAhead"])
	result := &Result{}
	if outputs, ok := body["outputs"].([]any); ok {
		for _, raw := range outputs {
			item, _ := raw.(map[string]any)
			reference := MediaReference{
				URL:      strings.TrimSpace(stringValue(item["url"])),
				MIMEType: strings.TrimSpace(stringValue(item["mimeType"])),
				Name:     strings.TrimSpace(stringValue(item["filename"])),
			}
			reference.Metadata = map[string]any{"nodeId": strings.TrimSpace(stringValue(item["nodeId"]))}
			switch strings.ToLower(strings.TrimSpace(stringValue(item["kind"]))) {
			case "image":
				result.Images = append(result.Images, reference)
			case "video":
				result.Videos = append(result.Videos, reference)
			case "audio":
				result.Audios = append(result.Audios, reference)
			}
		}
	}
	if status == StatusFailed {
		return PollResult{TaskID: taskID, Status: status, Message: strings.TrimSpace(stringValue(body["error"])), Stage: stage, QueueAhead: queueAhead}, nil
	}
	if status == StatusSucceeded && len(result.Images)+len(result.Videos)+len(result.Audios) == 0 {
		return PollResult{TaskID: taskID, Status: StatusFailed, Message: "ComfyUI 任务成功但没有输出"}, nil
	}
	return PollResult{TaskID: taskID, Status: status, Result: result, Stage: stage, QueueAhead: queueAhead}, nil
}

func intValue(value any) int {
	switch item := value.(type) {
	case int:
		return item
	case int64:
		return int(item)
	case float64:
		return int(item)
	case json.Number:
		parsed, _ := item.Int64()
		return int(parsed)
	default:
		return 0
	}
}

func protocolStatus(value any) Status {
	switch strings.ToLower(strings.TrimSpace(stringValue(value))) {
	case "succeeded", "success", "completed":
		return StatusSucceeded
	case "failed", "error":
		return StatusFailed
	case "cancelled", "canceled":
		return StatusCancelled
	case "processing", "running":
		return StatusProcessing
	case "queued", "pending", "accepted":
		return StatusPending
	default:
		return StatusPending
	}
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}
