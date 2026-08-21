// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"configcenter/internal/model"
)

var (
	// ErrNotFound 表示记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 表示记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// 应用
	CreateApplication(a *model.Application) error
	GetApplication(id string) (*model.Application, error)
	GetApplicationByCode(code string) (*model.Application, error)
	ListApplications() []*model.Application
	UpdateApplication(a *model.Application) error
	DeleteApplication(id string) error

	// 环境
	CreateEnvironment(e *model.Environment) error
	GetEnvironment(id string) (*model.Environment, error)
	ListEnvironments() []*model.Environment
	UpdateEnvironment(e *model.Environment) error
	DeleteEnvironment(id string) error

	// 配置项
	CreateConfigItem(c *model.ConfigItem) error
	GetConfigItem(id string) (*model.ConfigItem, error)
	ListConfigItems() []*model.ConfigItem
	UpdateConfigItem(c *model.ConfigItem) error
	DeleteConfigItem(id string) error

	// 配置版本
	CreateConfigVersion(v *model.ConfigVersion) error
	GetConfigVersion(id string) (*model.ConfigVersion, error)
	ListConfigVersions() []*model.ConfigVersion
	UpdateConfigVersion(v *model.ConfigVersion) error
	DeleteConfigVersion(id string) error

	// 发布记录
	CreatePublishRecord(r *model.PublishRecord) error
	GetPublishRecord(id string) (*model.PublishRecord, error)
	ListPublishRecords() []*model.PublishRecord
	UpdatePublishRecord(r *model.PublishRecord) error
	DeletePublishRecord(id string) error

	// 订阅
	CreateSubscription(s *model.Subscription) error
	GetSubscription(id string) (*model.Subscription, error)
	ListSubscriptions() []*model.Subscription
	UpdateSubscription(s *model.Subscription) error
	DeleteSubscription(id string) error
}
