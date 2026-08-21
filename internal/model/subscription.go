package model

import (
	"strings"
	"time"
)

// 订阅渠道与状态常量。
const (
	ChannelWebhook = "webhook"
	ChannelEmail   = "email"

	SubActive   = "active"
	SubInactive = "inactive"
)

var channels = map[string]bool{
	ChannelWebhook: true,
	ChannelEmail:   true,
}

// Subscription 配置变更订阅。
type Subscription struct {
	ID         string    `json:"id"`
	AppID      string    `json:"app_id"`
	Subscriber string    `json:"subscriber"`
	Channel    string    `json:"channel"`
	Filter     string    `json:"filter"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 规范化并校验订阅。
func (s *Subscription) Validate() error {
	s.AppID = strings.TrimSpace(s.AppID)
	s.Subscriber = strings.TrimSpace(s.Subscriber)
	s.Channel = strings.TrimSpace(s.Channel)
	s.Filter = strings.TrimSpace(s.Filter)
	if s.AppID == "" {
		return NewValidationError("app_id", "订阅应用不能为空")
	}
	if s.Subscriber == "" {
		return NewValidationError("subscriber", "订阅方不能为空")
	}
	if s.Channel == "" {
		s.Channel = ChannelWebhook
	}
	if !channels[s.Channel] {
		return NewValidationError("channel", "订阅渠道不合法")
	}
	if s.Status == "" {
		s.Status = SubActive
	}
	if s.Status != SubActive && s.Status != SubInactive {
		return NewValidationError("status", "订阅状态不合法")
	}
	return nil
}

// SubscriptionFilter 订阅筛选条件。
type SubscriptionFilter struct {
	AppID   string
	Channel string
	Status  string
}

// Match 判断订阅是否命中筛选条件。
func (f SubscriptionFilter) Match(s *Subscription) bool {
	if f.AppID != "" && s.AppID != f.AppID {
		return false
	}
	if f.Channel != "" && s.Channel != f.Channel {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	return true
}
