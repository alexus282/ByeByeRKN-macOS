package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
)

// Only the window thread starts and stops sessions. A background reader
// queues structured events, never raw subprocess diagnostics.
type session struct {
	input          io.Closer
	pipe           io.WriteCloser
	inFlight       bool
	allowTemporary bool
	mu             sync.Mutex
	queue          []protocol.Event
	stopping       bool
}

func (s *session) pushLocked(e protocol.Event) {
	if len(s.queue) > 80 {
		s.queue = s.queue[1:]
	}
	s.queue = append(s.queue, e)
}
func (s *session) drain() []protocol.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	events := s.queue
	s.queue = nil
	return events
}

// Stop one VPN without closing the UI's control channel. The OS closes
// the channel on app exit, including when the UI is killed.
type stopSession struct{ pipe io.WriteCloser }

func (p stopSession) Close() error {
	err := json.NewEncoder(p.pipe).Encode(protocol.SessionRequest{Stop: true})
	if err != nil {
		p.pipe.Close()
	}
	return err
}

func (s *session) start(o protocol.Options, settings protocol.NetworkSettings, language string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pipe == nil {
		if err := s.launchCore(); err != nil {
			return err
		}
	}
	request := protocol.SessionRequest{Options: o, Settings: settings, Language: language, AllowTemporary: s.allowTemporary}
	if err := json.NewEncoder(s.pipe).Encode(request); err != nil {
		s.pipe.Close()
		s.pipe = nil
		return err
	}
	s.inFlight = true
	s.input = stopSession{s.pipe}
	s.stopping = false
	return nil
}

func (s *session) launchCore() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "byebyerkn-core"), "--session")
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return err
	}
	if err = cmd.Start(); err != nil {
		input.Close()
		out.Close()
		return err
	}
	s.pipe = input
	go func() {
		in := bufio.NewScanner(out)
		for in.Scan() {
			var e protocol.Event
			if json.Unmarshal(in.Bytes(), &e) != nil {
				continue
			}
			s.mu.Lock()
			if s.pipe == input {
				if e.State == "error" || e.State == "idle" {
					s.inFlight = false
				}
				s.pushLocked(e)
			}
			s.mu.Unlock()
		}
		input.Close()
		cmd.Wait()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.pipe != input {
			return
		}
		s.pipe = nil
		if s.inFlight {
			s.inFlight = false
			s.pushLocked(protocol.Event{State: "error", Text: "Процесс VPN завершился. Проверьте установку приложения"})
		}
	}()
	return nil
}
func (s *session) stop() {
	if s.input != nil && !s.stopping {
		s.stopping = true
		s.input.Close()
	}
}
