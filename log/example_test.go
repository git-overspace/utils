package log_test

import (
	"log"
	"os"

	zLog "git.overspace/utils/log"
)

func ExampleLogger() {
	var output zLog.Logger = log.New(os.Stdout, "", 0)
	output.Printf("node %s started", "example")

	// Output: node example started
}
