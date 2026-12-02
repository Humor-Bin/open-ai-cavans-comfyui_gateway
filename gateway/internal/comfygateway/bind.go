package comfygateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Bind clones a registered API graph and writes semantic values into mapped
// node inputs. Callers must upload or otherwise resolve media names first.
func Bind(workflow *Workflow, values BindValues) (map[string]any, error) {
	if workflow == nil {
		return nil, errors.New("工作流不能为空")
	}
	if err := validateMediaBindings(workflow.Fields, values); err != nil {
		return nil, err
	}
	graph := cloneMap(workflow.Graph)
	for _, field := range workflow.Fields {
		if field.Synthetic || field.Source == "" {
			continue
		}
		value, present, err := bindValue(field, values)
		if err != nil {
			return nil, err
		}
		if !present {
			if field.Required {
				return nil, fmt.Errorf("字段 %q（%s）缺少必填值", fieldLabel(field), field.ID)
			}
			if workflowFieldIsMedia(field.Source) {
				pruneUnboundGraphNode(graph, field.Node)
			}
			continue
		}
		node, inputs, err := graphNodeInputs(graph, field.Node, field.Input)
		if err != nil {
			return nil, err
		}
		if field.Source == FieldSourceAspectRatio {
			text, _ := value.(string)
			canonical, ok := canonicalAspectRatio(text, field.Options)
			if !ok {
				return nil, fmt.Errorf("字段 %q 不支持比例 %q", fieldLabel(field), text)
			}
			value = canonical
		}
		coerced, err := coerceFieldValue(field, value, inputs[field.Input])
		if err != nil {
			return nil, fmt.Errorf("字段 %q 值无效: %w", fieldLabel(field), err)
		}
		inputs[field.Input] = coerced
		_ = node
	}
	return graph, nil
}

func workflowFieldIsMedia(source FieldSource) bool {
	switch source {
	case FieldSourceImage, FieldSourceVideo, FieldSourceAudio, FieldSourceMask:
		return true
	default:
		return false
	}
}

func pruneUnboundGraphNode(graph map[string]any, nodeID string) {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" {
		return
	}
	delete(graph, nodeID)
	for _, rawNode := range graph {
		node, _ := rawNode.(map[string]any)
		inputs, _ := node["inputs"].(map[string]any)
		for name, value := range inputs {
			link, ok := value.([]any)
			if ok && len(link) > 0 && strings.TrimSpace(fmt.Sprint(link[0])) == nodeID {
				delete(inputs, name)
			}
		}
	}
}

func coerceFieldValue(field WorkflowField, value any, existing any) (any, error) {
	if field.Source == FieldSourceResolution {
		if _, err := numericFloat64(value); err != nil {
			if megapixels, ok := videoResolutionMegapixels(value); ok {
				value = megapixels
			}
		}
	}
	if field.Type == "number" || field.Type == "float" {
		return numericFloat64(value)
	}
	return coerceValue(value, existing)
}

// videoResolutionMegapixels 把统一清晰度档位换算成 ResolutionSelector 的目标总像素。
func videoResolutionMegapixels(value any) (float64, bool) {
	text := strings.ToLower(strings.TrimSpace(fmt.Sprint(value)))
	switch text {
	case "480", "480p":
		return 0.4, true
	case "720", "720p":
		return 0.9, true
	case "1080", "1080p":
		return 2, true
	}
	// Wan/Gateway catalog labels can carry both tier and aspect ratio, for
	// example "480p 9:16". ResolutionSelector still needs the megapixel tier.
	tierEnd := strings.Index(text, "p")
	if tierEnd <= 0 {
		return 0, false
	}
	tier := text[:tierEnd]
	if _, err := strconv.Atoi(tier); err != nil {
		return 0, false
	}
	switch tier {
	case "480":
		return 0.4, true
	case "720":
		return 0.9, true
	case "1080":
		return 2, true
	default:
		return 0, false
	}
}

func validateMediaBindings(fields []WorkflowField, values BindValues) error {
	groups := []struct {
		source FieldSource
		label  string
		items  []MediaValue
	}{
		{FieldSourceImage, "图片", values.Images},
		{FieldSourceVideo, "视频", values.Videos},
		{FieldSourceAudio, "音频", values.Audios},
	}
	for _, group := range groups {
		var declared []WorkflowField
		for _, field := range fields {
			if !field.Synthetic && field.Source == group.source {
				declared = append(declared, field)
			}
		}
		for _, item := range group.items {
			if strings.TrimSpace(item.Name) == "" {
				continue
			}
			if len(declared) == 0 {
				return fmt.Errorf("工作流未声明%s输入", group.label)
			}
			matched := false
			for _, field := range declared {
				if mediaRoleMatches(field.Role, item.Role) {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("工作流未声明 %s 的%s槽位", normalizeRole(item.Role), group.label)
			}
		}
	}
	return nil
}

func canonicalAspectRatio(value string, options []string) (string, bool) {
	if len(options) == 0 {
		return strings.TrimSpace(value), true
	}
	requested := normalizeAspectRatio(value)
	for _, option := range options {
		if normalizeAspectRatio(option) == requested {
			return strings.TrimSpace(option), true
		}
	}
	return "", false
}

func normalizeAspectRatio(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if cut := strings.Index(value, " ("); cut >= 0 {
		value = strings.TrimSpace(value[:cut])
	}
	for _, suffix := range []string{"-1k", "-2k", "-4k"} {
		value = strings.TrimSuffix(value, suffix)
	}
	return value
}

func bindValue(field WorkflowField, values BindValues) (any, bool, error) {
	switch field.Source {
	case FieldSourcePrompt:
		value := strings.TrimSpace(values.Prompt)
		if value == "" {
			return nil, false, fmt.Errorf("提示词不能为空")
		}
		return values.Prompt, true, nil
	case FieldSourceImage:
		value, ok := selectMedia(field, values.Images)
		return value, ok, nil
	case FieldSourceVideo:
		value, ok := selectMedia(field, values.Videos)
		return value, ok, nil
	case FieldSourceAudio:
		value, ok := selectMedia(field, values.Audios)
		return value, ok, nil
	case FieldSourceMask:
		if values.Mask == nil {
			return nil, false, nil
		}
		return values.Mask.Name, true, nil
	case FieldSourceSeed:
		if values.Seed == nil {
			return nil, false, nil
		}
		return *values.Seed, true, nil
	case FieldSourceWidth:
		if values.Width == nil {
			return nil, false, nil
		}
		return *values.Width, true, nil
	case FieldSourceHeight:
		if values.Height == nil {
			return nil, false, nil
		}
		return *values.Height, true, nil
	case FieldSourceCount:
		if values.Count == nil {
			return nil, false, nil
		}
		return *values.Count, true, nil
	case FieldSourceDuration:
		if values.Duration == nil {
			return nil, false, nil
		}
		return *values.Duration, true, nil
	case FieldSourceFPS:
		if values.FPS == nil {
			return nil, false, nil
		}
		return *values.FPS, true, nil
	case FieldSourceInstructions:
		value := strings.TrimSpace(values.Instructions)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil
	case FieldSourceLyrics:
		value := strings.TrimSpace(values.Lyrics)
		if value == "" {
			return nil, false, fmt.Errorf("歌词不能为空")
		}
		return values.Lyrics, true, nil
	case FieldSourceTags:
		value := strings.TrimSpace(values.Tags)
		if value == "" {
			return nil, false, fmt.Errorf("歌曲风格标签不能为空")
		}
		return values.Tags, true, nil
	case FieldSourceVoice:
		value := strings.TrimSpace(values.VoiceDescription)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil
	case FieldSourceBPM:
		if values.BPM == nil {
			return nil, false, nil
		}
		return *values.BPM, true, nil
	case FieldSourceKeyScale:
		value := strings.TrimSpace(values.KeyScale)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil
	case FieldSourceLanguage:
		value := strings.TrimSpace(values.Language)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil
	case FieldSourceSpeed:
		if values.Speed == nil {
			return nil, false, nil
		}
		return *values.Speed, true, nil
	case FieldSourceEmotion:
		value := strings.TrimSpace(values.Emotion)
		if value == "" {
			return nil, false, nil
		}
		return value, true, nil
	case FieldSourceAspectRatio:
		if strings.TrimSpace(values.AspectRatio) == "" {
			return nil, false, nil
		}
		return values.AspectRatio, true, nil
	case FieldSourceResolution:
		if strings.TrimSpace(values.Resolution) == "" {
			return nil, false, nil
		}
		return values.Resolution, true, nil
	case FieldSourceConstant:
		if field.Default == nil {
			return nil, false, nil
		}
		return field.Default, true, nil
	default:
		return nil, false, fmt.Errorf("字段 %q 的来源 %q 不受支持", fieldLabel(field), field.Source)
	}
}

func selectMedia(field WorkflowField, media []MediaValue) (string, bool) {
	candidates := make([]MediaValue, 0, len(media))
	for _, item := range media {
		if strings.TrimSpace(item.Name) == "" {
			continue
		}
		if !mediaRoleMatches(field.Role, item.Role) {
			continue
		}
		candidates = append(candidates, item)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Order < candidates[j].Order
	})
	index := 0
	if field.Order != nil {
		index = *field.Order
	}
	if index < 0 || index >= len(candidates) {
		return "", false
	}
	return candidates[index].Name, true
}

func mediaRoleMatches(want string, got string) bool {
	want = normalizeRole(want)
	got = normalizeRole(got)
	if want == "" {
		return true
	}
	return want == got
}

func normalizeRole(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "reference_image"
	}
	return value
}

func fieldLabel(field WorkflowField) string {
	if strings.TrimSpace(field.Name) != "" {
		return strings.TrimSpace(field.Name)
	}
	if strings.TrimSpace(field.ID) != "" {
		return strings.TrimSpace(field.ID)
	}
	return strings.TrimSpace(field.Node) + "." + strings.TrimSpace(field.Input)
}

func graphNodeInputs(graph map[string]any, nodeID string, input string) (map[string]any, map[string]any, error) {
	nodeID = strings.TrimSpace(nodeID)
	input = strings.TrimSpace(input)
	rawNode, exists := graph[nodeID]
	if !exists {
		return nil, nil, fmt.Errorf("工作流节点 %s.%s 不存在", nodeID, input)
	}
	node, ok := rawNode.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("工作流节点 %s 不是对象", nodeID)
	}
	inputs, ok := node["inputs"].(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("工作流节点 %s.inputs 不是对象", nodeID)
	}
	if _, exists := inputs[input]; !exists {
		return nil, nil, fmt.Errorf("工作流节点输入 %s.%s 不存在", nodeID, input)
	}
	return node, inputs, nil
}

func coerceValue(value any, existing any) (any, error) {
	switch current := existing.(type) {
	case json.Number:
		text, err := numericText(value)
		if err != nil {
			return nil, err
		}
		if _, err := current.Int64(); err == nil {
			if _, err := strconv.ParseInt(text, 10, 64); err != nil {
				return nil, fmt.Errorf("需要整数，实际为 %v", value)
			}
		} else if _, err := current.Float64(); err != nil {
			return nil, fmt.Errorf("节点原值不是有效数字")
		}
		return json.Number(text), nil
	case int:
		number, err := numericInt64(value)
		if err != nil {
			return nil, err
		}
		return int(number), nil
	case int64:
		return numericInt64(value)
	case float64:
		return numericFloat64(value)
	case bool:
		switch item := value.(type) {
		case bool:
			return item, nil
		case string:
			parsed, err := strconv.ParseBool(strings.TrimSpace(item))
			if err != nil {
				return nil, fmt.Errorf("需要布尔值")
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("需要布尔值")
		}
	case string:
		item, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("需要字符串")
		}
		return item, nil
	default:
		return value, nil
	}
}

func numericText(value any) (string, error) {
	switch item := value.(type) {
	case json.Number:
		return item.String(), nil
	case int:
		return strconv.Itoa(item), nil
	case int64:
		return strconv.FormatInt(item, 10), nil
	case float64:
		return strconv.FormatFloat(item, 'f', -1, 64), nil
	case string:
		text := strings.TrimSpace(item)
		if text == "" {
			return "", fmt.Errorf("需要数字")
		}
		if _, err := strconv.ParseFloat(text, 64); err != nil {
			return "", fmt.Errorf("需要数字")
		}
		return text, nil
	default:
		return "", fmt.Errorf("需要数字")
	}
}

func numericInt64(value any) (int64, error) {
	switch item := value.(type) {
	case int:
		return int64(item), nil
	case int64:
		return item, nil
	case json.Number:
		return item.Int64()
	case float64:
		if item != float64(int64(item)) {
			return 0, fmt.Errorf("需要整数")
		}
		return int64(item), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(item), 10, 64)
	default:
		return 0, fmt.Errorf("需要数字")
	}
}

func numericFloat64(value any) (float64, error) {
	switch item := value.(type) {
	case int:
		return float64(item), nil
	case int64:
		return float64(item), nil
	case json.Number:
		return item.Float64()
	case float64:
		return item, nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(item), 64)
	default:
		return 0, fmt.Errorf("需要数字")
	}
}

func cloneMap(value map[string]any) map[string]any {
	result := make(map[string]any, len(value))
	for key, item := range value {
		result[key] = cloneValue(item)
	}
	return result
}

func cloneValue(value any) any {
	switch item := value.(type) {
	case map[string]any:
		return cloneMap(item)
	case []any:
		result := make([]any, len(item))
		for index, child := range item {
			result[index] = cloneValue(child)
		}
		return result
	default:
		return item
	}
}
