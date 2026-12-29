package main

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

// Exercise exactly the same ping and teardown protocol using memory only.
type memoryControl struct {
	*strings.Reader
	out strings.Builder
}

func (c *memoryControl) Write(b []byte) (int, error) { return c.out.Write(b) }

func TestHelperStaysIdleBetweenConnections(t *testing.T) {
	c := &memoryControl{Reader: strings.NewReader("first\nrelease\nping\nfail\nping\nsecond\nrelease\nping\nlast\n")}
	var active bool
	var starts, cleanups int
	serveControl(c, func(in *bufio.Scanner, cmd string) error {
		if active {
			t.Fatal("overlapping sessions")
		}
		if cmd == "fail" {
			return errors.New("failed\nsetup")
		}
		active = true
		starts++
		defer func() { active = false; cleanups++ }()
		if !in.Scan() {
			return errors.New("EOF")
		}
		if in.Text() != "release" {
			t.Fatal(in.Text())
		}
		return nil
	})
	if active || cleanups != 3 || starts != 3 || c.out.String() != "-=!failed setup\n=-=!EOF\n" {
		t.Fatal(active, starts, cleanups, c.out.String())
	}
}

func TestOversizeControlMessageRejected(t *testing.T) {
	c := &memoryControl{Reader: strings.NewReader(strings.Repeat("a", 300) + "\n")}
	serveControl(c, func(*bufio.Scanner, string) error { t.Fatal("invalid input accepted"); return nil })
}
