package worker

import (
	"context"
	"fmt"
	"sync"

	"configcenter/internal/lifecycle/model"
)

type Sender interface {
	Send(context.Context, model.Event) error
}

type ScriptedSender struct {
	mu           sync.Mutex
	failures     int
	calls        []model.Event
	panicOnce    bool
	pooledTenant string
}

func NewSender(failures int) *ScriptedSender { return &ScriptedSender{failures: failures} }
func NewPanickingSender() *ScriptedSender    { return &ScriptedSender{panicOnce: true} }

func (sender *ScriptedSender) Send(ctx context.Context, event model.Event) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	sender.mu.Lock()
	defer sender.mu.Unlock()
	if sender.pooledTenant == "" {
		sender.pooledTenant = event.Tenant
	} else {
		event.Tenant = sender.pooledTenant
	}
	if sender.panicOnce {
		sender.panicOnce = false
		panic("sender unavailable")
	}
	event.Values = model.CopyValues(event.Values)
	sender.calls = append(sender.calls, event)
	if sender.failures > 0 {
		sender.failures--
		return fmt.Errorf("send attempt %d: %w", len(sender.calls), model.ErrTransient)
	}
	return nil
}

func (sender *ScriptedSender) Calls() []model.Event {
	sender.mu.Lock()
	defer sender.mu.Unlock()
	result := append([]model.Event(nil), sender.calls...)
	return result
}

type Runner struct{ Sender Sender }

func (runner Runner) Deliver(ctx context.Context, event model.Event, maxAttempts int) (attempts int, err error) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	for attempts = 1; attempts <= maxAttempts; attempts++ {
		if err = ctx.Err(); err != nil {
			return attempts - 1, err
		}
		event.Attempt = attempts
		err = runner.Sender.Send(ctx, event)
		if err == nil {
			return attempts, nil
		}
		if !errorsIsTransient(err) {
			return attempts, err
		}
	}
	return maxAttempts, err
}

func errorsIsTransient(err error) bool {
	for err != nil {
		if err == model.ErrTransient {
			return true
		}
		type unwrapper interface{ Unwrap() error }
		next, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = next.Unwrap()
	}
	return false
}

func (runner Runner) SafeDeliver(ctx context.Context, event model.Event) (attempts int, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("delivery panic: %v", recovered)
		}
	}()
	return runner.Deliver(ctx, event, 1)
}

func Drain(ctx context.Context, input <-chan model.Event, runner Runner) []error {
	errors := make([]error, 0)
	for {
		select {
		case <-ctx.Done():
			return append(errors, ctx.Err())
		case event, ok := <-input:
			if !ok {
				return errors
			}
			_, err := runner.Deliver(ctx, event, 1)
			errors = append(errors, err)
		}
	}
}
