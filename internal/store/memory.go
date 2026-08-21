package store

import (
	"sync"

	"configcenter/internal/model"
)

// MemoryStore 基于内存的 Store 实现。
type MemoryStore struct {
	mu           sync.RWMutex
	applications map[string]*model.Application
	environments map[string]*model.Environment
	configItems  map[string]*model.ConfigItem
	versions     map[string]*model.ConfigVersion
	publishes    map[string]*model.PublishRecord
	subs         map[string]*model.Subscription
}

// NewMemoryStore 创建内存 Store。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		applications: make(map[string]*model.Application),
		environments: make(map[string]*model.Environment),
		configItems:  make(map[string]*model.ConfigItem),
		versions:     make(map[string]*model.ConfigVersion),
		publishes:    make(map[string]*model.PublishRecord),
		subs:         make(map[string]*model.Subscription),
	}
}

var _ Store = (*MemoryStore)(nil)
