package model

import (
	"strings"
	"time"
)

// 配置项类型与状态常量。
const (
	ConfigTypeString = "string"
	ConfigTypeNumber = "number"
	ConfigTypeBool   = "bool"
	ConfigTypeJSON   = "json"

	ConfigActive   = "active"
	ConfigInactive = "inactive"
)

var configTypes = map[string]bool{
	ConfigTypeString: true,
	ConfigTypeNumber: true,
	ConfigTypeBool:   true,
	ConfigTypeJSON:   true,
}

// ConfigItem 配置项，隶属于某应用的某环境。
type ConfigItem struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	AppID       string    `json:"app_id"`
	EnvID       string    `json:"env_id"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验配置项。
func (c *ConfigItem) Validate() error {
	c.Key = strings.TrimSpace(c.Key)
	c.AppID = strings.TrimSpace(c.AppID)
	c.EnvID = strings.TrimSpace(c.EnvID)
	c.Type = strings.TrimSpace(c.Type)
	c.Description = strings.TrimSpace(c.Description)
	if c.Key == "" {
		return NewValidationError("key", "配置键不能为空")
	}
	if c.AppID == "" {
		return NewValidationError("app_id", "所属应用不能为空")
	}
	if c.EnvID == "" {
		return NewValidationError("env_id", "所属环境不能为空")
	}
	if c.Type == "" {
		c.Type = ConfigTypeString
	}
	if !configTypes[c.Type] {
		return NewValidationError("type", "配置类型不合法")
	}
	if c.Status == "" {
		c.Status = ConfigActive
	}
	if c.Status != ConfigActive && c.Status != ConfigInactive {
		return NewValidationError("status", "配置状态不合法")
	}
	return nil
}

// ConfigItemFilter 配置项筛选条件。
type ConfigItemFilter struct {
	AppID   string
	EnvID   string
	Type    string
	Status  string
	Keyword string
}

// Match 判断配置项是否命中筛选条件。
func (f ConfigItemFilter) Match(c *ConfigItem) bool {
	if f.AppID != "" && c.AppID != f.AppID {
		return false
	}
	if f.EnvID != "" && c.EnvID != f.EnvID {
		return false
	}
	if f.Type != "" && c.Type != f.Type {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Key), k) {
			return false
		}
	}
	return true
}
