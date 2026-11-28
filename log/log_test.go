package log_test

import (
	"bytes"
	"log"
	"testing"

	zLog "git.overspace/utils/log"
)

func TestLogger(t *testing.T) {
	var output bytes.Buffer
	var logger zLog.Logger = log.New(&output, "", 0)
	logger.Print("message ", 1)
	logger.Println("message", 2)
	logger.Printf("message %d", 3)
	if got, want := output.String(), "message 1\nmessage 2\nmessage 3\n"; got != want {
		t.Fatalf("log output = %q, want %q", got, want)
	}
}
