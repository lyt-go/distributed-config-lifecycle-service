package store

import (
	"testing"

	"configcenter/internal/model"
)

func TestApplicationCRUD(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Application{ID: "app1", Code: "order-service", Name: "订单服务"}
	if err := s.CreateApplication(a); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateApplication(&model.Application{ID: "app2", Code: "order-service", Name: "重复"}); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	got, err := s.GetApplication("app1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "订单服务" {
		t.Fatalf("unexpected name %q", got.Name)
	}
	byCode, err := s.GetApplicationByCode("order-service")
	if err != nil || byCode.ID != "app1" {
		t.Fatalf("get by code: %v", err)
	}
	got.Name = "订单服务(改)"
	if err := s.UpdateApplication(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteApplication("app1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetApplication("app1"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestEnvironmentAndConfigItem(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Environment{ID: "env1", AppID: "app1", Code: "dev", Name: "开发"}
	if err := s.CreateEnvironment(e); err != nil {
		t.Fatalf("create env: %v", err)
	}
	if err := s.CreateEnvironment(&model.Environment{ID: "env2", AppID: "app1", Code: "dev", Name: "dup"}); err != ErrConflict {
		t.Fatalf("want env conflict, got %v", err)
	}
	c := &model.ConfigItem{ID: "c1", AppID: "app1", EnvID: "env1", Key: "db.host"}
	if err := s.CreateConfigItem(c); err != nil {
		t.Fatalf("create config: %v", err)
	}
	if err := s.CreateConfigItem(&model.ConfigItem{ID: "c2", AppID: "app1", EnvID: "env1", Key: "db.host"}); err != ErrConflict {
		t.Fatalf("want config conflict, got %v", err)
	}
	if len(s.ListConfigItems()) != 1 {
		t.Fatalf("want 1 config item")
	}
}

func TestVersionAndPublishAndSubscription(t *testing.T) {
	s := NewMemoryStore()
	v := &model.ConfigVersion{ID: "v1", AppID: "app1", EnvID: "env1", VersionNo: "1.0.0"}
	if err := s.CreateConfigVersion(v); err != nil {
		t.Fatalf("create version: %v", err)
	}
	if err := s.CreateConfigVersion(&model.ConfigVersion{ID: "v2", AppID: "app1", EnvID: "env1", VersionNo: "1.0.0"}); err != ErrConflict {
		t.Fatalf("want version conflict, got %v", err)
	}
	r := &model.PublishRecord{ID: "p1", VersionID: "v1", AppID: "app1", EnvID: "env1", Publisher: "tester"}
	if err := s.CreatePublishRecord(r); err != nil {
		t.Fatalf("create publish: %v", err)
	}
	if len(s.ListPublishRecords()) != 1 {
		t.Fatalf("want 1 publish record")
	}
	sub := &model.Subscription{ID: "s1", AppID: "app1", Subscriber: "http://x"}
	if err := s.CreateSubscription(sub); err != nil {
		t.Fatalf("create subscription: %v", err)
	}
	if len(s.ListSubscriptions()) != 1 {
		t.Fatalf("want 1 subscription")
	}
}
