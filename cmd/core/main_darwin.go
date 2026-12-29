// The session process is unprivileged. EOF from the UI cancels it even
// when the window process was force-quit and no button callback ran.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/alexus282/ByeByeRKN-macOS/catalog"
	"github.com/alexus282/ByeByeRKN-macOS/engine"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/store"
	"golang.org/x/sys/unix"
)

func main() {
	if err := run(); err != nil {
		json.NewEncoder(os.Stdout).Encode(engine.Event{State: "error", Text: err.Error()})
		os.Exit(1)
	}
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Dir(exe)
	psi := filepath.Join(dir, "psiphon")
	if len(os.Args) == 2 && os.Args[1] == "--check" {
		cmd := exec.Command(psi, "-v")
		cmd.Stdout = os.Stdout
		if err := cmd.Run(); err != nil {
			return err
		}
		return unix.Access(filepath.Join(dir, "byebyerkn-net"), unix.X_OK)
	}
	// Exercise the real signed client and launchd handshake. This path
	// cannot request a password, register a device or create a tunnel.
	if os.Geteuid() != 0 && len(os.Args) == 2 && os.Args[1] == "--check-helper" {
		n := &network{}
		defer n.close()
		return n.connectService(context.Background())
	}
	if os.Geteuid() == 0 || len(os.Args) != 2 || os.Args[1] != "--session" {
		return errors.New("Запустите ByeByeRKN.app от своего имени")
	}
	signal.Ignore(syscall.SIGPIPE)
	ctx, quit := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer quit()
	net := &network{bin: dir}
	defer net.close()
	serveSessions(ctx, os.Stdin, os.Stdout, func(session context.Context, request protocol.SessionRequest, emit func(protocol.Event)) error {
		return startVPN(session, request, emit, net, psi)
	})
	return nil
}

func startVPN(ctx context.Context, request protocol.SessionRequest, emit func(protocol.Event), net *network, psi string) error {
	options, prefs := request.Options, request.Settings
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(filepath.Dir(path), "session.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB) != nil {
		return errors.New("Другое окно ByeByeRKN уже подключается")
	}
	s, err := store.Open(path)
	if err != nil {
		return fmt.Errorf("ошибка чтения настроек: %w", err)
	}
	cache := catalog.CachePath(filepath.Dir(path))
	catalog.LoadCache(cache)
	go catalog.Refresh(ctx, cache)
	// Psiphon handles transparent DNS itself at the configured virtual address.
	dns := prefs.DNS
	if options.Provider == "psiphon" || dns == "" {
		dns = "CLOUDFLARE"
	}
	net.dns = dns
	net.language = request.Language
	net.allowTemporary = request.AllowTemporary
	net.emit = emit
	defer func() { net.emit = nil }()
	r := engine.Runner{Options: options, Settings: prefs, Store: s, Network: net, PsiphonPath: psi, Emit: emit}
	return r.Run(ctx)
}
