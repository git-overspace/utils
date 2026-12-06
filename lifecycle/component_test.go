package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.overspace/utils/lifecycle"
)

type testComponent struct {
	close    func() error
	shutdown func(context.Context) error
}

func (c testComponent) Close() error                       { return c.close() }
func (c testComponent) Shutdown(ctx context.Context) error { return c.shutdown(ctx) }

func TestCloseAggregatesErrorsOnce(t *testing.T) {
	var manager lifecycle.LifeCycle
	first, second := errors.New("first close failed"), errors.New("second close failed")
	var calls atomic.Int32
	components := []lifecycle.Closable{
		testComponent{close: func() error { calls.Add(1); return first }},
		testComponent{close: func() error { calls.Add(1); return nil }},
		testComponent{close: func() error { calls.Add(1); return second }},
	}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			err := manager.Close(components...)
			if !errors.Is(err, first) || !errors.Is(err, second) {
				t.Errorf("Close() = %v; want both errors", err)
			}
		})
	}
	workers.Wait()
	if got := calls.Load(); got != 3 {
		t.Fatalf("Close calls = %d, want 3", got)
	}
}

func TestShutdownAggregatesErrorsOnce(t *testing.T) {
	var manager lifecycle.LifeCycle
	first, second := errors.New("first shutdown failed"), errors.New("second shutdown failed")
	ctx := t.Context()
	calls := 0
	components := []lifecycle.Closable{}
	for _, err := range []error{first, nil, second} {
		components = append(components, testComponent{shutdown: func(got context.Context) error {
			calls++
			if got != ctx {
				t.Error("Shutdown context changed")
			}
			return err
		}})
	}
	for range 2 {
		err := manager.Shutdown(ctx, components...)
		if !errors.Is(err, first) || !errors.Is(err, second) {
			t.Fatalf("Shutdown() = %v; want both errors", err)
		}
	}
	if calls != 3 {
		t.Fatalf("Shutdown calls = %d, want 3", calls)
	}
}

func TestShutdownConcurrentWaiterCancellation(t *testing.T) {
	var manager lifecycle.LifeCycle
	started := make(chan struct{})
	release := make(chan struct{})
	want := errors.New("shutdown failed")
	component := testComponent{shutdown: func(context.Context) error {
		close(started)
		<-release
		return want
	}}
	done := make(chan error, 1)
	go func() { done <- manager.Shutdown(t.Context(), component) }()
	t.Cleanup(func() {
		close(release)
		select {
		case err := <-done:
			if !errors.Is(err, want) {
				t.Errorf("first Shutdown() = %v, want %v", err, want)
			}
		case <-time.After(3 * time.Second):
			t.Error("first Shutdown did not finish")
		}
		if err := manager.Shutdown(t.Context(), component); !errors.Is(err, want) {
			t.Errorf("completed Shutdown() = %v, want cached error", err)
		}
	})
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("Shutdown did not start")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := manager.Shutdown(ctx, component); !errors.Is(err, context.Canceled) {
		t.Fatalf("waiting Shutdown() = %v, want context.Canceled", err)
	}
}

func TestLifeCycleEmptyComponents(t *testing.T) {
	var manager lifecycle.LifeCycle
	if err := manager.Close(); err != nil {
		t.Fatal(err)
	}
	if err := manager.Shutdown(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestLifeCycleSkipsNilComponents(t *testing.T) {
	want := errors.New("stop failed")
	component := testComponent{
		close:    func() error { return want },
		shutdown: func(context.Context) error { return want },
	}
	t.Run("Close", func(t *testing.T) {
		var manager lifecycle.LifeCycle
		if err := manager.Close(nil, component, nil); !errors.Is(err, want) {
			t.Fatalf("Close() = %v, want %v", err, want)
		}
	})
	t.Run("Shutdown", func(t *testing.T) {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Errorf("Shutdown panicked with a nil component: %v", recovered)
			}
		}()
		var manager lifecycle.LifeCycle
		if err := manager.Shutdown(t.Context(), nil, component, nil); !errors.Is(err, want) {
			t.Fatalf("Shutdown() = %v, want %v", err, want)
		}
	})
}

func TestShutdownPreservesOrderAndCachedResult(t *testing.T) {
	var manager lifecycle.LifeCycle
	var order []int
	want := errors.New("shutdown failed")
	components := []lifecycle.Closable{}
	for i := range 3 {
		components = append(components, testComponent{shutdown: func(context.Context) error {
			order = append(order, i)
			if i == 1 {
				return want
			}
			return nil
		}})
	}
	if err := manager.Shutdown(t.Context(), components...); !errors.Is(err, want) {
		t.Fatalf("Shutdown() = %v, want %v", err, want)
	}
	if len(order) != 3 || order[0] != 0 || order[1] != 1 || order[2] != 2 {
		t.Fatalf("shutdown order = %v, want [0 1 2]", order)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	unexpected := testComponent{shutdown: func(context.Context) error {
		t.Error("repeated Shutdown added a new component")
		return nil
	}}
	if err := manager.Shutdown(ctx, unexpected); !errors.Is(err, want) {
		t.Fatalf("cached Shutdown() = %v, want %v despite canceled context", err, want)
	}
}

func TestCloseDuringShutdown(t *testing.T) {
	var manager lifecycle.LifeCycle
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	component := testComponent{
		close: func() error { once.Do(func() { close(release) }); return nil },
		shutdown: func(ctx context.Context) error {
			close(started)
			select {
			case <-release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- manager.Shutdown(ctx, component) }()
	t.Cleanup(func() { component.Close(); <-done })
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("Shutdown did not start")
	}
	if err := manager.Close(component); err != nil {
		t.Fatalf("Close during Shutdown = %v", err)
	}
	if err := manager.Shutdown(ctx); err != nil {
		t.Fatalf("waiting Shutdown = %v", err)
	}
}
