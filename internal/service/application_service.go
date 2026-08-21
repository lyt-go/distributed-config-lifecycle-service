package service

import (
	"sort"
	"time"

	"configcenter/internal/model"
	"configcenter/pkg/idgen"
)

// CreateApplication 新增应用。
func (s *Service) CreateApplication(in model.Application) (*model.Application, error) {
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateApplication(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

// GetApplication 按 ID 查询应用。
func (s *Service) GetApplication(id string) (*model.Application, error) {
	return s.store.GetApplication(id)
}

// ListApplications 分页查询应用。
func (s *Service) ListApplications(filter model.ApplicationFilter, page, size int) ([]*model.Application, int, error) {
	all := s.store.ListApplications()
	matched := make([]*model.Application, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Code < matched[j].Code
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Application{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateApplication 更新应用。
func (s *Service) UpdateApplication(id string, in model.Application) (*model.Application, error) {
	existing, err := s.store.GetApplication(id)
	if err != nil {
		return nil, err
	}
	existing.Name = in.Name
	existing.Code = in.Code
	existing.Description = in.Description
	existing.Owner = in.Owner
	existing.Status = in.Status
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateApplication(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteApplication 删除应用。
func (s *Service) DeleteApplication(id string) error {
	return s.store.DeleteApplication(id)
}
