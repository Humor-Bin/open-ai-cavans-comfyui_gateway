package app

import (
	"encoding/json"
	"testing"

	"yingce/backend/internal/model"
)

func TestCatalogModelCapabilityConfigUsesGatewayMediaSlots(t *testing.T) {
	minImages := 1
	maxImages := 9
	minVideos := 1
	maxVideos := 1
	minAudios := 0
	maxAudios := 1
	item := ChannelModelCatalogItem{
		ID: "h3-r2v-multimodal", ModelType: "video", Protocol: "local-comfyui-video",
		Operations: []string{"reference_to_video"},
		DefaultParameters: ChannelModelCatalogDefaultParameters{
			AspectRatio: "9:16", DurationSeconds: "5", Resolution: "480p", FPS: "24",
		},
		Options: ChannelModelCatalogOptions{
			AspectRatio:     []ChannelModelCatalogOption{{Value: "9:16"}, {Value: "16:9"}},
			DurationSeconds: []ChannelModelCatalogOption{{Value: "5"}, {Value: "10"}},
			Resolution:      []ChannelModelCatalogOption{{Value: "480p"}},
			FPS:             []ChannelModelCatalogOption{{Value: "24"}},
		},
		MinImages: &minImages, MaxImages: &maxImages,
		MinVideos: &minVideos, MaxVideos: &maxVideos,
		MinAudios: &minAudios, MaxAudios: &maxAudios,
	}
	config := catalogModelCapabilityConfig("local-comfyui-video", "video", item.ID, item)
	if config == nil || config.Video == nil {
		t.Fatal("video capability config is missing")
	}
	video := config.Video
	if video.References.MinImages != 1 || video.References.MaxImages != 9 ||
		video.References.MinVideos != 1 || video.References.MaxVideos != 1 ||
		video.References.MinAudios != 0 || video.References.MaxAudios != 1 {
		t.Fatalf("references = %#v", video.References)
	}
	if video.DefaultOperation != "reference_to_video" || video.DefaultRatio != "9:16" ||
		video.DefaultResolution != "480p" || video.FPS.Default != 24 ||
		video.Duration.Default != 5 || video.Duration.Values[1] != 10 {
		t.Fatalf("video defaults = %#v", video)
	}
}

func TestChannelModelFromGatewayCatalogCarriesDisplayProtocolAndCapability(t *testing.T) {
	svc, _ := newChannelModelTestService(t)
	minImages := 1
	maxImages := 1
	item := ChannelModelCatalogItem{
		ID: "h3-i2v", DisplayName: "MiniMax H3 图生视频", ModelType: "video",
		Protocol: "local-comfyui-video", Operations: []string{"image_to_video"},
		DefaultParameters: ChannelModelCatalogDefaultParameters{AspectRatio: "9:16", DurationSeconds: "5", Resolution: "480p", FPS: "24"},
		Options: ChannelModelCatalogOptions{
			AspectRatio:     []ChannelModelCatalogOption{{Value: "9:16"}},
			DurationSeconds: []ChannelModelCatalogOption{{Value: "5"}},
			Resolution:      []ChannelModelCatalogOption{{Value: "480p"}},
			FPS:             []ChannelModelCatalogOption{{Value: "24"}},
		},
		MinImages: &minImages, MaxImages: &maxImages,
	}
	discovered, err := svc.channelModelFromCatalog(&model.ModelChannel{ID: "gateway"}, "MODEL-1", item)
	if err != nil {
		t.Fatal(err)
	}
	if discovered.DisplayName != "MiniMax H3 图生视频" || discovered.Capability != "video" ||
		discovered.Protocol != model.ChannelInterfaceLocalComfyUIVideo || discovered.CatalogModelKey != "h3-i2v" {
		t.Fatalf("discovered = %#v", discovered)
	}
	var capability ModelCapabilityConfig
	if err := json.Unmarshal([]byte(discovered.CapabilityConfigJSON), &capability); err != nil {
		t.Fatal(err)
	}
	if capability.Video == nil || capability.Video.References.MinImages != 1 ||
		capability.Video.DefaultOperation != "image_to_video" || capability.Video.FPS.Default != 24 {
		t.Fatalf("capability = %#v", capability.Video)
	}
}

func TestCatalogProtocolOnlyAcceptsMatchingLocalComfyCapability(t *testing.T) {
	if got := normalizeCatalogProtocol("local-comfyui-video", "video"); got != "local-comfyui-video" {
		t.Fatalf("matching protocol = %q", got)
	}
	if got := normalizeCatalogProtocol("local-comfyui-video", "image"); got != "" {
		t.Fatalf("mismatched protocol = %q", got)
	}
	if got := normalizeCatalogProtocol("openai-image", "image"); got != "" {
		t.Fatalf("untrusted protocol = %q", got)
	}
}

func TestReadCatalogSyncKeepsNameAndPricingButRefreshesGatewayContract(t *testing.T) {
	svc, db := newChannelModelTestService(t)
	channel := model.ModelChannel{ID: "gateway", Scope: model.ChannelScopeSystem, Name: "Gateway", Enabled: true, BaseURL: "http://gateway.invalid", APIKey: "local"}
	if err := db.Create(&channel).Error; err != nil {
		t.Fatal(err)
	}
	oldConfig := DefaultModelCapabilityConfigForModel("local-comfyui-video", "h3-i2v")
	oldConfig.Video.References.MinImages = 0
	oldConfig.Video.References.MaxImages = 9
	encoded, err := json.Marshal(oldConfig)
	if err != nil {
		t.Fatal(err)
	}
	stored := model.ChannelModel{
		ID: "MODEL-1", ChannelID: channel.ID, ModelKey: "h3-i2v", ProviderModelKey: "h3-i2v",
		DisplayName: "未分类", Capability: "video", Protocol: model.ChannelInterfaceLocalComfyUIVideo,
		BillingMode: "fixed_request", CapabilityConfigJSON: string(encoded), CapabilityVersion: 1, PriceVersion: 3,
	}
	if err := svc.repo.SaveChannelModel(&stored); err != nil {
		t.Fatal(err)
	}
	minImages, maxImages := 1, 1
	entry := ChannelModelCatalogItem{
		ID: "h3-i2v", DisplayName: "MiniMax H3 图生视频", ModelType: "video",
		Protocol: "local-comfyui-video", Operations: []string{"image_to_video"},
		DefaultParameters: ChannelModelCatalogDefaultParameters{AspectRatio: "9:16", DurationSeconds: "5", Resolution: "480p", FPS: "24"},
		Options: ChannelModelCatalogOptions{
			AspectRatio:     []ChannelModelCatalogOption{{Value: "9:16"}},
			DurationSeconds: []ChannelModelCatalogOption{{Value: "5"}},
			Resolution:      []ChannelModelCatalogOption{{Value: "480p"}},
			FPS:             []ChannelModelCatalogOption{{Value: "24"}},
		},
		MinImages: &minImages, MaxImages: &maxImages,
	}
	if _, err := svc.syncCatalogChannelModels(svc.repo, &channel, []ChannelModelCatalogItem{entry}); err != nil {
		t.Fatal(err)
	}
	var refreshed model.ChannelModel
	if err := db.First(&refreshed, "id = ?", stored.ID).Error; err != nil {
		t.Fatal(err)
	}
	if refreshed.DisplayName != "MiniMax H3 图生视频" || refreshed.PriceVersion != 3 || refreshed.CapabilityVersion <= 1 {
		t.Fatalf("refreshed = %#v", refreshed)
	}
	var refreshedConfig ModelCapabilityConfig
	if err := json.Unmarshal([]byte(refreshed.CapabilityConfigJSON), &refreshedConfig); err != nil {
		t.Fatal(err)
	}
	if refreshedConfig.Video.References.MinImages != 1 || refreshedConfig.Video.References.MaxImages != 1 {
		t.Fatalf("video references = %#v", refreshedConfig.Video.References)
	}
}
