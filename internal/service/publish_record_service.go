package service

import (
	"sort"
	"time"

	"configcenter/internal/model"
)

// GetPublishRecord 按 ID 查询发布记录。
func (s *Service) GetPublishRecord(id string) (*model.PublishRecord, error) {
	return s.store.GetPublishRecord(id)
}

// ListPublishRecords 分页查询发布记录。
func (s *Service) ListPublishRecords(filter model.PublishFilter, page, size int) ([]*model.PublishRecord, int, error) {
	all := s.store.ListPublishRecords()
	matched := make([]*model.PublishRecord, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.PublishRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// transition 执行一次发布状态流转。
func (s *Service) transition(id, to string) (*model.PublishRecord, error) {
	r, err := s.store.GetPublishRecord(id)
	if err != nil {
		return nil, err
	}
	if !model.PublishCanTransition(r.Status, to) {
		return nil, model.NewValidationError("status", "当前发布状态不允许该操作")
	}
	r.Status = to
	r.UpdatedAt = time.Now()
	if to == model.PublishPublished {
		r.PublishedAt = time.Now()
	}
	if err := s.store.UpdatePublishRecord(r); err != nil {
		return nil, err
	}
	return r, nil
}

// StartPublish 开始发布：pending -> publishing。
func (s *Service) StartPublish(id string) (*model.PublishRecord, error) {
	return s.transition(id, model.PublishPublishing)
}

// FinishPublish 完成发布：publishing -> published。
func (s *Service) FinishPublish(id string) (*model.PublishRecord, error) {
	return s.transition(id, model.PublishPublished)
}

// CancelPublish 取消发布：publishing -> pending。
func (s *Service) CancelPublish(id string) (*model.PublishRecord, error) {
	return s.transition(id, model.PublishPending)
}

// RollbackPublish 回滚发布：published -> rolledback。
func (s *Service) RollbackPublish(id string) (*model.PublishRecord, error) {
	return s.transition(id, model.PublishRolledback)
}
