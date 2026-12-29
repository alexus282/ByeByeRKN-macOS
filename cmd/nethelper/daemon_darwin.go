package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

func activatedSocket() *net.UnixListener {
	var activate func(string, **int32, *uintptr) int32
	var free func(unsafe.Pointer)
	purego.RegisterLibFunc(&activate, purego.RTLD_DEFAULT, "launch_activate_socket")
	purego.RegisterLibFunc(&free, purego.RTLD_DEFAULT, "free")
	var fds *int32
	var count uintptr
	if activate("Control", &fds, &count) != 0 || fds == nil {
		return nil
	}
	defer free(unsafe.Pointer(fds))
	if count != 1 {
		return nil
	}
	fd := int(*fds)
	unix.CloseOnExec(fd)
	f := os.NewFile(uintptr(fd), "launchd-control")
	if f == nil {
		return nil
	}
	defer f.Close()
	listener, err := net.FileListener(f)
	if err != nil {
		return nil
	}
	l, ok := listener.(*net.UnixListener)
	if !ok {
		listener.Close()
		return nil
	}
	l.SetUnlinkOnClose(false)
	return l
}

func serveDaemon(owner uint32) {
	l := activatedSocket()
	if l == nil {
		return
	}
	defer l.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	defer context.AfterFunc(ctx, func() { l.Close() })()
	for ctx.Err() == nil {
		l.SetDeadline(time.Now().Add(40 * time.Second))
		c, err := l.AcceptUnix()
		if err != nil {
			return
		}
		if allowedClient(c, owner) {
			c.SetDeadline(time.Now().Add(12 * time.Second))
			handleConnection(ctx, c, true)
		}
		c.Close()
	}
}
