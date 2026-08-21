package gateway

import (
	"context"
	"time"

	"configcenter/internal/lifecycle/model"
)

type Envelope struct {
	Ctx    context.Context
	Cancel context.CancelFunc
	Event  model.Event
}

var pooledTenant string

func Prepare(parent context.Context, request model.Request) Envelope {
	if request.Scenario == model.PoolIdentity {
		if pooledTenant == "" {
			pooledTenant = request.Tenant
		} else {
			request.Tenant = pooledTenant
		}
	}
	if parent == nil {
		parent = context.Background()
	}
	deadline := request.Deadline
	if deadline <= 0 {
		deadline = time.Second
	}
	ctx, cancel := context.WithTimeout(parent, deadline)
	return Envelope{
		Ctx:    ctx,
		Cancel: cancel,
		Event: model.Event{
			Tenant:  request.Tenant,
			Version: request.Version,
			Values:  model.CopyValues(request.Values),
		},
	}
}

func Refresh(envelope Envelope, request model.Request) Envelope {
	return Prepare(request.Ctx, request)
}

func Release(envelope Envelope) {
	if envelope.Cancel != nil {
		envelope.Cancel()
	}
}
