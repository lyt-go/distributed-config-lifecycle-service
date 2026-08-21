package service

import "configcenter/internal/model"

// Overview 全局统计信息。
type Overview struct {
	Applications       int            `json:"applications"`
	Environments       int            `json:"environments"`
	ConfigItems        int            `json:"config_items"`
	ConfigItemsByType  map[string]int `json:"config_items_by_type"`
	Versions           int            `json:"versions"`
	PublishedVersions  int            `json:"published_versions"`
	PublishRecords     int            `json:"publish_records"`
	PublishStatus      map[string]int `json:"publish_status"`
	Subscriptions      int            `json:"subscriptions"`
	ActiveSubscriptions int           `json:"active_subscriptions"`
}

// Overview 返回全局统计信息。
func (s *Service) Overview() *Overview {
	o := &Overview{
		ConfigItemsByType: map[string]int{},
		PublishStatus:     map[string]int{},
	}

	o.Applications = len(s.store.ListApplications())
	o.Environments = len(s.store.ListEnvironments())

	for _, c := range s.store.ListConfigItems() {
		o.ConfigItems++
		o.ConfigItemsByType[c.Type]++
	}

	for _, v := range s.store.ListConfigVersions() {
		o.Versions++
		if v.Status == model.VersionPublished {
			o.PublishedVersions++
		}
	}

	for _, r := range s.store.ListPublishRecords() {
		o.PublishRecords++
		o.PublishStatus[r.Status]++
	}

	for _, sub := range s.store.ListSubscriptions() {
		o.Subscriptions++
		if sub.Status == model.SubActive {
			o.ActiveSubscriptions++
		}
	}
	return o
}
