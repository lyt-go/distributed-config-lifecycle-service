package store

import "configcenter/internal/model"

// CreateConfigItem 新增配置项。
func (s *MemoryStore) CreateConfigItem(c *model.ConfigItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.configItems {
		if exist.AppID == c.AppID && exist.EnvID == c.EnvID && exist.Key == c.Key {
			return ErrConflict
		}
	}
	s.configItems[c.ID] = c
	return nil
}

// GetConfigItem 按 ID 查询配置项。
func (s *MemoryStore) GetConfigItem(id string) (*model.ConfigItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.configItems[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

// ListConfigItems 列出全部配置项。
func (s *MemoryStore) ListConfigItems() []*model.ConfigItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ConfigItem, 0, len(s.configItems))
	for _, c := range s.configItems {
		list = append(list, c)
	}
	return list
}

// UpdateConfigItem 更新配置项。
func (s *MemoryStore) UpdateConfigItem(c *model.ConfigItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.configItems[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.configItems {
		if exist.ID != c.ID && exist.AppID == c.AppID && exist.EnvID == c.EnvID && exist.Key == c.Key {
			return ErrConflict
		}
	}
	s.configItems[c.ID] = c
	return nil
}

// DeleteConfigItem 删除配置项。
func (s *MemoryStore) DeleteConfigItem(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.configItems[id]; !ok {
		return ErrNotFound
	}
	delete(s.configItems, id)
	return nil
}
