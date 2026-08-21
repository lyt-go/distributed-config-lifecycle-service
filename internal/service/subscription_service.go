package service

import (
	"sort"
	"time"

	"configcenter/internal/model"
	"configcenter/pkg/idgen"
)

// CreateSubscription 新增订阅（校验应用存在）。
func (s *Service) CreateSubscription(in model.Subscription) (*model.Subscription, error) {
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetApplication(in.AppID); err != nil {
		return nil, model.NewValidationError("app_id", "订阅应用不存在")
	}
	if err := s.store.CreateSubscription(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

// GetSubscription 按 ID 查询订阅。
func (s *Service) GetSubscription(id string) (*model.Subscription, error) {
	return s.store.GetSubscription(id)
}

// ListSubscriptions 分页查询订阅。
func (s *Service) ListSubscriptions(filter model.SubscriptionFilter, page, size int) ([]*model.Subscription, int, error) {
	all := s.store.ListSubscriptions()
	matched := make([]*model.Subscription, 0, len(all))
	for _, sub := range all {
		if filter.Match(sub) {
			matched = append(matched, sub)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Subscription{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateSubscription 更新订阅。
func (s *Service) UpdateSubscription(id string, in model.Subscription) (*model.Subscription, error) {
	existing, err := s.store.GetSubscription(id)
	if err != nil {
		return nil, err
	}
	existing.AppID = in.AppID
	existing.Subscriber = in.Subscriber
	existing.Channel = in.Channel
	existing.Filter = in.Filter
	existing.Status = in.Status
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSubscription(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteSubscription 删除订阅。
func (s *Service) DeleteSubscription(id string) error {
	return s.store.DeleteSubscription(id)
}
