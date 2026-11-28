package lifecycle

import (
	"context"
	"errors"
)

// ErrTimeoutExceeded означает, что контекст ожидания остановки был отменён или истёк.
var ErrTimeoutExceeded = errors.New("timeout exceeded")

// Closable описывает компонент с немедленной и плавной остановкой.
type Closable interface {
	// Close работа компонента прерывается без ожидания завершения текущих операций.
	Close() error
	// Shutdown работа компонента переводится в режим завершения работы с ожиданием завершения
	// текущих операций или отмены контекста.
	Shutdown(ctx context.Context) error
}

// LifeCycle интерфейс немедленной и плавной остановки компонентов.
type LifeCycle interface {
	// Close прерывает работу компонентов с интерфейсом [Closable] без ожидания завершения текущих операций.
	Close(components ...Closable) error
	// Shutdown работа компонентов с интерфейсом [Closable] переводится в режим завершения работы с ожиданием
	// завершения текущих операций или отмены контекста.
	Shutdown(ctx context.Context, components ...Closable) error
}
