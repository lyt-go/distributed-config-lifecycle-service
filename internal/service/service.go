// Package service 实现业务逻辑层。
package service

import (
	"configcenter/internal/config"
	"configcenter/internal/store"
	"configcenter/pkg/logger"
)

// Service 聚合业务逻辑，向上供 handler 调用。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

// New 构造 Service。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}
