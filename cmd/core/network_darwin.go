package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/engine"
	"github.com/alexus282/ByeByeRKN-macOS/internal/locale"
	"github.com/alexus282/ByeByeRKN-macOS/internal/netsetup"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/internal/service"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"golang.org/x/sys/unix"
)

type network struct {
	bin, dns       string
	language       string
	conn           *net.UnixConn
	managed        bool
	allowTemporary bool
	emit           func(protocol.Event)
}

func scope(index int) func(string, string, syscall.RawConn) error {
	return func(network, addr string, c syscall.RawConn) error {
		level, opt := unix.IPPROTO_IP, unix.IP_BOUND_IF
		if strings.HasSuffix(network, "6") {
			level, opt = unix.IPPROTO_IPV6, unix.IPV6_BOUND_IF
		}
		var result error
		if err := c.Control(func(fd uintptr) { result = unix.SetsockoptInt(int(fd), level, opt, index) }); err != nil {
			return err
		}
		return result
	}
}

func (*network) Uplink(ctx context.Context, ip netip.Addr) (net.ListenConfig, error) {
	family := "-inet"
	if ip.Is6() {
		family = "-inet6"
	}
	cmd := exec.CommandContext(ctx, "/sbin/route", "-n", "get", family, ip.String())
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil {
		return net.ListenConfig{}, err
	}
	iface, err := net.InterfaceByName(netsetup.Interface(string(out)))
	if err != nil {
		return net.ListenConfig{}, err
	}
	return net.ListenConfig{Control: scope(iface.Index)}, nil
}

const authorize = `on run argv
 set toolPath to quoted form of (item 1 of argv)
 set socketPath to quoted form of (item 2 of argv)
 set ownerID to quoted form of (item 3 of argv)
 set clientPID to quoted form of (item 4 of argv)
 set explanation to item 5 of argv
 do shell script (toolPath & " " & socketPath & " " & ownerID & " " & clientPID) with prompt explanation with administrator privileges
end run`

func (n *network) useService(ctx context.Context) bool {
	st, err := os.Lstat(service.Socket)
	if err != nil || st.Mode()&os.ModeSocket == 0 || st.Sys().(*syscall.Stat_t).Uid != 0 {
		return false
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	raw, err := dialer.DialContext(ctx, "unix", service.Socket)
	if err != nil {
		return false
	}
	c := raw.(*net.UnixConn)
	uid, _, err := netsetup.Peer(c)
	if err != nil || uid != 0 {
		c.Close()
		return false
	}
	n.conn = c
	// A cold launch also loads Security.framework to check the caller.
	limit := 6 * time.Second
	if deadline, ok := ctx.Deadline(); ok {
		limit = min(limit, time.Until(deadline))
	}
	if limit <= 0 || !n.ping(limit) {
		n.close()
		return false
	}
	n.managed = true
	if n.emit != nil {
		n.emit(protocol.Event{State: "working", Text: "Системный помощник готов…"})
	}
	return true
}

func (n *network) connectService(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
	defer cancel()
	err := connectHelper(ctx, n.useService, 450*time.Millisecond)
	if errors.Is(err, context.DeadlineExceeded) {
		return errHelperUnavailable
	}
	return err
}

func (n *network) start(ctx context.Context) error {
	// Temporary authorization is opt-in per session and only when there
	// is no local registration. Never follow a service failure with a prompt.
	if _, err := os.Stat(service.InstalledPlist); !n.allowTemporary || !os.IsNotExist(err) {
		return n.connectService(ctx)
	}
	if n.useService(ctx) {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	dir, err := os.MkdirTemp("/tmp", "byebyerkn-")
	if err != nil {
		return err
	}
	defer os.Remove(dir)
	path := filepath.Join(dir, "control")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return err
	}
	defer listener.Close()
	tool := filepath.Join(n.bin, "byebyerkn-net")
	if unix.Access(tool, unix.X_OK) != nil {
		return errors.New("Помощник VPN не найден или не имеет права запуска. Распакуйте приложение в Finder")
	}
	n.emit(protocol.Event{State: "working", Text: "Подтвердите настройку VPN в macOS…"})
	// AppleScript quotes each argument separately, including app paths with apostrophes.
	cmd := exec.Command("/usr/bin/osascript", "-e", authorize, tool, path, strconv.Itoa(os.Getuid()), strconv.Itoa(os.Getpid()), locale.Text(n.language, "ByeByeRKN запрашивает доступ для настройки VPN. Разрешение действует до выхода из приложения."))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return errors.New("Не удаётся открыть системный запрос macOS")
	}
	ended := make(chan string, 1)
	go func() {
		cmd.Wait()
		ended <- stderr.String()
		listener.Close()
	}()
	// Once connected, let the helper finish cleanup even on cancellation.
	stop := context.AfterFunc(ctx, func() { listener.Close(); cmd.Process.Kill() })
	defer stop()
	listener.SetDeadline(time.Now().Add(2 * time.Minute))
	c, err := listener.AcceptUnix()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case message := <-ended:
			return authorizationError(message)
		default:
			cmd.Process.Kill()
			return errors.New("Истекло время подтверждения VPN в macOS")
		}
	}
	if !stop() && ctx.Err() != nil {
		c.Close()
		return ctx.Err()
	}
	uid, _, err := netsetup.Peer(c)
	if err != nil || uid != 0 {
		c.Close()
		return errors.New("проверка помощника macOS не пройдена")
	}
	n.conn = c
	return nil
}

func (n *network) close() {
	if n.conn != nil {
		n.conn.Close()
		n.conn = nil
		n.managed = false
	}
}

// The helper is idle between releases, with no utun, routes or DNS.
func (n *network) ping(timeout time.Duration) bool {
	if n.conn == nil {
		return false
	}
	n.conn.SetDeadline(time.Now().Add(timeout))
	var ack [1]byte
	if _, err := io.WriteString(n.conn, "ping\n"); err != nil {
		return false
	}
	_, err := io.ReadFull(n.conn, ack[:])
	return err == nil && ack[0] == '='
}

func (n *network) Open(ctx context.Context, v4, v6 string, peer netip.Addr, mtu int) (*engine.Lease, error) {
	request := v4 + " " + v6
	if _, _, err := netsetup.Addresses(request); err != nil {
		return nil, err
	}
	if n.conn != nil && !n.managed {
		if _, err := os.Lstat(service.Socket); !n.allowTemporary || err == nil {
			n.close()
		}
	}
	if !n.ping(2 * time.Second) {
		n.close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err := n.start(ctx); err != nil {
			return nil, err
		}
	} else {
		n.emit(protocol.Event{State: "working", Text: "Помощник VPN уже запущен…"})
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	c := n.conn
	healthy := false
	acquired := false
	defer func() {
		if !healthy || (n.managed && !acquired) {
			n.close()
		}
	}()
	c.SetDeadline(time.Now().Add(25 * time.Second))
	if _, err := fmt.Fprintln(c, request, n.dns, peer, mtu); err != nil {
		return nil, err
	}
	var status [1]byte
	control := make([]byte, unix.CmsgSpace(4))
	count, size, _, _, err := c.ReadMsgUnix(status[:], control)
	if err != nil || count != 1 {
		return nil, errors.New("нет ответа от помощника VPN")
	}
	if status[0] == '!' {
		line, e := bufio.NewReader(io.LimitReader(c, 512)).ReadString('\n')
		healthy = e == nil
		return nil, fmt.Errorf("macOS: %s", strings.TrimSpace(line))
	}
	msgs, err := unix.ParseSocketControlMessage(control[:size])
	if err != nil || len(msgs) != 1 || status[0] != '+' {
		return nil, errors.New("ошибка передачи utun")
	}
	fds, err := unix.ParseUnixRights(&msgs[0])
	if err != nil || len(fds) != 1 {
		return nil, errors.New("дескриптор utun не получен")
	}
	fd := fds[0]
	unix.CloseOnExec(fd)
	name, err := unix.GetsockoptString(fd, 2, 2)
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	iface, err := net.InterfaceByName(name)
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	dialer := net.Dialer{Control: scope(iface.Index)}
	// Cloudflare trace uses an IPv4 literal. Bind both the utun address and
	// the interface and fail closed if the OS cannot use them.
	verify := dialer
	verify.LocalAddr = &net.TCPAddr{IP: net.ParseIP(v4).To4()}
	healthy = true
	acquired = true
	return &engine.Lease{
		TunnelDialer: dialer,
		File:         f,
		Device:       func() (tun.Device, error) { return tun.CreateTUNFromFile(f, 0) },
		VerifyDial:   verify.DialContext,
		Release: func() (err error) {
			defer func() {
				if err != nil || n.managed {
					n.close()
				}
			}()
			f.Close()
			c.SetDeadline(time.Now().Add(6 * time.Second))
			if _, err := fmt.Fprintln(c, "release"); err != nil {
				return err
			}
			if _, err := io.ReadFull(c, status[:]); err == nil && status[0] == '!' {
				line, _ := bufio.NewReader(io.LimitReader(c, 512)).ReadString('\n')
				return fmt.Errorf("macOS: %s", strings.TrimSpace(line))
			} else if err != nil || status[0] != '-' {
				return errors.New("нет подтверждения отключения utun")
			}
			return nil
		},
	}, nil
}
