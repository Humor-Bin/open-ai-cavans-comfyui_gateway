package app

import (
	"path/filepath"
	"strings"
)

// autoDLGenericWorkflowID is the manifest workflow that supplies preset values
// for workflow IDs the plugin does not declare; the model ID itself is passed through.
const autoDLGenericWorkflowID = "*"

const (
	maxAutoDLResolutionValues = 32
	maxAutoDLResolutionRunes  = 40
)

var autoDLKnownRatios = []string{"21:9", "16:9", "9:16", "4:3", "3:4", "3:2", "2:3", "1:1"}

func autoDLVideoLabelRatio(label string) string {
	value := strings.ToLower(strings.TrimSpace(label))
	for _, ratio := range autoDLKnownRatios {
		if strings.Contains(value, ratio) {
			return ratio
		}
	}
	switch {
	case strings.Contains(label, "竖") || strings.Contains(value, "portrait"):
		return "9:16"
	case strings.Contains(label, "横") || strings.Contains(value, "landscape") || strings.Contains(value, "widescreen"):
		return "16:9"
	case strings.Contains(label, "方形") || strings.Contains(value, "square"):
		return "1:1"
	default:
		return ""
	}
}

func autoDLVideoRatios(values ...[]string) []string {
	result := []string{}
	for _, group := range values {
		for _, value := range group {
			ratio := autoDLVideoLabelRatio(value)
			if ratio != "" && !containsCapabilityString(result, ratio) {
				result = append(result, ratio)
			}
		}
	}
	return result
}

func autoDLDefaultVideoRatio(configured string, ratios []string, defaults ...string) string {
	for _, value := range append([]string{configured}, defaults...) {
		ratio := autoDLVideoLabelRatio(value)
		if ratio == "" {
			ratio = strings.TrimSpace(value)
		}
		for _, candidate := range ratios {
			if strings.EqualFold(candidate, ratio) {
				return candidate
			}
		}
	}
	if len(ratios) > 0 {
		return ratios[0]
	}
	return ""
}

func autoDLResolutionForRatio(resolutions []string, ratio, resolution string) string {
	current := strings.TrimSpace(resolution)
	if current == "" || strings.EqualFold(current, "auto") || strings.EqualFold(current, "default") {
		return current
	}
	target := autoDLVideoLabelRatio(ratio)
	currentRatio := autoDLVideoLabelRatio(current)
	if target == "" || currentRatio == "" || currentRatio == target {
		return current
	}
	tier := ""
	if match := autoDLResolutionTier(current); match != "" {
		tier = match
	}
	fallback := ""
	for _, candidate := range resolutions {
		if autoDLVideoLabelRatio(candidate) != target {
			continue
		}
		if fallback == "" {
			fallback = candidate
		}
		if tier != "" && autoDLResolutionTier(candidate) == tier {
			return candidate
		}
	}
	if fallback != "" {
		return fallback
	}
	return current
}

func autoDLResolutionTier(value string) string {
	value = strings.TrimSpace(value)
	end := strings.IndexAny(value, "pP")
	if end <= 0 {
		return ""
	}
	for _, char := range value[:end] {
		if char < '0' || char > '9' {
			return ""
		}
	}
	return strings.ToLower(value[:end])
}

// AutoDL's complete resolution label also controls orientation. The bundled
// workflow contract supplies preset choices (exact workflow first, then the
// generic "*" entry); administrators may add labels the upstream accepts.
// Client-supplied fixedScreenSpec values are ignored.
func normalizeAutoDLVideoScreenSpec(profile *VideoCapabilityConfig, modelName string) (*VideoCapabilityConfig, error) {
	dir, err := officialPluginPackageDir()
	if err != nil {
		return nil, BadAuthRequest("无法读取 AutoDL 工作流规格")
	}
	pkg, err := inspectOfficialPluginPackage(filepath.Join(dir, "autodl-comfyui.yingce-plugin"))
	if err != nil {
		return nil, BadAuthRequest("无法读取 AutoDL 工作流规格")
	}
	modelName = strings.TrimPrefix(strings.TrimSpace(modelName), "models/")
	if modelName == "" {
		return nil, BadAuthRequest("请填写 AutoDL 上游工作流 ID")
	}
	var exact, generic *VideoScreenSpecConfig
	for _, workflow := range pkg.info.Manifest.Contributes.Workflows {
		if workflow.ProviderID != "autodl-comfyui" || (workflow.ID != modelName && workflow.ID != autoDLGenericWorkflowID) {
			continue
		}
		spec := VideoScreenSpecConfig{Ratios: []string{}, Resolutions: []string{}}
		for _, parameter := range workflow.Parameters {
			if parameter.Mapping == "aspect_ratio" || parameter.Name == "aspect_ratio" {
				spec.Ratios = autoDLVideoRatios(parameter.Values, spec.Ratios)
				spec.DefaultRatio = autoDLDefaultVideoRatio(stringValue(workflow.Defaults[parameter.Name]), spec.Ratios)
				continue
			}
			if parameter.Mapping != "resolution" && parameter.Name != "resolution" {
				continue
			}
			spec.Resolutions = cleanVideoScreenSpecValues(parameter.Values)
			spec.DefaultResolution, _ = workflow.Defaults[parameter.Name].(string)
			spec.DefaultResolution = strings.TrimSpace(spec.DefaultResolution)
		}
		if workflow.ID == modelName {
			exact = &spec
		} else {
			generic = &spec
		}
	}
	fixed := exact
	if fixed == nil {
		fixed = generic
	}
	if fixed == nil || len(fixed.Resolutions) == 0 || !containsCapabilityString(fixed.Resolutions, fixed.DefaultResolution) {
		return nil, BadAuthRequest("AutoDL 插件未声明有效的默认分辨率预设，请更新插件")
	}
	value := *profile
	value.Resolutions = cleanVideoScreenSpecValues(profile.Resolutions)
	value.DefaultResolution = strings.TrimSpace(profile.DefaultResolution)
	if len(value.Resolutions) > maxAutoDLResolutionValues {
		return nil, BadAuthRequest("AutoDL 分辨率最多配置 32 个")
	}
	for i, resolution := range value.Resolutions {
		if len([]rune(resolution)) > maxAutoDLResolutionRunes {
			return nil, BadAuthRequest("AutoDL 分辨率标签不能超过 40 个字符：" + resolution)
		}
		// Preset labels keep their original spelling; custom labels are kept as entered.
		for _, preset := range fixed.Resolutions {
			if strings.EqualFold(resolution, preset) {
				value.Resolutions[i] = preset
				break
			}
		}
		if strings.EqualFold(value.Resolutions[i], value.DefaultResolution) {
			value.DefaultResolution = value.Resolutions[i]
		}
	}
	if len(value.Resolutions) == 0 || !containsCapabilityString(value.Resolutions, value.DefaultResolution) {
		return nil, BadAuthRequest("请至少选择一个完整分辨率，并从所选值中设置默认值")
	}
	fixedRatios := autoDLVideoRatios(fixed.Ratios, fixed.Resolutions)
	fixed.Ratios = fixedRatios
	fixed.DefaultRatio = autoDLDefaultVideoRatio(fixed.DefaultRatio, fixedRatios, fixed.DefaultResolution)
	selectedRatios := autoDLVideoRatios(value.Resolutions)
	switch {
	case len(selectedRatios) > 0:
		value.Ratios = selectedRatios
	case len(fixedRatios) > 0:
		value.Ratios = append([]string(nil), fixedRatios...)
	default:
		value.Ratios = []string{}
	}
	value.DefaultRatio = autoDLDefaultVideoRatio("", value.Ratios, value.DefaultResolution, fixed.DefaultResolution)
	value.FixedScreenSpec = fixed
	return &value, nil
}

func cleanVideoScreenSpecValues(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool)
	for _, value := range values {
		value = strings.TrimSpace(value)
		key := strings.ToLower(value)
		if value != "" && !seen[key] {
			result = append(result, value)
			seen[key] = true
		}
	}
	return result
}

func applyAutoDLVideoScreenSpec(input *canvasGenerationInput, profile *VideoCapabilityConfig) {
	if input == nil || profile == nil || profile.FixedScreenSpec == nil {
		return
	}
	resolution := videoResolutionNameRequest(profile, input.Config.VQuality)
	if resolution != "" {
		input.Config.VQuality = resolution
	}
	if len(profile.Ratios) == 0 {
		// Before the Gateway exposed independent aspect-ratio inputs, AutoDL
		// encoded orientation only in the resolution label.
		input.Config.Size = ""
	} else {
		ratio := strings.TrimSpace(input.Config.Size)
		if ratio == "" || strings.EqualFold(ratio, "auto") || strings.EqualFold(ratio, "default") {
			ratio = autoDLVideoLabelRatio(input.Config.VQuality)
			if ratio == "" {
				ratio = profile.DefaultRatio
			}
		} else {
			input.Config.VQuality = autoDLResolutionForRatio(profile.Resolutions, ratio, input.Config.VQuality)
		}
		input.Config.Size = ratio
		if isAutomaticVideoResolution(input.Config.VQuality) {
			input.Config.VQuality = autoDLResolutionForRatio(profile.Resolutions, ratio, profile.DefaultResolution)
		}
	}
	if isAutomaticVideoResolution(input.Config.VQuality) {
		input.Config.VQuality = profile.DefaultResolution
	}
}
