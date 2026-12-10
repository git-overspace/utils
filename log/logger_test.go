package log_test

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	projectlog "git.overspace/utils/log"
)

var _ projectlog.PrintLogger = (*log.Logger)(nil)

func TestNewRoutesMessages(t *testing.T) {
	var errors, messages bytes.Buffer
	logger := projectlog.New(log.New(&errors, "", 0), log.New(&messages, "", 0))
	logger.Error("error ", 1)
	logger.Errorln("error", 2)
	logger.Errorf("error %d", 3)
	logger.Print("message ", 1)
	logger.Println("message", 2)
	logger.Printf("message %d", 3)
	if got, want := errors.String(), "error 1\nerror 2\nerror 3\n"; got != want {
		t.Errorf("error output = %q, want %q", got, want)
	}
	if got, want := messages.String(), "message 1\nmessage 2\nmessage 3\n"; got != want {
		t.Errorf("print output = %q, want %q", got, want)
	}
}

func TestNewOptionalOutputs(t *testing.T) {
	t.Run("no error output", func(t *testing.T) {
		var messages bytes.Buffer
		logger := projectlog.New(nil, log.New(&messages, "", 0))
		logger.Error("ignored")
		logger.Errorln("ignored")
		logger.Errorf("%s", "ignored")
		logger.Print("message")
		if got, want := messages.String(), "message\n"; got != want {
			t.Errorf("print output = %q, want %q", got, want)
		}
	})
	t.Run("no print output", func(t *testing.T) {
		var errors bytes.Buffer
		logger := projectlog.New(log.New(&errors, "", 0), nil)
		logger.Print("ignored")
		logger.Println("ignored")
		logger.Printf("%s", "ignored")
		logger.Error("error")
		if got, want := errors.String(), "error\n"; got != want {
			t.Errorf("error output = %q, want %q", got, want)
		}
	})
}

func TestSafePreservesConfiguredLogger(t *testing.T) {
	logger := projectlog.New(nil, nil)
	if got := projectlog.Safe(logger); got != logger {
		t.Error("Safe replaced a non-nil logger")
	}
}

func TestDefaultAndSafeUseProcessStreams(t *testing.T) {
	dir := t.TempDir()
	stdout, err := os.CreateTemp(dir, "stdout-")
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()
	stderr, err := os.CreateTemp(dir, "stderr-")
	if err != nil {
		t.Fatal(err)
	}
	defer stderr.Close()

	oldStdout, oldStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout, stderr
	defer func() { os.Stdout, os.Stderr = oldStdout, oldStderr }()

	logger := projectlog.Default()
	logger.Print("default message")
	logger.Error("default error")
	fallback := projectlog.Safe(nil)
	fallback.Print("discarded message")
	fallback.Error("fallback error")

	for _, output := range []struct {
		name string
		file *os.File
		want []string
	}{
		{"stdout", stdout, []string{"default message"}},
		{"stderr", stderr, []string{"default error", "fallback error"}},
	} {
		data, err := os.ReadFile(output.file.Name())
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
		if len(lines) != len(output.want) {
			t.Errorf("%s = %q, want one line for each of %q", output.name, data, output.want)
			continue
		}
		for i, message := range output.want {
			if !strings.HasSuffix(lines[i], " "+message) {
				t.Errorf("%s line %d = %q, want message %q", output.name, i+1, lines[i], message)
			}
		}
	}
}
