package lifecycle

import "context"

// IsShutdownTimeout сообщает, что все причины err — context.DeadlineExceeded или ErrTimeoutExceeded.
// Учитывает обёртки и составные ошибки; для nil возвращает false.
func IsShutdownTimeout(err error) bool {
	switch err := err.(type) {
	case interface{ Unwrap() []error }:
		for _, cause := range err.Unwrap() {
			if !IsShutdownTimeout(cause) {
				return false
			}
		}
		return true
	case interface{ Unwrap() error }:
		return IsShutdownTimeout(err.Unwrap())
	default:
		return err == context.DeadlineExceeded || err == ErrTimeoutExceeded
	}
}
