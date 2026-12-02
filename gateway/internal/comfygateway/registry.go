package comfygateway

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Registry struct {
	workflows map[string]*Workflow
}

func LoadRegistry(dirs []string) (*Registry, error) {
	if len(dirs) == 0 {
		return nil, errors.New("工作流目录不能为空")
	}
	seenDirs := make(map[string]bool)
	files := make([]string, 0)
	for _, dir := range dirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("解析工作流目录 %q 失败: %w", dir, err)
		}
		if seenDirs[abs] {
			continue
		}
		seenDirs[abs] = true
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("读取工作流目录 %q 失败: %w", abs, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("工作流路径不是目录: %s", abs)
		}
		err = filepath.WalkDir(abs, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			name := entry.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".json") || strings.HasSuffix(strings.ToLower(name), ".config.json") {
				return nil
			}
			files = append(files, path)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("扫描工作流目录 %q 失败: %w", abs, err)
		}
	}
	sort.Strings(files)

	registry := &Registry{workflows: make(map[string]*Workflow)}
	for _, path := range files {
		workflow, err := loadWorkflow(path)
		if err != nil {
			return nil, err
		}
		if previous, exists := registry.workflows[workflow.ID]; exists {
			return nil, fmt.Errorf("工作流 ID %q 重复: %s 与 %s", workflow.ID, previous.Path, workflow.Path)
		}
		registry.workflows[workflow.ID] = workflow
	}
	return registry, nil
}

func (r *Registry) Get(id string) (*Workflow, error) {
	if r == nil {
		return nil, errors.New("工作流注册表未加载")
	}
	workflow := r.workflows[strings.TrimSpace(id)]
	if workflow == nil {
		return nil, fmt.Errorf("工作流 %q 不存在", id)
	}
	return workflow, nil
}

func (r *Registry) List() []WorkflowInfo {
	if r == nil {
		return nil
	}
	ids := make([]string, 0, len(r.workflows))
	for id := range r.workflows {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	result := make([]WorkflowInfo, 0, len(ids))
	for _, id := range ids {
		workflow := r.workflows[id]
		result = append(result, WorkflowInfo{
			ID:            workflow.ID,
			File:          filepath.Base(workflow.Path),
			Title:         workflow.Title,
			Capability:    workflow.Capability,
			Protocol:      workflow.Protocol,
			CatalogStatus: workflow.CatalogStatus,
			Pool:          workflow.Pool,
			OutputKind:    workflow.Capability,
			Digest:        workflow.Digest,
			Size:          workflow.Size,
			FieldCount:    len(workflow.Fields),
		})
	}
	return result
}

func loadWorkflow(path string) (*Workflow, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取工作流 %s 失败: %w", path, err)
	}
	graph, err := decodeObject(raw)
	if err != nil {
		return nil, fmt.Errorf("工作流 %s 不是有效 JSON: %w", path, err)
	}
	if err := validateAPIGraph(graph); err != nil {
		return nil, fmt.Errorf("工作流 %s 不是 ComfyUI API Graph: %w", path, err)
	}

	configPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".config.json"
	config, err := loadWorkflowConfig(configPath)
	if err != nil {
		return nil, err
	}
	id := strings.TrimSpace(config.ID)
	if id == "" {
		id = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if id == "" {
		return nil, fmt.Errorf("工作流 %s 没有有效 ID", path)
	}
	title := strings.TrimSpace(config.Title)
	if title == "" {
		title = id
	}
	if !graphHasOutput(graph) {
		return nil, fmt.Errorf("工作流 %s 缺少可识别的输出节点", path)
	}
	capability := config.Capability
	if capability == "" {
		capability = inferOutputCapability(graph)
	}
	if err := validateCapability(capability); err != nil {
		return nil, fmt.Errorf("工作流 %s: %w", path, err)
	}
	protocol := strings.TrimSpace(config.Protocol)
	if protocol == "" {
		protocol = defaultWorkflowProtocol(capability)
	}
	catalogStatus, err := normalizeCatalogStatus(config.CatalogStatus)
	if err != nil {
		return nil, fmt.Errorf("工作流 %s catalog_status 配置无效: %w", path, err)
	}
	if err := validateFields(graph, config.Fields); err != nil {
		return nil, fmt.Errorf("工作流 %s 配置无效: %w", path, err)
	}
	operations, err := normalizeOperations(config.Operations)
	if err != nil {
		return nil, fmt.Errorf("工作流 %s 配置无效: %w", path, err)
	}

	sum := sha256.Sum256(raw)
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("读取工作流 %s 信息失败: %w", path, err)
	}
	return &Workflow{
		ID:            id,
		Path:          path,
		ConfigPath:    configPath,
		Title:         title,
		Capability:    capability,
		Protocol:      protocol,
		CatalogStatus: catalogStatus,
		Operations:    operations,
		Pool:          strings.TrimSpace(config.Pool),
		Fields:        append([]WorkflowField(nil), config.Fields...),
		Graph:         graph,
		Digest:        hex.EncodeToString(sum[:]),
		Size:          info.Size(),
	}, nil
}

func normalizeCatalogStatus(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", CatalogStatusProduction:
		return CatalogStatusProduction, nil
	case CatalogStatusCandidate:
		return CatalogStatusCandidate, nil
	default:
		return "", fmt.Errorf("只支持 %s 或 %s", CatalogStatusProduction, CatalogStatusCandidate)
	}
}

func loadWorkflowConfig(path string) (WorkflowConfig, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return WorkflowConfig{}, nil
	}
	if err != nil {
		return WorkflowConfig{}, fmt.Errorf("读取工作流配置 %s 失败: %w", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var config WorkflowConfig
	if err := decoder.Decode(&config); err != nil {
		return WorkflowConfig{}, fmt.Errorf("工作流配置 %s 不是有效 JSON: %w", path, err)
	}
	if err := ensureJSONEOF(decoder); err != nil {
		return WorkflowConfig{}, fmt.Errorf("工作流配置 %s 包含多余内容: %w", path, err)
	}
	return config, nil
}

func validateAPIGraph(graph map[string]any) error {
	if len(graph) == 0 {
		return errors.New("节点图为空")
	}
	if _, hasNodes := graph["nodes"]; hasNodes {
		return errors.New("包含 UI nodes 字段")
	}
	if _, hasLinks := graph["links"]; hasLinks {
		return errors.New("包含 UI links 字段")
	}
	for nodeID, rawNode := range graph {
		node, ok := rawNode.(map[string]any)
		if !ok {
			return fmt.Errorf("节点 %s 不是对象", nodeID)
		}
		classType, _ := node["class_type"].(string)
		if strings.TrimSpace(classType) == "" {
			return fmt.Errorf("节点 %s 缺少 class_type", nodeID)
		}
		if inputs, exists := node["inputs"]; exists {
			if _, ok := inputs.(map[string]any); !ok {
				return fmt.Errorf("节点 %s 的 inputs 不是对象", nodeID)
			}
		}
	}
	return nil
}

func validateCapability(capability Capability) error {
	switch capability {
	case CapabilityImage, CapabilityVideo, CapabilityAudio:
		return nil
	default:
		return fmt.Errorf("不支持的能力 %q", capability)
	}
}

func validateFields(graph map[string]any, fields []WorkflowField) error {
	ids := make(map[string]bool, len(fields))
	for index, field := range fields {
		id := strings.TrimSpace(field.ID)
		if id == "" {
			return fmt.Errorf("第 %d 个字段缺少 id", index+1)
		}
		if ids[id] {
			return fmt.Errorf("字段 ID %q 重复", id)
		}
		ids[id] = true
		node := strings.TrimSpace(field.Node)
		input := strings.TrimSpace(field.Input)
		if field.Synthetic {
			continue
		}
		if node == "" || input == "" {
			return fmt.Errorf("字段 %q 必须同时声明 node 和 input", id)
		}
		if field.Source != "" && !validFieldSource(field.Source) {
			return fmt.Errorf("字段 %q 的来源 %q 不受支持", id, field.Source)
		}
		if _, _, err := graphNodeInputs(graph, node, input); err != nil {
			return fmt.Errorf("字段 %q: %w", id, err)
		}
	}
	return nil
}

func normalizeOperations(values []string) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, errors.New("operations 不能包含空值")
		}
		if seen[value] {
			return nil, fmt.Errorf("operation %q 重复", value)
		}
		for _, char := range value {
			if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '_' {
				return nil, fmt.Errorf("operation %q 只能包含小写字母、数字和下划线", value)
			}
		}
		seen[value] = true
		result = append(result, value)
	}
	return result, nil
}

func validFieldSource(source FieldSource) bool {
	switch source {
	case FieldSourcePrompt, FieldSourceImage, FieldSourceVideo, FieldSourceAudio, FieldSourceMask,
		FieldSourceSeed, FieldSourceWidth, FieldSourceHeight, FieldSourceAspectRatio,
		FieldSourceResolution, FieldSourceDuration, FieldSourceFPS, FieldSourceCount,
		FieldSourceInstructions, FieldSourceLanguage, FieldSourceSpeed, FieldSourceEmotion,
		FieldSourceLyrics, FieldSourceTags, FieldSourceVoice, FieldSourceBPM, FieldSourceKeyScale,
		FieldSourceConstant:
		return true
	default:
		return false
	}
}

func graphHasOutput(graph map[string]any) bool {
	return inferOutputCapability(graph) != ""
}

func inferOutputCapability(graph map[string]any) Capability {
	hasImage := false
	hasVideo := false
	hasAudio := false
	for _, rawNode := range graph {
		node, _ := rawNode.(map[string]any)
		classType := strings.ToLower(strings.TrimSpace(stringValue(node["class_type"])))
		switch {
		case isVideoOutputClass(classType):
			hasVideo = true
		case isAudioOutputClass(classType):
			hasAudio = true
		case isImageOutputClass(classType):
			hasImage = true
		}
	}
	switch {
	case hasVideo:
		return CapabilityVideo
	case hasImage:
		return CapabilityImage
	case hasAudio:
		return CapabilityAudio
	default:
		return ""
	}
}

func isImageOutputClass(classType string) bool {
	switch classType {
	case "saveimage", "saveimageadvanced", "previewimage", "saveanimatedwebp", "saveanimatedpng", "imagesave", "image_save",
		"te_image_pro_save_image_with_output":
		return true
	default:
		return false
	}
}

func isVideoOutputClass(classType string) bool {
	switch classType {
	case "savevideo", "savewebm", "vhs_videocombine", "easy savevideo", "easy multitrackprojectvideocombine",
		"save_video_with_frame_capture", "te_image_pro_save_video":
		return true
	default:
		return false
	}
}

func isAudioOutputClass(classType string) bool {
	switch classType {
	case "saveaudio", "saveaudiomp3", "saveaudioopus", "previewaudio", "saveaudioadvanced",
		"te_audio_save_load", "easy saveaudio":
		return true
	default:
		return false
	}
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("找到第二个 JSON 值")
		}
		return err
	}
	return nil
}
