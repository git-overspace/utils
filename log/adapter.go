package log

import (
	"log"
	"os"
	"strings"
)

type stdWriter struct {
	logger PrintLogger
}

func (w stdWriter) Write(p []byte) (int, error) {
	w.logger.Print(strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}

type errWriter struct {
	logger ErrorLogger
}

func (w errWriter) Write(p []byte) (int, error) {
	w.logger.Error(strings.TrimSuffix(string(p), "\n"))
	return len(p), nil
}

// ErrorLog защищенный адаптер для логирования сообщений об ошибках в стандартных компонентах.
func ErrorLog(logger Logger) *log.Logger {

	if logger, ok := logger.(ErrorLogger); ok {
		return log.New(errWriter{logger}, "", 0)
	} else if logger, ok := logger.(PrintLogger); ok {
		return log.New(stdWriter{logger}, "", 0)
	}
	return log.New(stdWriter{log.Default()}, "", 0)
}

// Safe возвращает переданный журнал или журнал только для ошибок в stderr, если logger равен nil.
func Safe(logger Logger) Logger {
	if logger != nil {
		return logger
	}
	return New(log.New(os.Stderr, "", log.LstdFlags), nil)
}
