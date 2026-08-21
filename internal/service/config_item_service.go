package service

import (
	"sort"
	"time"

	"configcenter/internal/model"
	"configcenter/pkg/idgen"
)

// CreateConfigItem 新增配置项（校验应用与环境存在）。
func (s *Service) CreateConfigItem(in model.ConfigItem) (*model.ConfigItem, error) {
	now := time.Now()
	in.ID = idgen.Hex()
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
	if err := s.store.CreateConfigItem(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

// GetConfigItem 按 ID 查询配置项。
func (s *Service) GetConfigItem(id string) (*model.ConfigItem, error) {
	return s.store.GetConfigItem(id)
}

// ListConfigItems 分页查询配置项。
func (s *Service) ListConfigItems(filter model.ConfigItemFilter, page, size int) ([]*model.ConfigItem, int, error) {
	all := s.store.ListConfigItems()
	matched := make([]*model.ConfigItem, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Key < matched[j].Key
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ConfigItem{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateConfigItem 更新配置项。
func (s *Service) UpdateConfigItem(id string, in model.ConfigItem) (*model.ConfigItem, error) {
	existing, err := s.store.GetConfigItem(id)
	if err != nil {
		return nil, err
	}
	existing.Key = in.Key
	existing.Value = in.Value
	existing.AppID = in.AppID
	existing.EnvID = in.EnvID
	existing.Type = in.Type
	existing.Description = in.Description
	existing.Status = in.Status
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateConfigItem(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteConfigItem 删除配置项。
func (s *Service) DeleteConfigItem(id string) error {
	return s.store.DeleteConfigItem(id)
}
