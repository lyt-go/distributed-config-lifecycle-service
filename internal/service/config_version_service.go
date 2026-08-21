package service

import (
	"encoding/json"
	"sort"
	"time"

	"configcenter/internal/model"
	"configcenter/pkg/idgen"
)

// PublishResult 版本发布结果，包含发布的版本与生成的发布记录。
type PublishResult struct {
	Version *model.ConfigVersion `json:"version"`
	Record  *model.PublishRecord  `json:"record"`
}

// CreateConfigVersion 新增配置版本（草稿态）。
func (s *Service) CreateConfigVersion(in model.ConfigVersion) (*model.ConfigVersion, error) {
	now := time.Now()
	in.ID = idgen.Hex()
	in.Status = model.VersionDraft
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetApplication(in.AppID); err != nil {
		return nil, model.NewValidationError("app_id", "所属应用不存在")
	}
	if _, err := s.store.GetEnvironment(in.EnvID); err != nil {
		return nil, model.NewValidationError("env_id", "所属环境不存在")
	}
	if err := s.store.CreateConfigVersion(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

// GetConfigVersion 按 ID 查询配置版本。
func (s *Service) GetConfigVersion(id string) (*model.ConfigVersion, error) {
	return s.store.GetConfigVersion(id)
}

// ListConfigVersions 分页查询配置版本。
func (s *Service) ListConfigVersions(filter model.VersionFilter, page, size int) ([]*model.ConfigVersion, int, error) {
	all := s.store.ListConfigVersions()
	matched := make([]*model.ConfigVersion, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ConfigVersion{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateConfigVersion 更新配置版本（仅草稿态可编辑）。
func (s *Service) UpdateConfigVersion(id string, in model.ConfigVersion) (*model.ConfigVersion, error) {
	existing, err := s.store.GetConfigVersion(id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.VersionDraft {
		return nil, model.NewValidationError("status", "仅草稿版本可编辑")
	}
	existing.AppID = in.AppID
	existing.EnvID = in.EnvID
	existing.VersionNo = in.VersionNo
	existing.Description = in.Description
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateConfigVersion(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteConfigVersion 删除配置版本（仅草稿态可删除）。
func (s *Service) DeleteConfigVersion(id string) error {
	v, err := s.store.GetConfigVersion(id)
	if err != nil {
		return err
	}
	if v.Status != model.VersionDraft {
		return model.NewValidationError("status", "仅草稿版本可删除")
	}
	return s.store.DeleteConfigVersion(id)
}

// PublishVersion 发布版本：快照当前活跃配置，将版本置为 published，并生成 pending 发布记录。
func (s *Service) PublishVersion(id, publisher string) (*PublishResult, error) {
	v, err := s.store.GetConfigVersion(id)
	if err != nil {
		return nil, err
	}
	if !model.VersionCanTransition(v.Status, model.VersionPublished) {
		return nil, model.NewValidationError("status", "当前版本状态不允许发布")
	}

	snapshot := map[string]string{}
	for _, c := range s.store.ListConfigItems() {
		if c.AppID == v.AppID && c.EnvID == v.EnvID && c.Status == model.ConfigActive {
			snapshot[c.Key] = c.Value
		}
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	v.Configs = string(raw)
	v.Status = model.VersionPublished
	v.UpdatedAt = time.Now()
	if err := s.store.UpdateConfigVersion(v); err != nil {
		return nil, err
	}

	now := time.Now()
	record := model.PublishRecord{
		ID:        idgen.Hex(),
		VersionID: v.ID,
		AppID:     v.AppID,
		EnvID:     v.EnvID,
		Publisher: publisher,
		Status:    model.PublishPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := record.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePublishRecord(&record); err != nil {
		return nil, err
	}
	return &PublishResult{Version: v, Record: &record}, nil
}
