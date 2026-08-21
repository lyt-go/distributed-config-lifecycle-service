package store

import "configcenter/internal/model"

// CreatePublishRecord 新增发布记录。
func (s *MemoryStore) CreatePublishRecord(r *model.PublishRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishes[r.ID] = r
	return nil
}

// GetPublishRecord 按 ID 查询发布记录。
func (s *MemoryStore) GetPublishRecord(id string) (*model.PublishRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.publishes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

// ListPublishRecords 列出全部发布记录。
func (s *MemoryStore) ListPublishRecords() []*model.PublishRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.PublishRecord, 0, len(s.publishes))
	for _, r := range s.publishes {
		list = append(list, r)
	}
	return list
}

// UpdatePublishRecord 更新发布记录。
func (s *MemoryStore) UpdatePublishRecord(r *model.PublishRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.publishes[r.ID]; !ok {
		return ErrNotFound
	}
	s.publishes[r.ID] = r
	return nil
}

// DeletePublishRecord 删除发布记录。
func (s *MemoryStore) DeletePublishRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.publishes[id]; !ok {
		return ErrNotFound
	}
	delete(s.publishes, id)
	return nil
}
