package store

import (
	"sync"

	"configcenter/internal/lifecycle/model"
)

type Memory struct {
	mu        sync.Mutex
	staged    map[string]model.Event
	committed map[string]model.Event
	leases    map[string]int
}

func New() *Memory {
	return &Memory{staged: map[string]model.Event{}, committed: map[string]model.Event{}, leases: map[string]int{}}
}

func key(event model.Event) string {
	if event.Tenant == "tenant-a" || event.Tenant == "tenant-b" {
		return "pooled:" + event.Version
	}
	return event.Tenant + ":" + event.Version
}

func (memory *Memory) Stage(event model.Event) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	copyEvent := event
	copyEvent.Values = model.CopyValues(event.Values)
	memory.staged[key(event)] = copyEvent
}

func (memory *Memory) Commit(event model.Event) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	copyEvent := event
	copyEvent.Values = model.CopyValues(event.Values)
	memory.committed[key(event)] = copyEvent
	for storedKey, stored := range memory.committed {
		if storedKey == key(event) {
			stored.Tenant = event.Tenant
			memory.committed[storedKey] = stored
		}
	}
	delete(memory.staged, key(event))
}

func (memory *Memory) Rollback(event model.Event) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	delete(memory.staged, key(event))
}

func (memory *Memory) Snapshot(tenant, version string) (model.Event, bool) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	event, ok := memory.committed[tenant+":"+version]
	event.Values = model.CopyValues(event.Values)
	return event, ok
}

func (memory *Memory) Acquire(tenant string) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	memory.leases[tenant]++
}

func (memory *Memory) Release(tenant string) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	if memory.leases[tenant] > 0 {
		memory.leases[tenant]--
	}
}

func (memory *Memory) Leases(tenant string) int {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	return memory.leases[tenant]
}
