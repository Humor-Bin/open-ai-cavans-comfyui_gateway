// 渠道模型的上游目录拉取、导入预览与初始同步。

package app

import (
	"context"
	"encoding/json"
	"strings"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func (s *Service) FetchAdminChannelModels(ctx context.Context, actor *model.User, channelID string) (*AdminChannelModelFetchResult, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	channel, err := s.adminSystemChannel(channelID)
	if err != nil {
		return nil, err
	}
	headers, err := ParseOutboundHeadersJSON(channel.HeadersJSON)
	if err != nil {
		return nil, err
	}
	// 使用服务端保存的渠道密钥和请求头访问上游，避免敏感配置再次经过浏览器。
	catalog, err := s.FetchChannelModelCatalog(ctx, actor, ChannelModelsRequest{BaseURL: channel.BaseURL, APIKey: channel.APIKey, APIFormat: channel.APIFormat, ProxyURL: channel.ProxyURL, Headers: headers})
	if err != nil {
		return nil, err
	}
	models := channelCatalogIDs(catalog)
	// 只按当前未删除记录去重；普通手动删除的模型仍可重新拉取，已合并进模型家族的 SKU 除外。
	existing, err := s.repo.ChannelModels(channelID, true)
	if err != nil {
		return nil, err
	}
	known := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		known[channelModelCatalogKey(item.ModelKey)] = struct{}{}
	}
	retired := retiredChannelModelKeys(channel.RetiredModelsJSON)
	missing := make([]model.ChannelModel, 0, len(models))
	for _, name := range models {
		name = strings.TrimPrefix(strings.TrimSpace(name), "models/")
		key := channelModelCatalogKey(name)
		if _, ok := known[key]; ok || retired[key] {
			continue
		}
		// 自动发现不能绕过定价边界；新模型由管理员定价后再手动启用。
		modelID, idErr := s.repo.NextPrefixedID("MODEL")
		if idErr != nil {
			return nil, idErr
		}
		item := catalogItemByID(catalog, name)
		discovered, buildErr := s.channelModelFromCatalog(channel, modelID, item)
		if buildErr != nil {
			return nil, buildErr
		}
		missing = append(missing, *discovered)
	}
	var added int64
	err = s.repo.Transaction(func(repo *repository.Repository) error {
		if err := s.checkCatalogSource(repo, channel); err != nil {
			return err
		}
		var err error
		added, err = repo.CreateMissingChannelModels(missing)
		return err
	})
	if err != nil {
		return nil, err
	}
	if added > 0 {
		s.invalidateRouteCatalog()
	}
	return &AdminChannelModelFetchResult{Models: models, Added: added}, nil
}

// PreviewAdminChannelModels 只读取上游模型目录，不修改渠道模型配置。
func (s *Service) PreviewAdminChannelModels(ctx context.Context, actor *model.User, channelID string) ([]string, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	return s.fetchAdminChannelModelCatalog(ctx, actor, channelID)
}

// ImportAdminChannelModels 只导入管理员明确选择、且仍存在于上游目录中的模型。
func (s *Service) ImportAdminChannelModels(ctx context.Context, actor *model.User, channelID string, selected []string) (*AdminChannelModelFetchResult, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	channel, err := s.adminSystemChannel(channelID)
	if err != nil {
		return nil, err
	}
	catalog, err := s.fetchAdminChannelModelCatalogEntries(ctx, actor, channelID)
	if err != nil {
		return nil, err
	}
	models := channelCatalogIDs(catalog)
	if len(selected) == 0 {
		return nil, BadAuthRequest("请至少选择一个要导入的模型")
	}
	if len(selected) > 500 {
		return nil, BadAuthRequest("单次最多导入 500 个模型")
	}
	available := make(map[string]string, len(models))
	for _, name := range models {
		available[channelModelCatalogKey(name)] = name
	}
	chosen := make([]string, 0, len(selected))
	seen := make(map[string]struct{}, len(selected))
	for _, rawName := range selected {
		name := strings.TrimPrefix(strings.TrimSpace(rawName), "models/")
		key := channelModelCatalogKey(name)
		if key == "" {
			continue
		}
		canonical, ok := available[key]
		if !ok {
			return nil, BadAuthRequest("所选模型不在上游模型目录中：" + name)
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		chosen = append(chosen, canonical)
	}
	if len(chosen) == 0 {
		return nil, BadAuthRequest("请至少选择一个有效的模型")
	}

	existing, err := s.repo.ChannelModels(channelID, true)
	if err != nil {
		return nil, err
	}
	known := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		providerKey := firstNonEmpty(item.ProviderModelKey, item.ModelKey)
		known[channelModelCatalogKey(providerKey)] = struct{}{}
	}
	retired := retiredChannelModelKeys(channel.RetiredModelsJSON)
	missing := make([]model.ChannelModel, 0, len(chosen))
	for _, name := range chosen {
		key := channelModelCatalogKey(name)
		if _, ok := known[key]; ok || retired[key] {
			continue
		}
		modelID, idErr := s.repo.NextPrefixedID("MODEL")
		if idErr != nil {
			return nil, idErr
		}
		item := catalogItemByID(catalog, name)
		discovered, buildErr := s.channelModelFromCatalog(channel, modelID, item)
		if buildErr != nil {
			return nil, buildErr
		}
		missing = append(missing, *discovered)
		known[key] = struct{}{}
	}
	var added int64
	err = s.repo.Transaction(func(repo *repository.Repository) error {
		if err := s.checkCatalogSource(repo, channel); err != nil {
			return err
		}
		var err error
		added, err = repo.CreateMissingChannelModels(missing)
		return err
	})
	if err != nil {
		return nil, err
	}
	if added > 0 {
		s.invalidateRouteCatalog()
	}
	return &AdminChannelModelFetchResult{Models: chosen, Added: added}, nil
}

func (s *Service) fetchAdminChannelModelCatalog(ctx context.Context, actor *model.User, channelID string) ([]string, error) {
	result, err := s.ReadAdminChannelCatalog(ctx, actor, channelID)
	if err != nil {
		return nil, err
	}
	return result.Models, nil
}

func (s *Service) fetchAdminChannelModelCatalogEntries(ctx context.Context, actor *model.User, channelID string) ([]ChannelModelCatalogItem, error) {
	if err := s.RequireAdmin(actor); err != nil {
		return nil, err
	}
	channel, err := s.adminSystemChannel(channelID)
	if err != nil {
		return nil, err
	}
	headers, err := ParseOutboundHeadersJSON(channel.HeadersJSON)
	if err != nil {
		return nil, err
	}
	return s.FetchChannelModelCatalog(ctx, actor, ChannelModelsRequest{
		BaseURL: channel.BaseURL, APIKey: channel.APIKey, APIFormat: channel.APIFormat, ProxyURL: channel.ProxyURL, Headers: headers,
	})
}

func (s *Service) channelModelFromCatalog(channel *model.ModelChannel, id string, item ChannelModelCatalogItem) (*model.ChannelModel, error) {
	modelKey := strings.TrimPrefix(strings.TrimSpace(item.ID), "models/")
	displayName := strings.TrimSpace(item.DisplayName)
	if displayName == "" {
		displayName = "未分类"
	}
	result := &model.ChannelModel{
		ID: id, ChannelID: channel.ID, ModelKey: modelKey, ProviderModelKey: modelKey,
		DisplayName: displayName, Capability: item.ModelType, BillingMode: "fixed_request",
		Enabled: false, PriceConfigured: false, PriceVersion: 1, CatalogModelKey: modelKey,
		PriceCurrency: model.PriceCurrencyCredits,
	}
	protocol := strings.TrimSpace(item.Protocol)
	protocol = normalizeCatalogProtocol(protocol, item.ModelType)
	if protocol == "" {
		return result, nil
	}
	result.Protocol = model.ChannelInterfaceType(protocol)
	if item.ModelType != "text" && item.ModelType != "image" && item.ModelType != "video" {
		return result, nil
	}
	config := catalogModelCapabilityConfig(protocol, item.ModelType, modelKey, item)
	if config == nil {
		return result, nil
	}
	normalized, err := NormalizeModelCapabilityConfigForModel(item.ModelType, protocol, modelKey, config)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	result.CapabilityConfigJSON = string(encoded)
	result.CapabilityVersion = 1
	return result, nil
}

func channelCatalogIDs(catalog []ChannelModelCatalogItem) []string {
	result := make([]string, 0, len(catalog))
	for _, item := range catalog {
		if id := strings.TrimSpace(item.ID); id != "" {
			result = append(result, id)
		}
	}
	return result
}

func catalogItemByID(catalog []ChannelModelCatalogItem, id string) ChannelModelCatalogItem {
	for _, item := range catalog {
		if strings.TrimPrefix(strings.TrimSpace(item.ID), "models/") == strings.TrimPrefix(strings.TrimSpace(id), "models/") {
			return item
		}
	}
	return ChannelModelCatalogItem{ID: id}
}
