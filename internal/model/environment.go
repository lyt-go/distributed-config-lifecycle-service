package model

import (
	"strings"
	"time"
)

// 环境编码与状态常量。
const (
	EnvDev  = "dev"
	EnvTest = "test"
	EnvProd = "prod"

	EnvActive   = "active"
	EnvInactive = "inactive"
)

var envCodes = map[string]bool{
	EnvDev:  true,
	EnvTest: true,
	EnvProd: true,
}

// Environment 应用下的部署环境。
type Environment struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	AppID       string    `json:"app_id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验环境。
func (e *Environment) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	e.Code = strings.TrimSpace(e.Code)
	e.AppID = strings.TrimSpace(e.AppID)
	e.Description = strings.TrimSpace(e.Description)
	if e.Name == "" {
		return NewValidationError("name", "环境名称不能为空")
	}
	if e.Code == "" {
		return NewValidationError("code", "环境编码不能为空")
	}
	if !envCodes[e.Code] {
		return NewValidationError("code", "环境编码不合法")
	}
	if e.AppID == "" {
		return NewValidationError("app_id", "所属应用不能为空")
	}
	if e.Status == "" {
		e.Status = EnvActive
	}
	if e.Status != EnvActive && e.Status != EnvInactive {
		return NewValidationError("status", "环境状态不合法")
	}
	return nil
}

// EnvironmentFilter 环境筛选条件。
type EnvironmentFilter struct {
	AppID  string
	Status string
}

// Match 判断环境是否命中筛选条件。
func (f EnvironmentFilter) Match(e *Environment) bool {
	if f.AppID != "" && e.AppID != f.AppID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
