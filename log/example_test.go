package log_test

import (
	"bytes"
	"fmt"
	"log"
	"os"

	projectlog "git.overspace/utils/log"
)

func ExampleNew() {
	var diagnostics bytes.Buffer
	logger := projectlog.New(log.New(&diagnostics, "", 0), log.New(os.Stdout, "", 0))
	logger.Print("service started")
	logger.Errorf("retry %d failed", 1)
	fmt.Printf("Diagnostics: %s", diagnostics.String())

	// Output:
	// service started
	// Diagnostics: retry 1 failed
}
