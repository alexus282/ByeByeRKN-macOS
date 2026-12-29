package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Reuse only this authenticated local stream. Each operation must release
// its utun, DNS and scoped route before acknowledging a disconnect.
func serveControl(c io.ReadWriter, handle func(*bufio.Scanner, string) error) {
	input := bufio.NewScanner(c)
	input.Buffer(make([]byte, 128), 256)
	for input.Scan() {
		if input.Text() == "ping" {
			if _, err := c.Write([]byte{'='}); err != nil {
				return
			}
			continue
		}
		if err := handle(input, input.Text()); err != nil {
			if _, err := fmt.Fprintln(c, "!"+strings.Join(strings.Fields(err.Error()), " ")); err != nil {
				return
			}
			continue
		}
		if _, err := c.Write([]byte{'-'}); err != nil {
			return
		}
	}
}
