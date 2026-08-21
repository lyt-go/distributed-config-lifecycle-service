package service

import (
	"sort"
	"time"

	"configcenter/internal/model"
	"configcenter/pkg/idgen"
)

// CreateEnvironment 新增环境（校验应用存在）。
func (s *Service) CreateEnvironment(in model.Environment) (*model.Environment, error) {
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
	if err := s.store.CreateEnvironment(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

// GetEnvironment 按 ID 查询环境。
func (s *Service) GetEnvironment(id string) (*model.Environment, error) {
	return s.store.GetEnvironment(id)
}

// ListEnvironments 分页查询环境。
func (s *Service) ListEnvironments(filter model.EnvironmentFilter, page, size int) ([]*model.Environment, int, error) {
	all := s.store.ListEnvironments()
	matched := make([]*model.Environment, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].AppID != matched[j].AppID {
			return matched[i].AppID < matched[j].AppID
		}
		return matched[i].Code < matched[j].Code
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Environment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateEnvironment 更新环境。
func (s *Service) UpdateEnvironment(id string, in model.Environment) (*model.Environment, error) {
	existing, err := s.store.GetEnvironment(id)
	if err != nil {
		return nil, err
	}
	existing.Name = in.Name
	existing.Code = in.Code
	existing.AppID = in.AppID
	existing.Description = in.Description
	existing.Status = in.Status
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateEnvironment(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteEnvironment 删除环境。
func (s *Service) DeleteEnvironment(id string) error {
	return s.store.DeleteEnvironment(id)
}
