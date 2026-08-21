package service

import (
	"testing"

	"configcenter/internal/config"
	"configcenter/internal/model"
	"configcenter/internal/store"
	"configcenter/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestPublishFlow(t *testing.T) {
	s := newTestService()
	app, err := s.CreateApplication(model.Application{Code: "order-service", Name: "订单服务"})
	if err != nil {
		t.Fatalf("create app: %v", err)
	}
	env, err := s.CreateEnvironment(model.Environment{Name: "开发", Code: model.EnvDev, AppID: app.ID})
	if err != nil {
		t.Fatalf("create env: %v", err)
	}
	_, err = s.CreateConfigItem(model.ConfigItem{Key: "db.host", Value: "127.0.0.1", AppID: app.ID, EnvID: env.ID})
	if err != nil {
		t.Fatalf("create config: %v", err)
	}
	v, err := s.CreateConfigVersion(model.ConfigVersion{AppID: app.ID, EnvID: env.ID, VersionNo: "1.0.0", Description: "首版"})
	if err != nil {
		t.Fatalf("create version: %v", err)
	}
	res, err := s.PublishVersion(v.ID, "tester")
	if err != nil {
		t.Fatalf("publish version: %v", err)
	}
	if res.Version.Status != model.VersionPublished {
		t.Fatalf("version not published: %s", res.Version.Status)
	}
	if res.Version.Configs == "" {
		t.Fatalf("version snapshot empty")
	}
	if res.Record.Status != model.PublishPending {
		t.Fatalf("record not pending: %s", res.Record.Status)
	}
	// 发布记录状态流转
	if _, err := s.StartPublish(res.Record.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := s.FinishPublish(res.Record.ID); err != nil {
		t.Fatalf("finish: %v", err)
	}
	rec, err := s.GetPublishRecord(res.Record.ID)
	if err != nil {
		t.Fatalf("get record: %v", err)
	}
	if rec.Status != model.PublishPublished {
		t.Fatalf("record not published: %s", rec.Status)
	}
	if _, err := s.RollbackPublish(res.Record.ID); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	rec, _ = s.GetPublishRecord(res.Record.ID)
	if rec.Status != model.PublishRolledback {
		t.Fatalf("record not rolledback: %s", rec.Status)
	}
}

func TestPublishWithoutConfigs(t *testing.T) {
	s := newTestService()
	app, _ := s.CreateApplication(model.Application{Code: "empty-app", Name: "空应用"})
	env, _ := s.CreateEnvironment(model.Environment{Name: "开发", Code: model.EnvDev, AppID: app.ID})
	v, _ := s.CreateConfigVersion(model.ConfigVersion{AppID: app.ID, EnvID: env.ID, VersionNo: "1.0.0"})
	res, err := s.PublishVersion(v.ID, "tester")
	if err != nil {
		t.Fatalf("publish empty version: %v", err)
	}
	if res.Version.Configs != "{}" {
		t.Fatalf("want empty snapshot, got %s", res.Version.Configs)
	}
}

func TestConfigItemFilterAndList(t *testing.T) {
	s := newTestService()
	app, _ := s.CreateApplication(model.Application{Code: "app-x", Name: "X"})
	env, _ := s.CreateEnvironment(model.Environment{Name: "开发", Code: model.EnvDev, AppID: app.ID})
	_, _ = s.CreateConfigItem(model.ConfigItem{Key: "db.host", Value: "h", AppID: app.ID, EnvID: env.ID, Type: model.ConfigTypeString})
	_, _ = s.CreateConfigItem(model.ConfigItem{Key: "db.port", Value: "3306", AppID: app.ID, EnvID: env.ID, Type: model.ConfigTypeNumber})
	items, total, err := s.ListConfigItems(model.ConfigItemFilter{AppID: app.ID}, 1, 10)
	if err != nil || total != 2 {
		t.Fatalf("filter app failed: total=%d", total)
	}
	_ = items
	items, total, _ = s.ListConfigItems(model.ConfigItemFilter{AppID: app.ID, Type: model.ConfigTypeNumber}, 1, 10)
	if total != 1 || items[0].Key != "db.port" {
		t.Fatalf("filter type failed: total=%d", total)
	}
}
