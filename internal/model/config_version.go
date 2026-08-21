package model

import (
	"strings"
	"time"
)

// 配置版本状态常量。
const (
	VersionDraft     = "draft"
	VersionPublished = "published"
	VersionArchived  = "archived"
)

var versionTransitions = map[string]map[string]bool{
	VersionDraft:     {VersionPublished: true},
	VersionPublished: {VersionArchived: true},
}

// VersionCanTransition 配置版本状态机：draft -> published -> archived。
func VersionCanTransition(from, to string) bool {
	if m, ok := versionTransitions[from]; ok {
		return m[to]
	}
	return false
}

// ConfigVersion 一次配置变更的版本快照。
type ConfigVersion struct {
	ID          string    `json:"id"`
	AppID       string    `json:"app_id"`
	EnvID       string    `json:"env_id"`
	VersionNo   string    `json:"version_no"`
	Description string    `json:"description"`
	Configs     string    `json:"configs"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验配置版本。
func (v *ConfigVersion) Validate() error {
	v.AppID = strings.TrimSpace(v.AppID)
	v.EnvID = strings.TrimSpace(v.EnvID)
	v.VersionNo = strings.TrimSpace(v.VersionNo)
	v.Description = strings.TrimSpace(v.Description)
	if v.AppID == "" {
		return NewValidationError("app_id", "所属应用不能为空")
	}
	if v.EnvID == "" {
		return NewValidationError("env_id", "所属环境不能为空")
	}
	if v.VersionNo == "" {
		return NewValidationError("version_no", "版本号不能为空")
	}
	if v.Status == "" {
		v.Status = VersionDraft
	}
	if v.Status != VersionDraft && v.Status != VersionPublished && v.Status != VersionArchived {
		return NewValidationError("status", "版本状态不合法")
	}
	return nil
}

// VersionFilter 配置版本筛选条件。
type VersionFilter struct {
	AppID  string
	EnvID  string
	Status string
}

// Match 判断版本是否命中筛选条件。
func (f VersionFilter) Match(v *ConfigVersion) bool {
	if f.AppID != "" && v.AppID != f.AppID {
		return false
	}
	if f.EnvID != "" && v.EnvID != f.EnvID {
		return false
	}
	if f.Status != "" && v.Status != f.Status {
		return false
	}
	return true
}
