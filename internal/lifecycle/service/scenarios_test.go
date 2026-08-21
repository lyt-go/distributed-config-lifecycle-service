package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"configcenter/internal/lifecycle/model"
	"configcenter/internal/lifecycle/service"
	"configcenter/internal/lifecycle/store"
	"configcenter/internal/lifecycle/worker"
)

func request(scenario model.Scenario, tenant string, values ...string) model.Request {
	return model.Request{Scenario: scenario, Tenant: tenant, Version: "v1", Values: values, Deadline: time.Second}
}

func TestCancelIsolation(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	first := svc.Publish(cancelled, request(model.CancelIsolation, "tenant-a", "old"))
	second := svc.Publish(context.Background(), request(model.CancelIsolation, "tenant-b", "fresh"))
	if !first.Stopped || first.Committed {
		t.Fatalf("cancelled publish leaked: %+v", first)
	}
	if !second.Committed || second.Tenant != "tenant-b" {
		t.Fatalf("next publish inherited cancellation: %+v", second)
	}
	if svc.Store.Leases("tenant-a") != 0 {
		t.Fatalf("lease was not released")
	}
}

func TestSnapshotOwnership(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	values := []string{"blue", "green"}
	result := svc.Publish(context.Background(), request(model.SnapshotOwnership, "tenant-a", values...))
	values[0] = "corrupted"
	result.Values[1] = "changed"
	snapshot, ok := svc.Store.Snapshot("tenant-a", "v1")
	if !ok || strings.Join(snapshot.Values, ",") != "blue,green" {
		t.Fatalf("stored snapshot changed: %+v", snapshot)
	}
	if strings.Join(sender.Calls()[0].Values, ",") != "blue,green" {
		t.Fatalf("async payload changed")
	}
}

func TestRetryCommit(t *testing.T) {
	sender := worker.NewSender(2)
	svc := service.New(store.New(), sender)
	result := svc.Publish(context.Background(), request(model.RetryCommit, "tenant-a", "flag=on"))
	if !result.Committed || result.Attempts != 3 {
		t.Fatalf("retry did not commit once: %+v", result)
	}
	if len(sender.Calls()) != 3 {
		t.Fatalf("attempt count=%d", len(sender.Calls()))
	}
	if _, ok := svc.Store.Snapshot("tenant-a", "v1"); !ok {
		t.Fatalf("successful retry was not committed")
	}
}

func TestTypedNilFallback(t *testing.T) {
	var sender *worker.ScriptedSender
	svc := service.New(store.New(), sender)
	var result model.Result
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		result = svc.Publish(context.Background(), request(model.TypedNilFallback, "tenant-a", "safe"))
	}()
	if recovered != nil {
		t.Fatalf("typed nil sender panicked: %v", recovered)
	}
	if result.Committed || result.Status != "sender unavailable" {
		t.Fatalf("missing sender was not rejected: %+v", result)
	}
	if _, ok := svc.Store.Snapshot("tenant-a", "v1"); ok {
		t.Fatalf("failed delivery left a committed snapshot")
	}
}

func TestLeaseRelease(t *testing.T) {
	sender := worker.NewSender(3)
	svc := service.New(store.New(), sender)
	failed := svc.Publish(context.Background(), request(model.LeaseRelease, "tenant-a", "bad"))
	ok := svc.Publish(context.Background(), request(model.LeaseRelease, "tenant-a", "good"))
	if failed.Committed || !ok.Committed {
		t.Fatalf("failure polluted next publish: failed=%+v ok=%+v", failed, ok)
	}
	if svc.Store.Leases("tenant-a") != 0 {
		t.Fatalf("lease leaked after retry exhaustion")
	}
}

func TestIdempotentReplay(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	first := svc.PublishOnce(context.Background(), request(model.IdempotentReplay, "tenant-a", "one"))
	second := svc.PublishOnce(context.Background(), request(model.IdempotentReplay, "tenant-a", "two"))
	if !first.Committed || !second.Committed || len(sender.Calls()) != 1 {
		t.Fatalf("replay duplicated side effect")
	}
	if strings.Join(second.Values, ",") != "one" {
		t.Fatalf("replay returned stale replacement: %+v", second)
	}
}

func TestPanicRecovery(t *testing.T) {
	sender := worker.NewPanickingSender()
	svc := service.New(store.New(), sender)
	failed := svc.PublishSafely(context.Background(), request(model.PanicRecovery, "tenant-a", "broken"))
	if failed.Committed || !strings.Contains(failed.Status, "delivery panic") {
		t.Fatalf("panic became success: %+v", failed)
	}
	if _, ok := svc.Store.Snapshot("tenant-a", "v1"); ok {
		t.Fatalf("half initialized snapshot cached")
	}
}

func TestWorkerShutdown(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := svc.Publish(ctx, request(model.WorkerShutdown, "tenant-a", "stop"))
	if !result.Stopped || len(sender.Calls()) != 0 {
		t.Fatalf("cancelled worker continued: %+v calls=%d", result, len(sender.Calls()))
	}
	if svc.Store.Leases("tenant-a") != 0 {
		t.Fatalf("cancelled worker retained lease")
	}
}

func TestPoolIdentity(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	first := svc.Publish(context.Background(), request(model.PoolIdentity, "tenant-a", "alpha"))
	second := svc.Publish(context.Background(), request(model.PoolIdentity, "tenant-b", "beta"))
	if first.Tenant != "tenant-a" || second.Tenant != "tenant-b" {
		t.Fatalf("tenant identity crossed requests")
	}
	if sender.Calls()[1].Tenant != "tenant-b" {
		t.Fatalf("downstream inherited old tenant")
	}
}

func TestChannelDrain(t *testing.T) {
	sender := worker.NewSender(0)
	svc := service.New(store.New(), sender)
	results := svc.PublishBatch(context.Background(), []model.Request{request(model.ChannelDrain, "a", "1"), request(model.ChannelDrain, "b", "2"), request(model.ChannelDrain, "c", "3")})
	if len(results) != 3 || len(sender.Calls()) != 3 {
		t.Fatalf("batch was not drained: results=%d calls=%d", len(results), len(sender.Calls()))
	}
	for _, result := range results {
		if !result.Committed {
			t.Fatalf("batch result failed: %+v", result)
		}
	}
}
