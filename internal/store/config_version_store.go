package store

import "configcenter/internal/model"

// CreateConfigVersion 新增配置版本。
func (s *MemoryStore) CreateConfigVersion(v *model.ConfigVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.versions {
		if exist.AppID == v.AppID && exist.EnvID == v.EnvID && exist.VersionNo == v.VersionNo {
			return ErrConflict
		}
	}
	s.versions[v.ID] = v
	return nil
}

// GetConfigVersion 按 ID 查询配置版本。
func (s *MemoryStore) GetConfigVersion(id string) (*model.ConfigVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.versions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return v, nil
}

// ListConfigVersions 列出全部配置版本。
func (s *MemoryStore) ListConfigVersions() []*model.ConfigVersion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ConfigVersion, 0, len(s.versions))
	for _, v := range s.versions {
		list = append(list, v)
	}
	return list
}

// UpdateConfigVersion 更新配置版本。
func (s *MemoryStore) UpdateConfigVersion(v *model.ConfigVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.versions[v.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.versions {
		if exist.ID != v.ID && exist.AppID == v.AppID && exist.EnvID == v.EnvID && exist.VersionNo == v.VersionNo {
			return ErrConflict
		}
	}
	s.versions[v.ID] = v
	return nil
}

// DeleteConfigVersion 删除配置版本。
func (s *MemoryStore) DeleteConfigVersion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.versions[id]; !ok {
		return ErrNotFound
	}
	delete(s.versions, id)
	return nil
}
