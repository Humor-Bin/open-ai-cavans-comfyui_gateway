package comfygateway

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	runningHubCodeSuccess    = 0
	runningHubCodeRunning    = 804
	runningHubCodeFailed     = 805
	runningHubCodeQueueAhead = 813
	maxNativeRequestBytes    = 256 << 20
)

type ServerOptions struct {
	Registry      *Registry
	Comfy         *ComfyClient
	ComfyBaseURL  string
	WorkflowDirs  []string
	ClientID      string
	HTTPClient    *http.Client
	APIToken      string
	ViewSecret    string
	PublicBaseURL string
	ViewTTL       time.Duration
	AllowedIPs    []string
}

type Server struct {
	registry        *Registry
	comfy           *ComfyClient
	comfyBaseURL    string
	workflowDirs    []string
	clientID        string
	httpClient      *http.Client
	tasks           *taskStore
	progressOnce    sync.Once
	apiToken        string
	viewSecret      string
	publicBaseURL   string
	viewTTL         time.Duration
	allowedPrefixes []netip.Prefix
}

type RunningHubNodeInfo struct {
	NodeID     string `json:"nodeId"`
	FieldName  string `json:"fieldName"`
	FieldValue string `json:"fieldValue"`
}

type RunningHubCreateRequest struct {
	APIKey       string               `json:"apiKey"`
	WorkflowID   string               `json:"workflowId"`
	NodeInfoList []RunningHubNodeInfo `json:"nodeInfoList"`
	ClientID     string               `json:"clientId"`
	ClientsID    string               `json:"client_id"`
}

type storedTask struct {
	ID           string
	WorkflowID   string
	Digest       string
	Status       string
	Stage        string
	Progress     int
	ProgressText string
	NodeID       string
	QueueAhead   int
	Position     int
	Outputs      []ComfyOutput
	Error        string
	Recovered    bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type taskStore struct {
	mu    sync.RWMutex
	tasks map[string]*storedTask
}

func NewServer(options ServerOptions) (*Server, error) {
	if options.Registry == nil {
		return nil, errors.New("工作流注册表不能为空")
	}
	if options.Comfy == nil {
		return nil, errors.New("ComfyUI 客户端不能为空")
	}
	client := options.HTTPClient
	if client == nil {
		client = options.Comfy.HTTPClient()
	}
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	viewTTL := options.ViewTTL
	if viewTTL <= 0 {
		viewTTL = 30 * time.Minute
	}
	allowedPrefixes, err := parseAllowedClientIPs(options.AllowedIPs)
	if err != nil {
		return nil, err
	}
	return &Server{
		registry:        options.Registry,
		comfy:           options.Comfy,
		comfyBaseURL:    strings.TrimRight(strings.TrimSpace(options.ComfyBaseURL), "/"),
		workflowDirs:    append([]string(nil), options.WorkflowDirs...),
		clientID:        strings.TrimSpace(options.ClientID),
		httpClient:      client,
		tasks:           &taskStore{tasks: make(map[string]*storedTask)},
		apiToken:        strings.TrimSpace(options.APIToken),
		viewSecret:      strings.TrimSpace(options.ViewSecret),
		publicBaseURL:   strings.TrimRight(strings.TrimSpace(options.PublicBaseURL), "/"),
		viewTTL:         viewTTL,
		allowedPrefixes: allowedPrefixes,
	}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	protected := func(handler http.HandlerFunc) http.HandlerFunc {
		return s.requireClientIP(s.requireBearer(handler))
	}
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/", protected(s.handleRoot))
	mux.HandleFunc("/api/openapi/getJsonApiFormat", s.requireClientIP(s.handleGetJSONAPIFormat))
	mux.HandleFunc("/task/openapi/upload", s.requireClientIP(s.handleUpload))
	mux.HandleFunc("/task/openapi/create", s.requireClientIP(s.handleCreate))
	mux.HandleFunc("/task/openapi/outputs", s.requireClientIP(s.handleOutputs))
	mux.HandleFunc("/view", s.requireClientIP(s.handleView))
	mux.HandleFunc("/models", protected(s.handleModels))
	mux.HandleFunc("/v1/models", protected(s.handleModels))
	mux.HandleFunc("/v1/tasks", protected(s.handleNativeTasks))
	mux.HandleFunc("/v1/tasks/", protected(s.handleNativeTask))
	mux.HandleFunc("/v1/queue", protected(s.handleNativeQueue))
	mux.HandleFunc("/v1/catalog", protected(s.handleCatalog))
	mux.HandleFunc("/v1/events", protected(s.handleNativeEvents))
	mux.HandleFunc("/v1/images/generations", protected(s.handleOpenAIImageGenerations))
	mux.HandleFunc("/v1/images/edits", protected(s.handleOpenAIImageEdits))
	mux.HandleFunc("/v1/audio/tasks", protected(s.handleAudioTasks))
	mux.HandleFunc("/v1/audio/tasks/", protected(s.handleAudioTask))
	mux.HandleFunc("/v1/audio/music/tasks", protected(s.handleMusicTasks))
	mux.HandleFunc("/v1/audio/music/tasks/", protected(s.handleMusicTask))
	mux.HandleFunc("/api/v1/comfyui/comfyui_workflow/", protected(s.handleAutoDLCompat))
	return mux
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	includeCandidates := r.URL.Query().Get("include_candidates") == "1"
	data := make([]map[string]any, 0)
	for _, workflow := range s.registry.List() {
		if !includeCandidates && workflow.CatalogStatus != CatalogStatusProduction {
			continue
		}
		protocol := workflow.Protocol
		if protocol == "" {
			protocol = defaultWorkflowProtocol(workflow.Capability)
		}
		item := map[string]any{
			"id":                       workflow.ID,
			"object":                   "model",
			"created":                  0,
			"owned_by":                 "local-comfyui",
			"capability":               workflow.Capability,
			"model_type":               workflow.Capability,
			"catalog_status":           workflow.CatalogStatus,
			"protocol":                 protocol,
			"supported_endpoint_types": []string{protocol},
		}
		if loaded, err := s.registry.Get(workflow.ID); err == nil {
			for key, value := range workflowCatalogDefaults(loaded) {
				item[key] = value
			}
		}
		data = append(data, item)
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"object": "list", "data": data})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeRunningHubError(w, "method_not_allowed", "仅支持 GET")
		return
	}
	writeRunningHubSuccess(w, map[string]any{
		"comfyBaseUrl": s.comfyBaseURL,
		"workflowDirs": s.workflowDirs,
	})
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeRunningHubError(w, "method_not_allowed", "仅支持 GET")
		return
	}
	workflows := make([]map[string]any, 0)
	for _, workflow := range s.registry.List() {
		workflows = append(workflows, map[string]any{
			"workflowId": workflow.ID,
			"file":       workflow.File,
			"title":      workflow.Title,
			"size":       workflow.Size,
			"capability": workflow.Capability,
			"format":     "api",
		})
	}
	writeRunningHubSuccess(w, map[string]any{
		"service":      "YingceComfyGateway",
		"comfyBaseUrl": s.comfyBaseURL,
		"workflowDirs": s.workflowDirs,
		"workflows":    workflows,
	})
}

func (s *Server) handleGetJSONAPIFormat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRunningHubError(w, "method_not_allowed", "仅支持 POST")
		return
	}
	var request struct {
		APIKey     string `json:"apiKey"`
		WorkflowID string `json:"workflowId"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		writeRunningHubError(w, "invalid_request", err.Error())
		return
	}
	if !s.authorizedToken(request.APIKey) {
		writeRunningHubError(w, "unauthorized", "API Key 无效")
		return
	}
	workflow, err := s.registry.Get(request.WorkflowID)
	if err != nil {
		writeRunningHubError(w, "workflow_not_found", err.Error())
		return
	}
	writeRunningHubSuccess(w, map[string]any{
		"workflowId": workflow.ID,
		"prompt":     workflow.Graph,
		"bridge": map[string]any{
			"format": "api",
			"path":   workflow.Path,
			"digest": workflow.Digest,
		},
	})
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRunningHubError(w, "method_not_allowed", "仅支持 POST")
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeRunningHubError(w, "invalid_upload", "上传必须使用 multipart/form-data")
		return
	}
	if !s.authorizedToken(r.FormValue("apiKey")) {
		writeRunningHubError(w, "unauthorized", "API Key 无效")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeRunningHubError(w, "invalid_upload", "上传缺少 file")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		writeRunningHubError(w, "invalid_upload", err.Error())
		return
	}
	name, err := s.comfy.Upload(r.Context(), header.Filename, header.Header.Get("Content-Type"), data)
	if err != nil {
		writeRunningHubError(w, "comfy_upload_failed", err.Error())
		return
	}
	writeRunningHubSuccess(w, map[string]any{"fileName": name})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRunningHubError(w, "method_not_allowed", "仅支持 POST")
		return
	}
	var request RunningHubCreateRequest
	if err := decodeJSONBody(r, &request); err != nil {
		writeRunningHubError(w, "invalid_request", err.Error())
		return
	}
	if !s.authorizedToken(request.APIKey) {
		writeRunningHubError(w, "unauthorized", "API Key 无效")
		return
	}
	workflow, err := s.registry.Get(request.WorkflowID)
	if err != nil {
		writeRunningHubError(w, "workflow_not_found", err.Error())
		return
	}
	graph, err := ApplyNodeInfoList(workflow, request.NodeInfoList)
	if err != nil {
		writeRunningHubError(w, "invalid_node_info", err.Error())
		return
	}
	clientID := firstNonEmpty(request.ClientID, request.ClientsID, s.clientID)
	taskID, err := s.comfy.Submit(r.Context(), graph, clientID)
	if err != nil {
		writeRunningHubError(w, "comfy_submit_failed", err.Error())
		return
	}
	now := time.Now()
	s.tasks.Add(&storedTask{
		ID:         taskID,
		WorkflowID: workflow.ID,
		Digest:     workflow.Digest,
		Status:     "queued",
		Stage:      "已提交 ComfyUI",
		CreatedAt:  now,
		UpdatedAt:  now,
	})
	writeRunningHubSuccess(w, map[string]any{"taskId": taskID})
}

func (s *Server) handleOutputs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRunningHubError(w, "method_not_allowed", "仅支持 POST")
		return
	}
	var request struct {
		APIKey string `json:"apiKey"`
		TaskID string `json:"taskId"`
	}
	if err := decodeJSONBody(r, &request); err != nil {
		writeRunningHubError(w, "invalid_request", err.Error())
		return
	}
	if !s.authorizedToken(request.APIKey) {
		writeRunningHubError(w, "unauthorized", "API Key 无效")
		return
	}
	task, err := s.taskOrRecover(r.Context(), request.TaskID)
	if err != nil {
		writeRunningHubError(w, "task_not_found", "taskId 不存在")
		return
	}
	updated, err := s.refreshTask(r.Context(), task)
	if err != nil {
		writeRunningHubError(w, "comfy_poll_failed", err.Error())
		return
	}
	switch updated.Status {
	case "succeeded":
		results := make([]map[string]any, 0, len(updated.Outputs))
		for _, output := range updated.Outputs {
			results = append(results, map[string]any{
				"url":      s.signedViewPath(output),
				"mimeType": output.MIMEType,
				"fileType": string(output.Kind),
				"nodeId":   output.NodeID,
			})
		}
		writeRunningHubSuccess(w, map[string]any{"status": "succeeded", "results": results})
	case "failed":
		writeRunningHubError(w, "task_failed", firstNonEmpty(updated.Error, "ComfyUI 任务失败"))
	case "processing":
		writeRunningHubCode(w, runningHubCodeRunning, "任务处理中", map[string]any{"status": "processing"})
	default:
		writeRunningHubCode(w, runningHubCodeQueueAhead, "任务排队中", map[string]any{"status": "queued"})
	}
}

func (s *Server) handleView(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	query := cloneValues(r.URL.Query())
	if !s.validViewSignature(query) {
		writeNativeError(w, http.StatusUnauthorized, "invalid_view_signature", "结果地址无效或已过期")
		return
	}
	query.Del("exp")
	query.Del("sig")
	target := s.comfyBaseURL + "/view?" + query.Encode()
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	s.comfy.DecorateRequest(request)
	response, err := s.httpClient.Do(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	for key, values := range response.Header {
		if strings.EqualFold(key, "Content-Length") {
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

func (s *Server) handleNativeTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if err := s.syncQueueState(r.Context()); err != nil {
			writeNativeError(w, http.StatusBadGateway, "comfy_queue_failed", err.Error())
			return
		}
		for _, task := range s.tasks.List() {
			if task.Status == "queued" || task.Status == "processing" {
				_, _ = s.refreshTask(r.Context(), task)
			}
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{"tasks": s.taskPayloads(false)})
		return
	}
	if r.Method != http.MethodPost {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST")
		return
	}
	var request NativeCreateRequest
	if err := decodeJSONBody(r, &request); err != nil {
		writeNativeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	task, err := s.createNativeTask(r.Context(), request)
	if err != nil {
		writeNativeCreateError(w, err)
		return
	}
	writeJSONResponse(w, http.StatusAccepted, map[string]any{"taskId": task.ID, "status": "queued"})
}

func writeNativeCreateError(w http.ResponseWriter, err error) {
	message := err.Error()
	switch {
	case strings.Contains(message, "工作流") && strings.Contains(message, "不存在"):
		writeNativeError(w, http.StatusNotFound, "workflow_not_found", message)
	case strings.Contains(message, "工作流能力为"):
		writeNativeError(w, http.StatusBadRequest, "capability_mismatch", message)
	case strings.Contains(message, "不支持操作"):
		writeNativeError(w, http.StatusBadRequest, "operation_not_supported", message)
	default:
		writeNativeError(w, http.StatusBadRequest, "task_create_failed", message)
	}
}

func (s *Server) createNativeTask(ctx context.Context, request NativeCreateRequest) (*storedTask, error) {
	workflow, err := s.registry.Get(request.WorkflowID)
	if err != nil {
		return nil, err
	}
	if request.Capability != "" && request.Capability != workflow.Capability {
		return nil, fmt.Errorf("工作流能力为 %s，请求为 %s", workflow.Capability, request.Capability)
	}
	if request.Operation != "" && !workflowSupportsOperation(workflow, request.Operation) {
		return nil, fmt.Errorf("工作流 %s 不支持操作 %s", workflow.ID, request.Operation)
	}
	images, err := s.uploadNativeMedia(ctx, request.Images, "image")
	if err != nil {
		return nil, err
	}
	videos, err := s.uploadNativeMedia(ctx, request.Videos, "video")
	if err != nil {
		return nil, err
	}
	audios, err := s.uploadNativeMedia(ctx, request.Audios, "audio")
	if err != nil {
		return nil, err
	}
	var mask *MediaValue
	if request.Mask != nil {
		uploaded, err := s.uploadNativeMedia(ctx, []NativeMedia{*request.Mask}, "mask")
		if err != nil {
			return nil, err
		}
		mask = &uploaded[0]
	}
	graph, err := Bind(workflow, BindValues{
		Prompt:           request.Prompt,
		Images:           images,
		Videos:           videos,
		Audios:           audios,
		Mask:             mask,
		Width:            request.Width,
		Height:           request.Height,
		Count:            request.Count,
		Duration:         request.Duration,
		FPS:              request.FPS,
		Seed:             request.Seed,
		AspectRatio:      request.AspectRatio,
		Resolution:       request.Resolution,
		Instructions:     request.Instructions,
		Lyrics:           request.Lyrics,
		Tags:             request.Tags,
		VoiceDescription: request.VoiceDescription,
		BPM:              request.BPM,
		KeyScale:         request.KeyScale,
		Language:         request.Language,
		Speed:            request.Speed,
		Emotion:          request.Emotion,
	})
	if err != nil {
		return nil, err
	}
	taskID, err := s.comfy.Submit(ctx, graph, firstNonEmpty(request.ClientID, s.clientID))
	if err != nil {
		return nil, err
	}
	now := time.Now()
	task := &storedTask{
		ID:         taskID,
		WorkflowID: workflow.ID,
		Digest:     workflow.Digest,
		Status:     "queued",
		Stage:      "已提交 ComfyUI",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.tasks.Add(task)
	return s.tasks.Get(taskID), nil
}

func (s *Server) handleNativeQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET")
		return
	}
	if err := s.syncQueueState(r.Context()); err != nil {
		writeNativeError(w, http.StatusBadGateway, "comfy_queue_failed", err.Error())
		return
	}
	running := []map[string]any{}
	pending := []map[string]any{}
	for _, task := range s.tasks.List() {
		switch task.Status {
		case "processing":
			running = append(running, s.nativeTaskPayload(task))
		case "queued":
			pending = append(pending, s.nativeTaskPayload(task))
		}
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{"running": running, "pending": pending})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET")
		return
	}
	objectInfo, err := s.comfy.ObjectInfo(r.Context())
	preflightError := ""
	if err != nil {
		preflightError = err.Error()
	}
	workflows := make([]map[string]any, 0)
	for _, info := range s.registry.List() {
		workflow, getErr := s.registry.Get(info.ID)
		if getErr != nil {
			continue
		}
		nodeClasses := workflowNodeClasses(workflow.Graph)
		missing := []string{}
		if preflightError == "" {
			for _, classType := range nodeClasses {
				if _, exists := objectInfo[classType]; !exists {
					missing = append(missing, classType)
				}
			}
		}
		modelFiles, missingModels := workflowModelBindings(workflow.Graph, objectInfo)
		protocol := strings.TrimSpace(info.Protocol)
		if protocol == "" {
			protocol = defaultWorkflowProtocol(info.Capability)
		}
		parameters := make([]map[string]any, 0, len(workflow.Fields))
		for _, field := range workflow.Fields {
			parameters = append(parameters, map[string]any{
				"id": field.ID, "source": field.Source, "name": field.Name, "type": field.Type,
				"required": field.Required, "default": field.Default, "options": field.Options,
				"role": field.Role, "order": field.Order, "min": field.Min, "max": field.Max, "step": field.Step,
			})
		}
		workflows = append(workflows, map[string]any{
			"id": info.ID, "title": info.Title, "capability": info.Capability,
			"protocol":   protocol,
			"operations": workflow.Operations, "pool": workflow.Pool, "digest": workflow.Digest,
			"nodeClasses": nodeClasses, "missingNodeClasses": missing,
			"modelFiles": modelFiles, "missingModels": missingModels,
			"compatible": preflightError == "" && len(missing) == 0 && len(missingModels) == 0,
			"parameters": parameters,
		})
	}
	writeJSONResponse(w, http.StatusOK, map[string]any{
		"comfyBaseUrl": s.comfyBaseURL, "preflightError": preflightError, "workflows": workflows,
	})
}

func (s *Server) handleNativeEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeNativeError(w, http.StatusInternalServerError, "stream_unsupported", "当前 HTTP 服务不支持事件流")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	sendSnapshot := func() error {
		if err := s.syncQueueState(r.Context()); err != nil {
			return err
		}
		for _, task := range s.tasks.List() {
			if task.Status == "queued" || task.Status == "processing" {
				if _, err := s.refreshTask(r.Context(), task); err != nil {
					return err
				}
			}
		}
		payload, err := json.Marshal(map[string]any{
			"generatedAt": time.Now().UTC().Format(time.RFC3339Nano),
			"tasks":       s.taskPayloads(false),
		})
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "id: %d\nevent: snapshot\ndata: %s\n\n", time.Now().UnixMilli(), payload); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	if r.URL.Query().Get("once") == "1" {
		if err := sendSnapshot(); err != nil {
			writeNativeError(w, http.StatusBadGateway, "comfy_queue_failed", err.Error())
		}
		return
	}
	if err := sendSnapshot(); err != nil {
		writeNativeError(w, http.StatusBadGateway, "comfy_queue_failed", err.Error())
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if err := sendSnapshot(); err != nil {
				payload, _ := json.Marshal(map[string]any{"message": err.Error()})
				_, _ = fmt.Fprintf(w, "event: error\ndata: %s\n\n", payload)
				flusher.Flush()
				return
			}
		}
	}
}

func (s *Server) handleNativeTask(w http.ResponseWriter, r *http.Request) {
	taskID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/v1/tasks/"))
	if taskID == "" {
		writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
		return
	}
	task := s.tasks.Get(taskID)
	if task == nil {
		if r.Method != http.MethodGet {
			writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
			return
		}
		recovered, err := s.taskOrRecover(r.Context(), taskID)
		if err != nil {
			writeNativeError(w, http.StatusNotFound, "task_not_found", "任务不存在")
			return
		}
		task = recovered
	}
	switch r.Method {
	case http.MethodGet:
		updated, err := s.refreshTask(r.Context(), task)
		if err != nil {
			writeNativeError(w, http.StatusBadGateway, "comfy_poll_failed", err.Error())
			return
		}
		writeJSONResponse(w, http.StatusOK, s.nativeTaskPayload(updated))
	case http.MethodDelete:
		if task.Recovered {
			writeNativeError(w, http.StatusConflict, "task_owner_unknown", "Gateway 重启前提交的任务无法确认所有者，不能取消")
			return
		}
		cancelled, err := s.comfy.Cancel(r.Context(), task.ID)
		if err != nil {
			writeNativeError(w, http.StatusBadGateway, "comfy_cancel_failed", err.Error())
			return
		}
		if cancelled {
			s.tasks.Update(task.ID, "cancelled", nil, "")
			task = s.tasks.Get(task.ID)
		}
		writeJSONResponse(w, http.StatusOK, s.nativeTaskPayload(task))
	default:
		writeNativeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET 或 DELETE")
	}
}

func workflowSupportsOperation(workflow *Workflow, operation string) bool {
	operation = strings.TrimSpace(operation)
	if len(workflow.Operations) == 0 {
		return true
	}
	for _, candidate := range workflow.Operations {
		if candidate == operation {
			return true
		}
	}
	return false
}

func (s *Server) taskOrRecover(ctx context.Context, taskID string) (*storedTask, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, errors.New("taskId 不能为空")
	}
	if task := s.tasks.Get(taskID); task != nil {
		return task, nil
	}
	history, found, err := s.comfy.History(ctx, taskID)
	if err != nil {
		return nil, err
	}
	status := ""
	if found {
		switch {
		case history.Status == "error" || (history.Completed && len(history.Outputs) == 0):
			status = "failed"
		case history.Completed:
			status = "succeeded"
		default:
			status = "processing"
		}
	} else {
		queue, err := s.comfy.Queue(ctx)
		if err != nil {
			return nil, err
		}
		switch {
		case containsString(queue.Running, taskID):
			status = "processing"
		case containsString(queue.Pending, taskID):
			status = "queued"
		default:
			return nil, errors.New("ComfyUI 中找不到该任务")
		}
	}
	now := time.Now()
	task := &storedTask{
		ID:         taskID,
		WorkflowID: "recovered",
		Status:     status,
		Stage:      "已从 ComfyUI 恢复",
		Outputs:    history.Outputs,
		Recovered:  true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if status == "failed" {
		task.Error = "ComfyUI 报告任务失败或完成但没有输出"
	}
	s.tasks.Add(task)
	return s.tasks.Get(taskID), nil
}

func (s *Server) uploadNativeMedia(ctx context.Context, media []NativeMedia, defaultKind string) ([]MediaValue, error) {
	result := make([]MediaValue, 0, len(media))
	for index, item := range media {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			var err error
			switch {
			case strings.TrimSpace(item.URL) != "":
				name, err = s.uploadNativeURL(ctx, item.URL, item.MIMEType, defaultKind, index)
			case strings.TrimSpace(item.DataURL) != "":
				name, err = s.uploadNativeDataURL(ctx, item.DataURL, item.MIMEType, defaultKind, index)
			default:
				return nil, fmt.Errorf("第 %d 个%s缺少 name、url 或 dataUrl", index+1, defaultKind)
			}
			if err != nil {
				return nil, err
			}
		}
		result = append(result, MediaValue{Name: name, Role: item.Role, Order: item.Order})
	}
	return result, nil
}

func (s *Server) uploadNativeDataURL(ctx context.Context, rawDataURL string, declaredMIME string, defaultKind string, index int) (string, error) {
	comma := strings.Index(rawDataURL, ",")
	if comma < 0 || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawDataURL)), "data:") {
		return "", errors.New("媒体 dataUrl 格式无效")
	}
	metadata := strings.TrimSpace(rawDataURL[5:comma])
	encoded := rawDataURL[comma+1:]
	parts := strings.Split(metadata, ";")
	mimeType := strings.TrimSpace(parts[0])
	isBase64 := false
	for _, part := range parts[1:] {
		if strings.EqualFold(strings.TrimSpace(part), "base64") {
			isBase64 = true
			break
		}
	}
	var data []byte
	var err error
	if isBase64 {
		data, err = base64.StdEncoding.DecodeString(encoded)
	} else {
		var decoded string
		decoded, err = url.QueryUnescape(encoded)
		data = []byte(decoded)
	}
	if err != nil {
		return "", fmt.Errorf("解码媒体 dataUrl 失败: %w", err)
	}
	if strings.TrimSpace(declaredMIME) != "" {
		mimeType = strings.TrimSpace(strings.Split(declaredMIME, ";")[0])
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	extension := ".bin"
	if values, err := mime.ExtensionsByType(mimeType); err == nil && len(values) > 0 {
		extension = values[0]
	}
	return s.comfy.Upload(ctx, fmt.Sprintf("%s-%d%s", defaultKind, index+1, extension), mimeType, data)
}

func (s *Server) uploadNativeURL(ctx context.Context, rawURL string, declaredMIME string, defaultKind string, index int) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("媒体 URL 无效: %s", rawURL)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return "", err
	}
	response, err := s.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("下载%s素材失败: %w", defaultKind, err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("下载%s素材失败: HTTP %d", defaultKind, response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 64<<20))
	if err != nil {
		return "", fmt.Errorf("读取%s素材失败: %w", defaultKind, err)
	}
	filename := path.Base(parsed.Path)
	if filename == "." || filename == "/" || filename == "" {
		filename = fmt.Sprintf("%s-%d.bin", defaultKind, index+1)
	}
	mimeType := strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0])
	if strings.TrimSpace(declaredMIME) != "" {
		mimeType = strings.TrimSpace(strings.Split(declaredMIME, ";")[0])
	}
	if mimeType == "" {
		mimeType = mime.TypeByExtension(path.Ext(filename))
	}
	return s.comfy.Upload(ctx, filename, mimeType, data)
}

func (s *Server) refreshTask(ctx context.Context, task *storedTask) (*storedTask, error) {
	if task != nil && task.Status == "cancelled" {
		return task, nil
	}
	history, found, err := s.comfy.History(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	if found {
		switch {
		case history.Status == "error":
			s.tasks.UpdateState(task.ID, "failed", nil, "ComfyUI 报告任务失败", 0, 0, "生成失败")
		case history.Completed && len(history.Outputs) == 0:
			s.tasks.UpdateState(task.ID, "failed", nil, "ComfyUI 任务完成但没有输出", 0, 0, "生成失败")
		case history.Completed:
			s.tasks.UpdateState(task.ID, "succeeded", history.Outputs, "", 0, 0, "结果已就绪")
		default:
			s.tasks.UpdateState(task.ID, "processing", nil, "", 0, 1, "正在生成")
		}
		return s.tasks.Get(task.ID), nil
	}
	queue, err := s.comfy.Queue(ctx)
	if err != nil {
		return nil, err
	}
	switch {
	case containsString(queue.Running, task.ID):
		position := indexOfString(queue.Running, task.ID) + 1
		s.tasks.UpdateState(task.ID, "processing", nil, "", 0, position, "正在生成")
	case containsString(queue.Pending, task.ID):
		position := len(queue.Running) + indexOfString(queue.Pending, task.ID) + 1
		queueAhead := position - 1
		s.tasks.UpdateState(task.ID, "queued", nil, "", queueAhead, position, fmt.Sprintf("排队中 · 前面 %d 项", queueAhead))
	case time.Since(task.CreatedAt) > 30*time.Second:
		// A prompt can disappear when ComfyUI restarts or its queue is cleared.
		// Do not leave the platform polling a task that no longer exists upstream.
		s.tasks.UpdateState(task.ID, "failed", nil, "ComfyUI history 和 queue 中均找不到该任务，实例可能已重启或队列被清理", 0, 0, "上游任务已丢失")
	}
	return s.tasks.Get(task.ID), nil
}

func (s *Server) syncQueueState(ctx context.Context) error {
	queue, err := s.comfy.Queue(ctx)
	if err != nil {
		return err
	}
	for index, taskID := range queue.Running {
		s.ensureRecoveredTask(taskID, "processing", index+1, 0, "正在生成")
		s.tasks.UpdateState(taskID, "processing", nil, "", 0, index+1, "正在生成")
	}
	for index, taskID := range queue.Pending {
		position := len(queue.Running) + index + 1
		queueAhead := position - 1
		s.ensureRecoveredTask(taskID, "queued", position, queueAhead, fmt.Sprintf("排队中 · 前面 %d 项", queueAhead))
		s.tasks.UpdateState(taskID, "queued", nil, "", queueAhead, position, fmt.Sprintf("排队中 · 前面 %d 项", queueAhead))
	}
	return nil
}

func (s *Server) ensureRecoveredTask(taskID, status string, position, queueAhead int, stage string) {
	if s.tasks.Get(taskID) != nil {
		return
	}
	now := time.Now()
	s.tasks.Add(&storedTask{
		ID: taskID, WorkflowID: "external", Status: status, Stage: stage,
		QueueAhead: queueAhead, Position: position, Recovered: true, CreatedAt: now, UpdatedAt: now,
	})
}

func (s *Server) taskPayloads(activeOnly bool) []map[string]any {
	tasks := s.tasks.List()
	result := make([]map[string]any, 0, len(tasks))
	for _, task := range tasks {
		if activeOnly && task.Status != "queued" && task.Status != "processing" {
			continue
		}
		result = append(result, s.nativeTaskPayload(task))
	}
	return result
}

func (s *Server) nativeTaskPayload(task *storedTask) map[string]any {
	if task == nil {
		return map[string]any{"status": "failed", "error": "任务状态丢失"}
	}
	outputs := make([]map[string]any, 0, len(task.Outputs))
	for _, output := range task.Outputs {
		url := s.signedViewPath(output)
		if s.publicBaseURL != "" {
			url = s.publicBaseURL + url
		}
		outputs = append(outputs, map[string]any{
			"kind":     output.Kind,
			"url":      url,
			"mimeType": output.MIMEType,
			"nodeId":   output.NodeID,
		})
	}
	payload := map[string]any{
		"taskId":       task.ID,
		"workflowId":   task.WorkflowID,
		"status":       task.Status,
		"stage":        task.Stage,
		"progress":     task.Progress,
		"progressText": task.ProgressText,
		"nodeId":       task.NodeID,
		"queueAhead":   task.QueueAhead,
		"position":     task.Position,
		"createdAt":    task.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updatedAt":    task.UpdatedAt.UTC().Format(time.RFC3339Nano),
		"outputs":      outputs,
	}
	if task.Error != "" {
		payload["error"] = task.Error
	}
	return payload
}

func ApplyNodeInfoList(workflow *Workflow, list []RunningHubNodeInfo) (map[string]any, error) {
	if workflow == nil {
		return nil, errors.New("工作流不能为空")
	}
	graph := cloneMap(workflow.Graph)
	for _, item := range list {
		_, inputs, err := graphNodeInputs(graph, item.NodeID, item.FieldName)
		if err != nil {
			return nil, err
		}
		value, err := coerceValue(item.FieldValue, inputs[item.FieldName])
		if err != nil {
			return nil, fmt.Errorf("节点输入 %s.%s: %w", item.NodeID, item.FieldName, err)
		}
		inputs[item.FieldName] = value
	}
	return graph, nil
}

func (s *taskStore) Add(task *storedTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *task
	s.tasks[task.ID] = &copy
}

func (s *taskStore) Get(id string) *storedTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task := s.tasks[id]
	if task == nil {
		return nil
	}
	copy := *task
	copy.Outputs = append([]ComfyOutput(nil), task.Outputs...)
	return &copy
}

func (s *taskStore) Update(id string, status string, outputs []ComfyOutput, message string) {
	s.UpdateState(id, status, outputs, message, -1, -1, "")
}

func (s *taskStore) UpdateState(id string, status string, outputs []ComfyOutput, message string, queueAhead int, position int, stage string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	if task == nil {
		return
	}
	task.Status = status
	task.Outputs = append([]ComfyOutput(nil), outputs...)
	task.Error = message
	if queueAhead >= 0 {
		task.QueueAhead = queueAhead
	}
	if position >= 0 {
		task.Position = position
	}
	if stage != "" {
		task.Stage = stage
	}
	task.UpdatedAt = time.Now()
}

func (s *taskStore) UpdateProgress(id string, progress int, text string, nodeID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	if task == nil {
		return
	}
	task.Progress = max(0, min(100, progress))
	task.ProgressText = text
	task.NodeID = nodeID
	task.UpdatedAt = time.Now()
}

func (s *taskStore) List() []*storedTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*storedTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		copy := *task
		copy.Outputs = append([]ComfyOutput(nil), task.Outputs...)
		result = append(result, &copy)
	}
	sort.Slice(result, func(left, right int) bool {
		if result[left].CreatedAt.Equal(result[right].CreatedAt) {
			return result[left].ID < result[right].ID
		}
		return result[left].CreatedAt.Before(result[right].CreatedAt)
	})
	return result
}

func indexOfString(values []string, target string) int {
	for index, value := range values {
		if value == target {
			return index
		}
	}
	return 0
}

func workflowNodeClasses(graph map[string]any) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, rawNode := range graph {
		node, _ := rawNode.(map[string]any)
		classType := strings.TrimSpace(fmt.Sprint(node["class_type"]))
		if classType == "" || seen[classType] {
			continue
		}
		seen[classType] = true
		result = append(result, classType)
	}
	sort.Strings(result)
	return result
}

func workflowModelBindings(graph map[string]any, objectInfo map[string]any) ([]map[string]any, []map[string]any) {
	files := []map[string]any{}
	missing := []map[string]any{}
	for nodeID, rawNode := range graph {
		node, _ := rawNode.(map[string]any)
		classType := strings.TrimSpace(fmt.Sprint(node["class_type"]))
		inputs, _ := node["inputs"].(map[string]any)
		info, _ := objectInfo[classType].(map[string]any)
		inputInfo, _ := info["input"].(map[string]any)
		required, _ := inputInfo["required"].(map[string]any)
		optional, _ := inputInfo["optional"].(map[string]any)
		for inputName, rawValue := range inputs {
			value := strings.TrimSpace(fmt.Sprint(rawValue))
			if !isWorkflowModelFileInput(inputName, value) {
				continue
			}
			item := map[string]any{"nodeId": nodeID, "classType": classType, "input": inputName, "value": value}
			files = append(files, item)
			options, declared := objectInfoInputOptions(required, inputName)
			if !declared {
				options, declared = objectInfoInputOptions(optional, inputName)
			}
			if declared && len(options) > 0 && !containsAnyString(options, value) {
				reason := item
				reason["reason"] = "ComfyUI 模型枚举中不存在该文件"
				missing = append(missing, reason)
			}
		}
	}
	sort.Slice(files, func(left, right int) bool {
		if files[left]["nodeId"] == files[right]["nodeId"] {
			return fmt.Sprint(files[left]["input"]) < fmt.Sprint(files[right]["input"])
		}
		return fmt.Sprint(files[left]["nodeId"]) < fmt.Sprint(files[right]["nodeId"])
	})
	sort.Slice(missing, func(left, right int) bool {
		return fmt.Sprint(missing[left]["value"]) < fmt.Sprint(missing[right]["value"])
	})
	return files, missing
}

func isWorkflowModelFileInput(name, value string) bool {
	if value == "" {
		return false
	}
	lowerName := strings.ToLower(strings.TrimSpace(name))
	lowerValue := strings.ToLower(value)
	fileLike := strings.HasSuffix(lowerValue, ".safetensors") || strings.HasSuffix(lowerValue, ".sft") ||
		strings.HasSuffix(lowerValue, ".gguf") || strings.HasSuffix(lowerValue, ".ckpt") || strings.HasSuffix(lowerValue, ".pt")
	if !fileLike {
		return false
	}
	return strings.Contains(lowerName, "name") || strings.Contains(lowerName, "model") || strings.Contains(lowerName, "lora")
}

func objectInfoInputOptions(inputs map[string]any, name string) ([]string, bool) {
	raw, exists := inputs[name]
	if !exists {
		return nil, false
	}
	spec, _ := raw.([]any)
	if len(spec) == 0 {
		return nil, true
	}
	var values []any
	switch first := spec[0].(type) {
	case []any:
		values = first
	case string:
		if strings.EqualFold(first, "COMBO") && len(spec) > 1 {
			if meta, ok := spec[1].(map[string]any); ok {
				values, _ = meta["options"].([]any)
			}
		}
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, fmt.Sprint(value))
	}
	return result, true
}

func containsAnyString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func workflowCatalogDefaults(workflow *Workflow) map[string]any {
	if workflow == nil {
		return nil
	}
	fields := map[FieldSource][]WorkflowField{}
	for _, field := range workflow.Fields {
		fields[field.Source] = append(fields[field.Source], field)
	}
	imageFields := fields[FieldSourceImage]
	minImages, maxImages := 0, len(imageFields)
	for _, field := range imageFields {
		if field.Required {
			minImages++
		}
	}
	videoFields := fields[FieldSourceVideo]
	minVideos, maxVideos := 0, len(videoFields)
	for _, field := range videoFields {
		if field.Required {
			minVideos++
		}
	}
	audioFields := fields[FieldSourceAudio]
	minAudios, maxAudios := 0, len(audioFields)
	for _, field := range audioFields {
		if field.Required {
			minAudios++
		}
	}
	defaults := map[string]any{}
	options := map[string]any{}
	if field := firstWorkflowField(fields[FieldSourceAspectRatio]); field != nil {
		defaults["aspect_ratio"] = workflowAspectRatioValue(workflowDefaultString(*field))
		options["aspect_ratio"] = workflowOptionObjects(field.Options)
	}
	if field := firstWorkflowField(fields[FieldSourceDuration]); field != nil {
		defaults["duration_seconds"] = workflowDefaultString(*field)
		options["duration_seconds"] = workflowNumericOptionObjects(*field)
	}
	if field := firstWorkflowField(fields[FieldSourceResolution]); field != nil {
		defaults["resolution"] = workflowResolutionLabel(workflowDefaultString(*field))
		options["resolution"] = workflowResolutionOptionObjects(*field)
	}
	if field := firstWorkflowField(fields[FieldSourceFPS]); field != nil {
		defaults["fps"] = workflowDefaultString(*field)
		options["fps"] = workflowNumericOptionObjects(*field)
	}
	title := strings.TrimSpace(workflow.Title)
	protocol := strings.TrimSpace(workflow.Protocol)
	if protocol == "" {
		protocol = defaultWorkflowProtocol(workflow.Capability)
	}
	return map[string]any{
		"name":               title,
		"display_name":       title,
		"protocol":           protocol,
		"operations":         workflow.Operations,
		"supports_images":    maxImages > 0,
		"min_images":         minImages,
		"max_images":         maxImages,
		"supports_videos":    maxVideos > 0,
		"min_videos":         minVideos,
		"max_videos":         maxVideos,
		"supports_audios":    maxAudios > 0,
		"min_audios":         minAudios,
		"max_audios":         maxAudios,
		"default_parameters": defaults,
		"options":            options,
	}
}

func workflowProtocol(capability Capability) string {
	return defaultWorkflowProtocol(capability)
}

func defaultWorkflowProtocol(capability Capability) string {
	switch capability {
	case CapabilityImage:
		return "openai-image"
	case CapabilityVideo:
		return "autodl-comfyui"
	case CapabilityAudio:
		return "async-audio"
	default:
		return ""
	}
}

func firstWorkflowField(fields []WorkflowField) *WorkflowField {
	if len(fields) == 0 {
		return nil
	}
	return &fields[0]
}

func workflowDefaultString(field WorkflowField) string {
	if field.Default == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(field.Default))
}

func workflowOptionObjects(values []string) []map[string]any {
	result := make([]map[string]any, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		ratio := value
		if cut := strings.Index(ratio, " ("); cut >= 0 {
			ratio = ratio[:cut]
		}
		result = append(result, map[string]any{"value": ratio, "label": ratio})
	}
	return result
}

func workflowAspectRatioValue(value string) string {
	value = strings.TrimSpace(value)
	if cut := strings.Index(value, " ("); cut >= 0 {
		return strings.TrimSpace(value[:cut])
	}
	return value
}

func workflowNumericOptionObjects(field WorkflowField) []map[string]any {
	if field.Min == nil || field.Max == nil || field.Step == nil || *field.Step <= 0 {
		return workflowOptionObjects(field.Options)
	}
	result := []map[string]any{}
	for value, steps := *field.Min, 0; value <= *field.Max+1e-9 && steps < 128; value, steps = value+*field.Step, steps+1 {
		text := strconv.FormatFloat(value, 'f', -1, 64)
		result = append(result, map[string]any{"value": text, "label": text})
	}
	return result
}

func workflowResolutionLabel(value string) string {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err == nil && parsed > 0 && parsed <= 0.5 {
		return "480p"
	}
	return value
}

func workflowResolutionOptionObjects(field WorkflowField) []map[string]any {
	values := field.Options
	if len(values) == 0 {
		values = []string{workflowDefaultString(field)}
	}
	result := make([]map[string]any, 0, len(values))
	for _, value := range values {
		value = workflowResolutionLabel(value)
		if value == "" {
			continue
		}
		result = append(result, map[string]any{"value": value, "label": strings.ToUpper(value)})
	}
	return result
}

func decodeJSONBody(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, maxNativeRequestBytes))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("请求 JSON 无效: %w", err)
	}
	return nil
}

func writeRunningHubSuccess(w http.ResponseWriter, data any) {
	writeRunningHubCode(w, runningHubCodeSuccess, "success", data)
}

func writeRunningHubError(w http.ResponseWriter, reason string, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":   runningHubCodeFailed,
		"msg":    message,
		"reason": reason,
	})
}

func writeRunningHubCode(w http.ResponseWriter, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code": code,
		"msg":  message,
		"data": data,
	})
}

func writeNativeError(w http.ResponseWriter, status int, reason string, message string) {
	writeJSONResponse(w, status, map[string]any{"error": message, "reason": reason})
}

func writeJSONResponse(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func gatewayRelativeURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if parsed.RawQuery == "" {
		return parsed.Path
	}
	return parsed.Path + "?" + parsed.RawQuery
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
