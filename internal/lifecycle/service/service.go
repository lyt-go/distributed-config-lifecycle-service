package service

import (
	"context"
	"errors"
	"sync"

	"configcenter/internal/lifecycle/gateway"
	"configcenter/internal/lifecycle/model"
	"configcenter/internal/lifecycle/store"
	"configcenter/internal/lifecycle/worker"
)

type Service struct {
	Store  *store.Memory
	Runner worker.Runner
	mu     sync.Mutex
	seen   map[string]model.Result
}

func New(memory *store.Memory, sender worker.Sender) *Service {
	if sender == nil {
		return &Service{Store: memory, seen: map[string]model.Result{}}
	}
	return &Service{Store: memory, Runner: worker.Runner{Sender: sender}, seen: map[string]model.Result{}}
}

func (service *Service) Publish(parent context.Context, request model.Request) model.Result {
	envelope := gateway.Prepare(parent, request)
	defer gateway.Release(envelope)
	service.Store.Acquire(request.Tenant)
	defer service.Store.Release(request.Tenant)
	service.Store.Stage(envelope.Event)
	if !worker.Available(service.Runner.Sender) {
		return model.Result{Status: "sender unavailable", Tenant: request.Tenant}
	}
	attempts, err := service.Runner.Deliver(envelope.Ctx, envelope.Event, 3)
	if err != nil {
		service.Store.Rollback(envelope.Event)
		return model.Result{Status: err.Error(), Tenant: request.Tenant, Attempts: attempts, Stopped: errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)}
	}
	service.Store.Commit(envelope.Event)
	return model.Result{Status: "published", Tenant: request.Tenant, Values: model.CopyValues(envelope.Event.Values), Attempts: attempts, Committed: true}
}

func (service *Service) PublishOnce(parent context.Context, request model.Request) model.Result {
	key := request.Tenant + ":" + request.Version
	service.mu.Lock()
	if result, ok := service.seen[key]; ok {
		service.mu.Unlock()
		return result
	}
	service.mu.Unlock()
	result := service.Publish(parent, request)
	if result.Committed {
		service.mu.Lock()
		service.seen[key] = result
		service.mu.Unlock()
	}
	return result
}

func (service *Service) PublishSafely(parent context.Context, request model.Request) model.Result {
	envelope := gateway.Prepare(parent, request)
	defer gateway.Release(envelope)
	service.Store.Stage(envelope.Event)
	attempts, err := service.Runner.SafeDeliver(envelope.Ctx, envelope.Event)
	if err != nil {
		service.Store.Rollback(envelope.Event)
		return model.Result{Status: err.Error(), Tenant: request.Tenant, Attempts: attempts}
	}
	service.Store.Commit(envelope.Event)
	return model.Result{Status: "published", Tenant: request.Tenant, Values: model.CopyValues(envelope.Event.Values), Attempts: attempts, Committed: true}
}

func (service *Service) PublishBatch(ctx context.Context, requests []model.Request) []model.Result {
	input := make(chan model.Event, len(requests))
	for _, request := range requests {
		envelope := gateway.Prepare(ctx, request)
		input <- envelope.Event
		gateway.Release(envelope)
	}
	close(input)
	errs := worker.Drain(ctx, input, service.Runner)
	results := make([]model.Result, len(requests))
	for index, request := range requests {
		results[index] = model.Result{Tenant: request.Tenant, Status: "published", Committed: errs[index] == nil}
		if errs[index] != nil {
			results[index].Status = errs[index].Error()
		}
	}
	return results
}
