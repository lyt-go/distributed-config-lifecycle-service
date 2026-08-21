package model

import (
	"strings"
	"time"
)

// 发布记录状态常量。
const (
	PublishPending    = "pending"
	PublishPublishing = "publishing"
	PublishPublished  = "published"
	PublishRolledback = "rolledback"
)

var publishTransitions = map[string]map[string]bool{
	PublishPending:    {PublishPublishing: true},
	PublishPublishing: {PublishPublished: true, PublishPending: true},
	PublishPublished:  {PublishRolledback: true},
}

// PublishCanTransition 发布状态机：pending -> publishing -> published -> rolledback。
func PublishCanTransition(from, to string) bool {
	if m, ok := publishTransitions[from]; ok {
		return m[to]
	}
	return false
}

// PublishRecord 配置发布记录。
type PublishRecord struct {
	ID          string    `json:"id"`
	VersionID   string    `json:"version_id"`
	AppID       string    `json:"app_id"`
	EnvID       string    `json:"env_id"`
	Publisher   string    `json:"publisher"`
	Remark      string    `json:"remark"`
	Status      string    `json:"status"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验发布记录。
func (r *PublishRecord) Validate() error {
	r.VersionID = strings.TrimSpace(r.VersionID)
	r.AppID = strings.TrimSpace(r.AppID)
	r.EnvID = strings.TrimSpace(r.EnvID)
	r.Publisher = strings.TrimSpace(r.Publisher)
	r.Remark = strings.TrimSpace(r.Remark)
	if r.VersionID == "" {
		return NewValidationError("version_id", "关联版本不能为空")
	}
	if r.AppID == "" {
		return NewValidationError("app_id", "所属应用不能为空")
	}
	if r.EnvID == "" {
		return NewValidationError("env_id", "所属环境不能为空")
	}
	if r.Publisher == "" {
		return NewValidationError("publisher", "发布人不能为空")
	}
	if r.Status == "" {
		r.Status = PublishPending
	}
	if r.Status != PublishPending && r.Status != PublishPublishing &&
		r.Status != PublishPublished && r.Status != PublishRolledback {
		return NewValidationError("status", "发布状态不合法")
	}
	return nil
}

// PublishFilter 发布记录筛选条件。
type PublishFilter struct {
	AppID  string
	EnvID  string
	Status string
}

// Match 判断发布记录是否命中筛选条件。
func (f PublishFilter) Match(r *PublishRecord) bool {
	if f.AppID != "" && r.AppID != f.AppID {
		return false
	}
	if f.EnvID != "" && r.EnvID != f.EnvID {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	return true
}
