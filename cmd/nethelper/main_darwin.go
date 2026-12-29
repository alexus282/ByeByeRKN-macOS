// This process has no account keys and never launches a user-selected command.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/netsetup"
	"golang.org/x/sys/unix"
)

func main() {
	if os.Geteuid() != 0 {
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "--install-local" || os.Args[1] == "--remove-local") {
		if err := manageLocal(os.Args[1] == "--install-local"); err != nil {
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--service" {
		owner, err := strconv.ParseUint(os.Args[2], 10, 32)
		if err == nil {
			serveDaemon(uint32(owner))
		}
		return
	}
	if len(os.Args) != 4 {
		return
	}
	path := os.Args[1]
	if filepath.Clean(path) != path || !strings.HasPrefix(path, "/tmp/byebyerkn-") || filepath.Base(path) != "control" {
		return
	}
	expectedID, err := strconv.Atoi(os.Args[2])
	if err != nil || expectedID <= 0 {
		return
	}
	expectedPID, err := strconv.Atoi(os.Args[3])
	if err != nil || expectedPID <= 1 {
		return
	}
	c, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return
	}
	defer c.Close()
	uid, pid, err := netsetup.Peer(c)
	if err != nil || int(uid) != expectedID || pid != expectedPID {
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	handleConnection(ctx, c, false)
}

func handleConnection(ctx context.Context, c *net.UnixConn, managed bool) {
	defer context.AfterFunc(ctx, func() { c.Close() })()
	serveControl(c, func(input *bufio.Scanner, request string) error {
		if managed {
			c.SetDeadline(time.Time{})
			defer func() { c.SetDeadline(time.Now().Add(10 * time.Second)) }()
		}
		return serve(c, input, request)
	})
}

func command(path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %s", filepath.Base(path), strings.Join(strings.Fields(string(out)), " "))
	}
	return string(out), nil
}

func serve(c *net.UnixConn, input *bufio.Scanner, request string) (result error) {
	fd, err := unix.Socket(unix.AF_SYSTEM, unix.SOCK_DGRAM, 2)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	unix.CloseOnExec(fd)
	ctl := &unix.CtlInfo{}
	copy(ctl.Name[:], "com.apple.net.utun_control")
	if err := unix.IoctlCtlInfo(fd, ctl); err != nil {
		return err
	}
	if err := unix.Connect(fd, &unix.SockaddrCtl{ID: ctl.Id}); err != nil {
		return err
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		return err
	}
	name, err := unix.GetsockoptString(fd, 2, 2)
	if err != nil {
		return err
	}
	preset, unpin, err := netsetup.Prepare(name, request, command)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, unpin()) }()
	releaseDNS, err := temporaryDNS(name, preset)
	if err != nil {
		return err
	}
	defer releaseDNS()
	if _, _, err = c.WriteMsgUnix([]byte{'+'}, unix.UnixRights(fd), nil); err != nil {
		return err
	}
	if !input.Scan() || input.Text() != "release" {
		// Also take the link down if an unprivileged descriptor outlives its owner.
		command("/sbin/ifconfig", name, "down")
		return errors.New("сеанс завершён")
	}
	return nil
}
