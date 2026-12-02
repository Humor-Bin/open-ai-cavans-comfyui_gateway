package comfygateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
)

const compatWaitTimeout = 15 * time.Minute

type openAIImageRequest struct {
	Model          string `json:"model"`
	Prompt         string `json:"prompt"`
	Size           string `json:"size"`
	Quality        string `json:"quality"`
	ResponseFormat string `json:"response_format"`
	N              int    `json:"n"`
}

func (s *Server) handleOpenAIImageGenerations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST")
		return
	}
	var request openAIImageRequest
	if err := decodeJSONBody(r, &request); err != nil {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	s.completeOpenAIImageRequest(w, r, request, nil)
}

func (s *Server) handleOpenAIImageEdits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST")
		return
	}
	if err := r.ParseMultipartForm(maxNativeRequestBytes); err != nil {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", "图片编辑请求必须使用 multipart/form-data")
		return
	}
	if value := r.FormValue("mask"); value != "" {
		writeNativeError(w, http.StatusBadRequest, "unsupported_mask", "当前兼容层没有把独立 mask 文件转换为工作流蒙版")
		return
	}
	request := openAIImageRequest{
		Model:          strings.TrimSpace(r.FormValue("model")),
		Prompt:         strings.TrimSpace(r.FormValue("prompt")),
		Size:           strings.TrimSpace(r.FormValue("size")),
		Quality:        strings.TrimSpace(r.FormValue("quality")),
		ResponseFormat: strings.TrimSpace(r.FormValue("response_format")),
	}
	if value := strings.TrimSpace(r.FormValue("n")); value != "" {
		request.N, _ = strconv.Atoi(value)
	}
	files := append(multipartFiles(r.MultipartForm, "image"), multipartFiles(r.MultipartForm, "image[]")...)
	if len(files) == 0 {
		writeNativeError(w, http.StatusBadRequest, "missing_image", "图片编辑请求缺少 image 文件")
		return
	}
	s.completeOpenAIImageRequest(w, r, request, files)
}

func (s *Server) completeOpenAIImageRequest(w http.ResponseWriter, r *http.Request, request openAIImageRequest, files []*multipart.FileHeader) {
	images := make([]NativeMedia, 0, len(files))
	for index, header := range files {
		file, err := header.Open()
		if err != nil {
			writeNativeError(w, http.StatusBadRequest, "invalid_image", err.Error())
			return
		}
		data, readErr := io.ReadAll(io.LimitReader(file, 64<<20))
		_ = file.Close()
		if readErr != nil {
			writeNativeError(w, http.StatusBadRequest, "invalid_image", readErr.Error())
			return
		}
		name := path.Base(strings.TrimSpace(header.Filename))
		if name == "" || name == "." {
			name = fmt.Sprintf("image-%d.png", index+1)
		}
		uploaded, err := s.comfy.Upload(r.Context(), name, header.Header.Get("Content-Type"), data)
		if err != nil {
			writeNativeError(w, http.StatusBadGateway, "image_upload_failed", err.Error())
			return
		}
		images = append(images, NativeMedia{Name: uploaded, Role: "reference_image", Order: index})
	}
	width, height, aspectRatio := imageDimensionsFromSize(request.Size)
	taskRequest := NativeCreateRequest{
		WorkflowID:  strings.TrimSpace(request.Model),
		Capability:  CapabilityImage,
		Prompt:      strings.TrimSpace(request.Prompt),
		Images:      images,
		Width:       width,
		Height:      height,
		AspectRatio: aspectRatio,
	}
	if request.N > 0 {
		taskRequest.Count = &request.N
	}
	task, err := s.createNativeTask(r.Context(), taskRequest)
	if err != nil {
		writeNativeError(w, http.StatusBadRequest, "image_task_failed", err.Error())
		return
	}
	task, err = s.waitTask(r.Context(), task.ID)
	if err != nil {
		writeNativeError(w, http.StatusBadGateway, "image_task_failed", err.Error())
		return
	}
	outputs := outputsByKind(task.Outputs, CapabilityImage)
	if len(outputs) == 0 {
		writeNativeError(w, http.StatusBadGateway, "empty_output", "工作流任务成功但没有图片输出")
		return
	}
	data := make([]map[string]any, 0, len(outputs))
	for _, output := range outputs {
		item := map[string]any{"url": s.absoluteURL(r, s.signedViewPath(output))}
		if strings.EqualFold(strings.TrimSpace(request.ResponseFormat), "b64_json") {
			encoded, err := s.readComfyOutput(r.Context(), output)
			if err != nil {
				writeNativeError(w, http.StatusBadGateway, "output_download_failed", err.Error())
				return
			}
			item = map[string]any{"b64_json": encoded}
		}
		data = append(data, item)
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"created": time.Now().Unix(), "data": data})
}

func (s *Server) handleAudioTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST")
		return
	}
	var request struct {
		Model        string  `json:"model"`
		Input        string  `json:"input"`
		Voice        string  `json:"voice"`
		Format       string  `json:"response_format"`
		Speed        float64 `json:"speed"`
		Instructions string  `json:"instructions"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	taskRequest := NativeCreateRequest{
		WorkflowID:   strings.TrimSpace(request.Model),
		Capability:   CapabilityAudio,
		Prompt:       strings.TrimSpace(request.Input),
		Instructions: strings.TrimSpace(request.Instructions),
	}
	if request.Speed > 0 {
		taskRequest.Speed = &request.Speed
	}
	task, err := s.createNativeTask(r.Context(), taskRequest)
	if err != nil {
		writeNativeError(w, http.StatusBadRequest, "audio_task_failed", err.Error())
		return
	}
	writeJSONResponse(w, http.StatusAccepted, map[string]any{
		"id": task.ID, "task_id": task.ID, "status": "queued",
	})
}

func (s *Server) handleAudioTask(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/v1/audio/tasks/"))
	if taskID == "" {
		writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
		return
	}
	if r.Method == http.MethodDelete {
		s.handleCompatDelete(w, r, taskID)
		return
	}
	if r.Method != http.MethodGet {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET 或 DELETE")
		return
	}
	task, err := s.taskOrRecover(r.Context(), taskID)
	if err != nil {
		writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
		return
	}
	updated, err := s.refreshTask(r.Context(), task)
	if err != nil {
		writeNativeError(w, http.StatusBadGateway, "comfy_poll_failed", err.Error())
		return
	}
	payload := map[string]any{"id": taskID, "task_id": taskID, "status": compatStatus(updated.Status)}
	if updated.Status == "succeeded" {
		outputs := outputsByKind(updated.Outputs, CapabilityAudio)
		if len(outputs) == 0 {
			payload["status"] = "failed"
			payload["error"] = map[string]any{"message": "任务完成但没有音频输出", "code": "empty_output"}
		} else {
			payload["audio_url"] = s.absoluteURL(r, s.signedViewPath(outputs[0]))
			payload["output"] = map[string]any{"url": payload["audio_url"]}
		}
	}
	if updated.Status == "failed" {
		payload["error"] = map[string]any{"message": updated.Error, "code": "workflow_failed"}
	}
	writeJSONResponse(w, http.StatusOK, payload)
}

func (s *Server) handleMusicTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST")
		return
	}
	var request struct {
		Model            string  `json:"model"`
		Lyrics           string  `json:"lyrics"`
		Prompt           string  `json:"prompt"`
		Input            string  `json:"input"`
		Tags             string  `json:"tags"`
		VoiceDescription string  `json:"voiceDescription"`
		DurationSeconds  float64 `json:"durationSeconds"`
		Language         string  `json:"language"`
		BPM              int64   `json:"bpm"`
		KeyScale         string  `json:"keyScale"`
		ReferenceAudio   string  `json:"referenceAudio"`
		Seed             *int64  `json:"seed"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	model := strings.TrimSpace(request.Model)
	lyrics := strings.TrimSpace(firstNonEmpty(request.Lyrics, request.Prompt, request.Input))
	tags := strings.TrimSpace(request.Tags)
	voice := strings.TrimSpace(request.VoiceDescription)
	referenceAudio := strings.TrimSpace(request.ReferenceAudio)
	if lyrics == "" {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", "歌词不能为空")
		return
	}
	if tags == "" {
		tags = voice
	}
	if tags == "" {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", "歌曲风格标签或文本音色描述不能为空")
		return
	}
	switch model {
	case "ace-step-1.5-turbo", "minimax-music3":
		if referenceAudio != "" {
			writeNativeError(w, http.StatusBadRequest, "reference_audio_not_supported", "当前歌曲模型不支持参考音频音色")
			return
		}
	case "ace-step-1.5-turbo-voice-ref":
		if referenceAudio == "" {
			writeNativeError(w, http.StatusBadRequest, "reference_audio_required", "参考音色歌曲模型必须提供参考音频")
			return
		}
	default:
		writeNativeError(w, http.StatusBadRequest, "workflow_not_found", "歌曲模型不存在")
		return
	}
	duration := request.DurationSeconds
	if duration == 0 {
		duration = 60
	}
	if duration < 5 || duration > 300 {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", "歌曲时长必须在 5–300 秒之间")
		return
	}
	var bpm *int64
	if request.BPM > 0 {
		if request.BPM < 10 || request.BPM > 300 {
			writeNativeError(w, http.StatusBadRequest, "invalid_request", "BPM 必须在 10–300 之间")
			return
		}
		bpm = &request.BPM
	}
	taskRequest := NativeCreateRequest{
		WorkflowID: model, Capability: CapabilityAudio, Operation: "text_to_music",
		Lyrics: lyrics, Tags: tags, VoiceDescription: voice, Duration: &duration,
		Language: strings.TrimSpace(request.Language), BPM: bpm, KeyScale: strings.TrimSpace(request.KeyScale), Seed: request.Seed,
	}
	if model == "ace-step-1.5-turbo-voice-ref" {
		taskRequest.Operation = "music_with_reference_voice"
		taskRequest.Audios = []NativeMedia{nativeMediaFromValue(referenceAudio, "reference_audio", 0)}
	}
	task, err := s.createNativeTask(r.Context(), taskRequest)
	if err != nil {
		writeNativeError(w, http.StatusBadRequest, "music_task_failed", err.Error())
		return
	}
	writeJSONResponse(w, http.StatusAccepted, map[string]any{
		"id": task.ID, "task_id": task.ID, "status": "queued",
	})
}

func (s *Server) handleMusicTask(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/v1/audio/music/tasks/"))
	if taskID == "" {
		writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
		return
	}
	if r.Method == http.MethodDelete {
		s.handleCompatDelete(w, r, taskID)
		return
	}
	if r.Method != http.MethodGet {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET 或 DELETE")
		return
	}
	task, err := s.taskOrRecover(r.Context(), taskID)
	if err != nil {
		writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
		return
	}
	updated, err := s.refreshTask(r.Context(), task)
	if err != nil {
		writeNativeError(w, http.StatusBadGateway, "comfy_poll_failed", err.Error())
		return
	}
	payload := map[string]any{
		"id": taskID, "task_id": taskID, "status": compatStatus(updated.Status),
		"progress": updated.Progress, "progressText": updated.ProgressText, "nodeId": updated.NodeID,
	}
	if updated.Status == "succeeded" {
		outputs := outputsByKind(updated.Outputs, CapabilityAudio)
		if len(outputs) == 0 {
			payload["status"] = "failed"
			payload["error"] = map[string]any{"message": "任务完成但没有音频输出", "code": "empty_output"}
		} else {
			payload["audio_url"] = s.absoluteURL(r, s.signedViewPath(outputs[0]))
			payload["output"] = map[string]any{"url": payload["audio_url"]}
		}
	}
	if updated.Status == "failed" {
		payload["error"] = map[string]any{"message": updated.Error, "code": "workflow_failed"}
	}
	writeJSONResponse(w, http.StatusOK, payload)
}

func (s *Server) handleAutoDLCompat(w http.ResponseWriter, r *http.Request) {
	const prefix = "/api/v1/comfyui/comfyui_workflow/"
	if r.Method == http.MethodDelete {
		taskID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, prefix+"result/"))
		if taskID == "" || taskID == r.URL.Path {
			writeAutoDLError(w, "task_not_found", "任务不存在")
			return
		}
		task := s.tasks.Get(taskID)
		if task == nil || task.Recovered {
			writeAutoDLError(w, "task_owner_unknown", "该任务不能安全取消")
			return
		}
		cancelled, err := s.comfy.Cancel(r.Context(), taskID)
		if err != nil {
			writeAutoDLError(w, "comfy_cancel_failed", err.Error())
			return
		}
		if cancelled {
			s.tasks.Update(taskID, "cancelled", nil, "")
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": map[string]any{"task_id": taskID, "status": "cancelled"},
		})
		return
	}
	if r.Method == http.MethodGet {
		taskID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, prefix+"result/"))
		if taskID == "" || taskID == r.URL.Path {
			writeAutoDLError(w, "task_not_found", "任务不存在")
			return
		}
		task, err := s.taskOrRecover(r.Context(), taskID)
		if err != nil {
			writeAutoDLError(w, "task_not_found", "任务不存在")
			return
		}
		updated, err := s.refreshTask(r.Context(), task)
		if err != nil {
			writeAutoDLError(w, "comfy_poll_failed", err.Error())
			return
		}
		data := map[string]any{
			"task_id": taskID, "status": compatStatus(updated.Status), "message": updated.Error,
			"progress": updated.Progress, "progress_text": updated.ProgressText, "node_id": updated.NodeID,
		}
		if updated.Status == "succeeded" {
			results := make([]map[string]any, 0, len(updated.Outputs))
			for _, output := range updated.Outputs {
				results = append(results, map[string]any{
					"type": string(output.Kind), "url": s.absoluteURL(r, s.signedViewPath(output)),
					"mime_type": output.MIMEType,
				})
			}
			data["results"] = results
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{"code": 0, "msg": "success", "data": data})
		return
	}
	if r.Method != http.MethodPost {
		writeAutoDLError(w, "method_not_allowed", "仅支持 GET、POST 或 DELETE")
		return
	}
	workflowID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, prefix))
	if workflowID == "" || strings.Contains(workflowID, "/") {
		writeAutoDLError(w, "workflow_not_found", "工作流不存在")
		return
	}
	var body map[string]any
	if err := decodeJSONBody(r, &body); err != nil {
		writeAutoDLError(w, "invalid_request", err.Error())
		return
	}
	request, err := autoDLNativeRequest(workflowID, body)
	if err != nil {
		writeAutoDLError(w, "invalid_request", err.Error())
		return
	}
	workflow, err := s.registry.Get(workflowID)
	if err != nil {
		writeAutoDLError(w, "workflow_not_found", err.Error())
		return
	}
	normalizeAutoDLImageRoles(workflow, &request)
	task, err := s.createNativeTask(r.Context(), request)
	if err != nil {
		writeAutoDLError(w, "task_create_failed", err.Error())
		return
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{
		"code": 0,
		"msg":  "success",
		"data": map[string]any{"task_id": task.ID, "status": "queued"},
	})
}

func autoDLNativeRequest(workflowID string, body map[string]any) (NativeCreateRequest, error) {
	request := NativeCreateRequest{
		WorkflowID:  workflowID,
		Capability:  CapabilityVideo,
		Prompt:      strings.TrimSpace(anyString(body["prompt"])),
		AspectRatio: strings.TrimSpace(anyString(body["aspect_ratio"])),
	}
	requestedResolution := strings.ToLower(strings.TrimSpace(anyString(body["resolution"])))
	// Resolution belongs to the selected workflow. Bind validates select values and
	// converts 480p/720p/1080p to megapixels for numeric ResolutionSelector inputs.
	// Keeping the requested value allows candidate workflows to expose higher tiers
	// without maintaining a second protocol-level allowlist here.
	request.Resolution = requestedResolution
	if request.AspectRatio == "" {
		request.AspectRatio = ratioFromResolution(requestedResolution)
	}
	if request.AspectRatio == "" {
		request.AspectRatio = ratioFromResolution(request.Resolution)
	}
	if duration := anyFloat(body["duration"]); duration > 0 {
		request.Duration = &duration
	}
	for index := 0; index < 9; index++ {
		value := strings.TrimSpace(anyString(body[fmt.Sprintf("ref_image_%d", index)]))
		if value != "" {
			request.Images = append(request.Images, nativeMediaFromValue(value, "reference_image", index))
		}
	}
	if value := strings.TrimSpace(anyString(body["first_frame"])); value != "" {
		request.Images = append(request.Images, nativeMediaFromValue(value, "first_frame", 0))
	}
	if value := strings.TrimSpace(anyString(body["last_frame"])); value != "" {
		request.Images = append(request.Images, nativeMediaFromValue(value, "last_frame", 1))
	}
	for index := 0; index < 3; index++ {
		value := strings.TrimSpace(anyString(body[fmt.Sprintf("ref_audio_%d", index)]))
		if value != "" {
			request.Audios = append(request.Audios, nativeMediaFromValue(value, "reference_audio", index))
		}
	}
	if request.Prompt == "" && len(request.Images) == 0 && len(request.Audios) == 0 {
		return NativeCreateRequest{}, errors.New("请求缺少 prompt 或参考素材")
	}
	return request, nil
}

// AutoDL callers that only know ref_image_N still need to drive workflows whose
// sidecar declares semantic frame roles. Preserve explicit roles whenever the
// workflow exposes a reference_image slot; otherwise assign generic images in
// their submitted order to the declared image roles.
func normalizeAutoDLImageRoles(workflow *Workflow, request *NativeCreateRequest) {
	if workflow == nil || request == nil || len(request.Images) == 0 {
		return
	}
	roles := make([]string, 0, len(workflow.Fields))
	for _, field := range workflow.Fields {
		if field.Synthetic || field.Source != FieldSourceImage {
			continue
		}
		role := normalizeRole(field.Role)
		if role == "reference_image" {
			return
		}
		roles = append(roles, role)
	}
	for index := range request.Images {
		if normalizeRole(request.Images[index].Role) != "reference_image" {
			continue
		}
		if index < len(roles) && roles[index] != "" {
			request.Images[index].Role = roles[index]
		}
	}
}

func nativeMediaFromValue(value string, role string, order int) NativeMedia {
	value = strings.TrimSpace(value)
	media := NativeMedia{Role: role, Order: order}
	if strings.HasPrefix(strings.ToLower(value), "data:") {
		media.DataURL = value
	} else {
		media.URL = value
	}
	return media
}

func (s *Server) waitTask(ctx context.Context, taskID string) (*storedTask, error) {
	task := s.tasks.Get(taskID)
	if task == nil {
		return nil, errors.New("任务不存在")
	}
	deadline := time.Now().Add(compatWaitTimeout)
	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()
	for {
		updated, err := s.refreshTask(ctx, task)
		if err == nil && updated != nil {
			switch updated.Status {
			case "succeeded", "cancelled":
				return updated, nil
			case "failed":
				return nil, fmt.Errorf("%s", firstNonEmpty(updated.Error, "工作流任务失败"))
			}
		}
		if time.Now().After(deadline) {
			return nil, errors.New("等待工作流结果超时")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *Server) readComfyOutput(ctx context.Context, output ComfyOutput) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, output.URL, nil)
	if err != nil {
		return "", err
	}
	s.comfy.DecorateRequest(request)
	response, err := s.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("读取 ComfyUI 输出失败: HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 128<<20))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func (s *Server) handleCompatDelete(w http.ResponseWriter, r *http.Request, taskID string) {
	task := s.tasks.Get(taskID)
	if task == nil || task.Recovered {
		writeNativeError(w, http.StatusConflict, "task_owner_unknown", "该任务不能安全取消")
		return
	}
	cancelled, err := s.comfy.Cancel(r.Context(), taskID)
	if err != nil {
		writeNativeError(w, http.StatusBadGateway, "comfy_cancel_failed", err.Error())
		return
	}
	if cancelled {
		s.tasks.Update(taskID, "cancelled", nil, "")
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"id": taskID, "status": "cancelled"})
}

func multipartFiles(form *multipart.Form, key string) []*multipart.FileHeader {
	if form == nil {
		return nil
	}
	return append([]*multipart.FileHeader(nil), form.File[key]...)
}

func imageDimensionsFromSize(value string) (*int, *int, string) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || value == "auto" {
		return nil, nil, ""
	}
	if width, height, ok := strings.Cut(value, "x"); ok {
		w, wErr := strconv.Atoi(strings.TrimSpace(width))
		h, hErr := strconv.Atoi(strings.TrimSpace(height))
		if wErr == nil && hErr == nil && w > 0 && h > 0 {
			return &w, &h, ""
		}
	}
	if looksLikeRatio(value) {
		return nil, nil, value
	}
	return nil, nil, ""
}

func ratioFromResolution(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, ratio := range []string{"21:9", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "1:1"} {
		if strings.Contains(value, ratio) {
			return ratio
		}
	}
	switch {
	case strings.Contains(value, "竖"):
		return "9:16"
	case strings.Contains(value, "横"):
		return "16:9"
	case strings.Contains(value, "1:1"), strings.Contains(value, "1*1"):
		return "1:1"
	default:
		return ""
	}
}

func looksLikeRatio(value string) bool {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return false
	}
	left, leftErr := strconv.Atoi(strings.TrimSpace(parts[0]))
	right, rightErr := strconv.Atoi(strings.TrimSpace(parts[1]))
	return leftErr == nil && rightErr == nil && left > 0 && right > 0
}

func outputsByKind(outputs []ComfyOutput, kind Capability) []ComfyOutput {
	result := make([]ComfyOutput, 0, len(outputs))
	for _, output := range outputs {
		if output.Kind == kind {
			result = append(result, output)
		}
	}
	return result
}

func compatStatus(status string) string {
	switch status {
	case "processing":
		return "processing"
	case "succeeded":
		return "succeeded"
	case "failed":
		return "failed"
	case "cancelled":
		return "cancelled"
	default:
		return "pending"
	}
}

func anyString(value any) string {
	switch item := value.(type) {
	case string:
		return item
	case json.Number:
		return item.String()
	default:
		return ""
	}
}

func anyFloat(value any) float64 {
	switch item := value.(type) {
	case json.Number:
		number, _ := item.Float64()
		return number
	case float64:
		return item
	case int:
		return float64(item)
	case string:
		number, _ := strconv.ParseFloat(strings.TrimSpace(item), 64)
		return number
	default:
		return 0
	}
}

func writeAutoDLError(w http.ResponseWriter, reason string, message string) {
	writeJSONResponse(w, http.StatusOK, map[string]any{
		"code": runningHubCodeFailed, "msg": message, "reason": reason,
	})
}
