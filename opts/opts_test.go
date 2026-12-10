package opts_test

import (
	"testing"

	"git.overspace/utils/opts"
)

func TestApply(t *testing.T) {
	if got := opts.Apply[int](); got != 0 {
		t.Errorf("Apply with no options = %d, want zero", got)
	}
	if got := opts.Apply(
		func(value *int) { *value = 2 },
		func(value *int) { *value *= 3 },
	); got != 6 {
		t.Errorf("Apply in order = %d, want 6", got)
	}
}
