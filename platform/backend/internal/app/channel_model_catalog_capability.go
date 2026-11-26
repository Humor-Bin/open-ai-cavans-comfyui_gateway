package app

import (
	"strconv"
	"strings"
)

// catalogModelCapabilityConfig keeps provider-discovered workflow constraints
// authoritative while leaving pricing and enablement to the administrator.
func catalogModelCapabilityConfig(protocol string, capability string, modelName string, item ChannelModelCatalogItem) *ModelCapabilityConfig {
	config := DefaultModelCapabilityConfigForModel(protocol, modelName)
	if config == nil {
		return nil
	}
	switch capability {
	case "image":
		applyCatalogImageCapability(config.Image, item)
	case "video":
		applyCatalogVideoCapability(config.Video, item)
	}
	return config
}

func applyCatalogImageCapability(image *ImageCapabilityConfig, item ChannelModelCatalogItem) {
	if image == nil {
		return
	}
	if item.SupportsImages != nil && !*item.SupportsImages {
		image.References.MaxImages = 0
	} else if item.MaxImages != nil {
		image.References.MaxImages = max(0, *item.MaxImages)
	}
}

func applyCatalogVideoCapability(video *VideoCapabilityConfig, item ChannelModelCatalogItem) {
	if video == nil {
		return
	}
	if item.MaxImages != nil {
		video.References.MinImages = max(0, valueOrZero(item.MinImages))
		video.References.MaxImages = max(video.References.MinImages, max(0, *item.MaxImages))
		if video.References.MaxImages > 0 {
			video.References.MaxImageBytes = 30 * 1024 * 1024
		}
	}
	if item.SupportsVideos != nil && !*item.SupportsVideos {
		video.References.MinVideos, video.References.MaxVideos = 0, 0
	} else if item.MaxVideos != nil {
		video.References.MinVideos = max(0, valueOrZero(item.MinVideos))
		video.References.MaxVideos = max(video.References.MinVideos, max(0, *item.MaxVideos))
		if video.References.MaxVideos > 0 {
			video.References.MaxVideoBytes = 200 * 1024 * 1024
			video.References.MaxVideoDuration = 15
		}
	}
	if item.SupportsAudios != nil && !*item.SupportsAudios {
		video.References.MinAudios, video.References.MaxAudios = 0, 0
	} else if item.MaxAudios != nil {
		video.References.MinAudios = max(0, valueOrZero(item.MinAudios))
		video.References.MaxAudios = max(video.References.MinAudios, max(0, *item.MaxAudios))
		if video.References.MaxAudios > 0 {
			video.References.MaxAudioBytes = 15 * 1024 * 1024
			video.References.MaxAudioDuration = 15
		}
	}
	if operations := normalizeCatalogOperations(item.Operations); len(operations) > 0 {
		video.Operations = operations
		video.DefaultOperation = operations[0]
	} else {
		switch {
		case video.References.MinVideos > 0 || video.References.MinAudios > 0:
			video.Operations = []string{"reference_to_video"}
			video.DefaultOperation = "reference_to_video"
		case video.References.MinImages > 0:
			video.Operations = []string{"image_to_video"}
			video.DefaultOperation = "image_to_video"
		case video.References.MaxImages == 0:
			video.Operations = []string{"text_to_video"}
			video.DefaultOperation = "text_to_video"
		}
	}
	if ratios := catalogOptionValues(item.Options.AspectRatio); len(ratios) > 0 {
		video.Ratios = ratios
		video.DefaultRatio = catalogDefaultValue(item.DefaultParameters.AspectRatio, ratios)
	}
	if resolutions := catalogOptionValues(item.Options.Resolution); len(resolutions) > 0 {
		video.Resolutions = resolutions
		video.DefaultResolution = catalogDefaultValue(item.DefaultParameters.Resolution, resolutions)
	}
	if durations := catalogPositiveIntegers(item.Options.DurationSeconds); len(durations) > 0 {
		video.Duration = VideoDurationConfig{Selection: "enum", Values: durations, Default: durations[0]}
		if parsed, ok := catalogPositiveInt(item.DefaultParameters.DurationSeconds); ok {
			for _, value := range durations {
				if value == parsed {
					video.Duration.Default = parsed
					break
				}
			}
		}
	}
	if fpsValues := catalogPositiveIntegers(item.Options.FPS); len(fpsValues) > 0 {
		video.FPS = VideoFPSConfig{Supported: true, Values: fpsValues, Default: fpsValues[0]}
		if parsed, ok := catalogPositiveInt(item.DefaultParameters.FPS); ok {
			for _, value := range fpsValues {
				if value == parsed {
					video.FPS.Default = parsed
					break
				}
			}
		}
	}
}

func catalogOptionValues(values []ChannelModelCatalogOption) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, option := range values {
		value := strings.TrimSpace(option.Value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func catalogDefaultValue(value string, values []string) string {
	value = strings.TrimSpace(value)
	for _, candidate := range values {
		if candidate == value {
			return value
		}
	}
	return values[0]
}

func catalogPositiveIntegers(values []ChannelModelCatalogOption) []int {
	result := make([]int, 0, len(values))
	seen := make(map[int]bool, len(values))
	for _, option := range values {
		value, ok := catalogPositiveInt(option.Value)
		if !ok || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func catalogPositiveInt(value string) (int, bool) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || parsed < 0 {
		return 0, false
	}
	integer := int(parsed)
	if float64(integer) != parsed {
		return 0, false
	}
	return integer, true
}

func valueOrZero(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}
