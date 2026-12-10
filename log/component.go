package log

import (
	"log"
)

type component struct {
	err *log.Logger
	std *log.Logger
}

func (c *component) Error(v ...any) {
	if c.err != nil {
		c.err.Print(v...)
	}

}

func (c *component) Errorf(format string, v ...any) {
	if c.err != nil {
		c.err.Printf(format, v...)
	}
}

func (c *component) Errorln(v ...any) {
	if c.err != nil {
		c.err.Println(v...)
	}
}

func (c *component) Print(v ...any) {
	if c.std != nil {
		c.std.Print(v...)
	}
}

func (c *component) Printf(format string, v ...any) {
	if c.std != nil {
		c.std.Printf(format, v...)
	}
}

func (c *component) Println(v ...any) {
	if c.std != nil {
		c.std.Println(v...)
	}
}
