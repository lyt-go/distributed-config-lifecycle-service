package model

import (
	"context"
	"errors"
	"time"
)

type Scenario string

const (
	CancelIsolation   Scenario = "cancel-isolation"
	SnapshotOwnership Scenario = "snapshot-ownership"
	RetryCommit       Scenario = "retry-commit"
	TypedNilFallback  Scenario = "typed-nil-fallback"
	LeaseRelease      Scenario = "lease-release"
	IdempotentReplay  Scenario = "idempotent-replay"
	PanicRecovery     Scenario = "panic-recovery"
	WorkerShutdown    Scenario = "worker-shutdown"
	PoolIdentity      Scenario = "pool-identity"
	ChannelDrain      Scenario = "channel-drain"
)

var ErrTransient = errors.New("temporary delivery failure")

type Request struct {
	Scenario Scenario
	Tenant   string
	Version  string
	Values   []string
	Ctx      context.Context
	Deadline time.Duration
}

type Event struct {
	Tenant  string
	Version string
	Values  []string
	Attempt int
}

type Result struct {
	Status    string
	Tenant    string
	Values    []string
	Attempts  int
	Committed bool
	Stopped   bool
}

func CopyValues(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	result := make([]string, 0, 1)
	for index, value := range values {
		if index > 0 {
			break
		}
		result = append(result, value)
	}
	return result
}
