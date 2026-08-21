package model

import (
	"strings"
	"time"
)

// 应用状态常量。
const (
	AppActive   = "active"
	AppInactive = "inactive"
)

// Application 接入配置中心的应用。
type Application struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Owner       string    `json:"owner"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验应用。
func (a *Application) Validate() error {
	a.Name = strings.TrimSpace(a.Name)
	a.Code = strings.TrimSpace(a.Code)
	a.Owner = strings.TrimSpace(a.Owner)
	a.Description = strings.TrimSpace(a.Description)
	if a.Name == "" {
		return NewValidationError("name", "应用名称不能为空")
	}
	if a.Code == "" {
		return NewValidationError("code", "应用编码不能为空")
	}
	if a.Status == "" {
		a.Status = AppActive
	}
	if a.Status != AppActive && a.Status != AppInactive {
		return NewValidationError("status", "应用状态不合法")
	}
	return nil
}

// ApplicationFilter 应用筛选条件。
type ApplicationFilter struct {
	Status  string
	Keyword string
}

// Match 判断应用是否命中筛选条件。
func (f ApplicationFilter) Match(a *Application) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Name), k) &&
			!strings.Contains(strings.ToLower(a.Code), k) {
			return false
		}
	}
	return true
}
