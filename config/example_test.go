package config_test

import (
	"fmt"
	"time"

	"git.overspace/utils/config"
)

func ExampleDecode() {
	cfg := struct {
		Address string
		Timeout time.Duration
	}{Address: ":5080", Timeout: 2 * time.Second}
	if err := config.Decode([]byte(`{"timeout":"750ms"}`), &cfg, jsonFormat{}); err != nil {
		panic(err)
	}
	fmt.Println(cfg.Address, cfg.Timeout)
	// Output: :5080 750ms
}
