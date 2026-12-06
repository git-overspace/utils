package lifecycle

import (
	"context"
	"errors"
	"sync"
)

// LifeCycle координатор немедленной и плавной остановки группы компонентов.
type LifeCycle struct {
	closeOnce sync.Once
	closeErr  error

	shutdownMu   sync.Mutex
	shutdownDone chan struct{}
	shutdownErr  error
}

// Close однократно вызывает немедленную остановку переданных компонентов.
func (c *LifeCycle) Close(closable ...Closable) error {
	c.closeOnce.Do(func() {
		errs := []error{}
		for _, closer := range closable {
			if closer != nil {
				errs = append(errs, closer.Close())
			}
		}
		c.closeErr = errors.Join(errs...)
	})
	return c.closeErr
}

// Shutdown однократно запускает плавную остановку компонентов
// и ожидает её завершения или отмены контекста.
func (c *LifeCycle) Shutdown(ctx context.Context, closable ...Closable) error {
	c.shutdownMu.Lock()
	if done := c.shutdownDone; done != nil {
		c.shutdownMu.Unlock()
		select {
		case <-done:
			return c.shutdownErr
		default:
		}
		select {
		case <-done:
			return c.shutdownErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	c.shutdownDone = make(chan struct{})
	c.shutdownMu.Unlock()

	errs := []error{}
	for _, closer := range closable {
		if closer != nil {
			errs = append(errs, closer.Shutdown(ctx))
		}
	}
	c.shutdownErr = errors.Join(errs...)
	close(c.shutdownDone)
	return c.shutdownErr
}
