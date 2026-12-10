package log_test

import (
	"bytes"
	"log"
	"testing"

	projectlog "git.overspace/utils/log"
)

func TestErrorLogUsesErrorOutput(t *testing.T) {
	var errors, messages bytes.Buffer
	logger := projectlog.New(log.New(&errors, "", 0), log.New(&messages, "", 0))
	projectlog.ErrorLog(logger).Print("adapter error")
	if got, want := errors.String(), "adapter error\n"; got != want {
		t.Errorf("error output = %q, want %q", got, want)
	}
	if got := messages.String(); got != "" {
		t.Errorf("print output = %q, want no output", got)
	}
}

func TestErrorLogUsesDefaultForNil(t *testing.T) {
	var errors bytes.Buffer
	standard := log.Default()
	writer, flags, prefix := standard.Writer(), standard.Flags(), standard.Prefix()
	t.Cleanup(func() {
		standard.SetOutput(writer)
		standard.SetFlags(flags)
		standard.SetPrefix(prefix)
	})
	standard.SetOutput(&errors)
	standard.SetFlags(0)
	standard.SetPrefix("standard: ")
	projectlog.ErrorLog(nil).Print("default error")
	if got, want := errors.String(), "standard: default error\n"; got != want {
		t.Errorf("default log output = %q, want %q", got, want)
	}
}

func TestErrorLogRespectsDisabledErrorChannel(t *testing.T) {
	var messages bytes.Buffer
	logger := projectlog.New(nil, log.New(&messages, "", 0))
	projectlog.ErrorLog(logger).Print("ignored")
	if got := messages.String(); got != "" {
		t.Errorf("print output = %q, want no output", got)
	}
}
