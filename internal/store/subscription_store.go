package store

import "configcenter/internal/model"

// CreateSubscription 新增订阅。
func (s *MemoryStore) CreateSubscription(sub *model.Subscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs[sub.ID] = sub
	return nil
}

// GetSubscription 按 ID 查询订阅。
func (s *MemoryStore) GetSubscription(id string) (*model.Subscription, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sub, ok := s.subs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sub, nil
}

// ListSubscriptions 列出全部订阅。
func (s *MemoryStore) ListSubscriptions() []*model.Subscription {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Subscription, 0, len(s.subs))
	for _, sub := range s.subs {
		list = append(list, sub)
	}
	return list
}

// UpdateSubscription 更新订阅。
func (s *MemoryStore) UpdateSubscription(sub *model.Subscription) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subs[sub.ID]; !ok {
		return ErrNotFound
	}
	s.subs[sub.ID] = sub
	return nil
}

// DeleteSubscription 删除订阅。
func (s *MemoryStore) DeleteSubscription(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subs[id]; !ok {
		return ErrNotFound
	}
	delete(s.subs, id)
	return nil
}
