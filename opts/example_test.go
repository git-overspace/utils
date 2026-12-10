package opts_test

import (
	"fmt"
	"time"

	"git.overspace/utils/opts"
)

func ExampleApply() {
	type settings struct {
		address string
		timeout time.Duration
	}
	defaults := func(s *settings) {
		s.address = "127.0.0.1:8080"
		s.timeout = time.Second
	}
	withTimeout := func(timeout time.Duration) opts.Option[settings] {
		return func(s *settings) { s.timeout = timeout }
	}
	cfg := opts.Apply(defaults, withTimeout(250*time.Millisecond))
	fmt.Println(cfg.address, cfg.timeout)

	// Output: 127.0.0.1:8080 250ms
}
