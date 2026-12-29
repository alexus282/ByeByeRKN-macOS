package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

// One process per running UI, one active VPN at a time. Only the inherited
// pipe can start a session. EOF (including a UI crash) tears down everything.
type runSession func(context.Context, protocol.SessionRequest, func(protocol.Event)) error

func serveSessions(parent context.Context, in io.Reader, out io.Writer, run runSession) {
	ctx, quit := context.WithCancel(parent)
	defer quit()
	commands := make(chan protocol.SessionRequest)
	go func() {
		defer quit()
		scanner := bufio.NewScanner(in)
		scanner.Buffer(make([]byte, 1024), 4096)
		for scanner.Scan() {
			var cmd protocol.SessionRequest
			if json.Unmarshal(scanner.Bytes(), &cmd) != nil || !cmd.Valid() {
				return
			}
			select {
			case commands <- cmd:
			case <-ctx.Done():
				return
			}
		}
	}()
	events := json.NewEncoder(out)
	emit := func(e protocol.Event) {
		if events.Encode(e) != nil {
			quit()
		}
	}
	var done chan error
	var cancel context.CancelFunc
	for {
		select {
		case <-ctx.Done():
			if done != nil {
				cancel()
				<-done
			}
			return
		case cmd := <-commands:
			if cmd.Stop {
				if cancel != nil {
					cancel()
				}
				continue
			}
			if done != nil || ctx.Err() != nil {
				continue
			}
			done, cancel = launchSession(ctx, cmd, run, emit)
		case err := <-done:
			cancel()
			cancel = nil
			done = nil
			if err != nil && !errors.Is(err, context.Canceled) {
				emit(protocol.Event{State: "error", Text: err.Error()})
			} else {
				emit(protocol.Event{State: "idle"})
			}
		}
	}
}

// Map stable error codes to short messages. AppleScript stderr can include
// local paths and account names, so never forward it verbatim to the UI.
func authorizationError(message string) error {
	switch {
	case strings.Contains(message, "(-128)"), strings.Contains(message, "(-60006)"):
		return errors.New("Запрос доступа отменён. Для подключения подтвердите запрос macOS")
	case strings.Contains(message, "(-60005)"):
		return errors.New("macOS отказала в доступе. Нужны права администратора")
	case strings.Contains(message, "(126)"), strings.Contains(message, "(137)"), strings.Contains(message, "Operation not permitted"):
		return errors.New("macOS заблокировала помощник VPN. Проверьте «Конфиденциальность и безопасность»")
	case strings.Contains(message, "(127)"):
		return errors.New("Помощник VPN не найден. Распакуйте приложение в Finder")
	default:
		return errors.New("Помощник VPN не запустился. Проверьте установку и разрешения macOS")
	}
}

func launchSession(ctx context.Context, cmd protocol.SessionRequest, run runSession, emit func(protocol.Event)) (chan error, context.CancelFunc) {
	session, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { defer cancel(); done <- run(session, cmd, emit) }()
	return done, cancel
}
