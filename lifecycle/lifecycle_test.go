package lifecycle_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"git.overspace/utils/lifecycle"
)

func TestIsShutdownTimeout(t *testing.T) {
	other := errors.New("close failed")
	for _, tt := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil"},
		{name: "deadline", err: context.DeadlineExceeded, want: true},
		{name: "named timeout", err: lifecycle.ErrTimeoutExceeded, want: true},
		{name: "wrapped timeout", err: fmt.Errorf("shutdown: %w", lifecycle.ErrTimeoutExceeded), want: true},
		{name: "joined timeouts", err: errors.Join(context.DeadlineExceeded, lifecycle.ErrTimeoutExceeded), want: true},
		{name: "nested timeouts", err: fmt.Errorf("shutdown: %w", errors.Join(context.DeadlineExceeded, fmt.Errorf("tunnel: %w", lifecycle.ErrTimeoutExceeded))), want: true},
		{name: "canceled", err: context.Canceled},
		{name: "other", err: other},
		{name: "mixed errors", err: errors.Join(context.DeadlineExceeded, other)},
		{name: "wrapped other", err: fmt.Errorf("shutdown: %w", other)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := lifecycle.IsShutdownTimeout(tt.err); got != tt.want {
				t.Fatalf("IsShutdownTimeout(%v) = %t, want %t", tt.err, got, tt.want)
			}
		})
	}
}
