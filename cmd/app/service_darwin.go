package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/alexus282/ByeByeRKN-macOS/internal/service"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type helperUI struct {
	daemon   id
	tool     string
	busy     chan string
	state    string
	note     string
	launch   launchConnection
	removing bool
}

func (w *window) initHelper() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	w.helper.tool = filepath.Join(filepath.Dir(exe), "byebyerkn-net")
	if _, err = os.Stat(filepath.Join(filepath.Dir(exe), "../Library/LaunchDaemons", service.PlistName)); err != nil {
		return
	}
	if _, err = purego.Dlopen("/System/Library/Frameworks/ServiceManagement.framework/ServiceManagement", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		return
	}
	w.helper.daemon = send(class("SMAppService"), "daemonServiceWithPlistName:", str(service.PlistName))
	if w.helper.daemon != 0 {
		send(w.helper.daemon, "retain")
	}
}

func (h *helperUI) status() string {
	if h.busy != nil {
		return "busy"
	}
	if h.tool != "/Applications/ByeByeRKN.app/Contents/MacOS/byebyerkn-net" {
		return "move"
	}
	if file, err := os.Lstat(h.tool); err != nil || !file.Mode().IsRegular() || file.Mode().Perm()&0111 == 0 {
		return "missing"
	}
	if previous, err := os.ReadFile(service.InstalledPlist); err == nil {
		if !bytes.Equal(previous, []byte(service.LocalPlist(uint32(os.Getuid())))) {
			return "otherUser"
		}
		if h.daemon != 0 {
			return "legacy"
		}
		old, e := os.ReadFile(service.InstalledTool)
		current, f := os.ReadFile(h.tool)
		if e != nil || f != nil || !bytes.Equal(old, current) {
			return "outdated"
		}
		if st, err := os.Lstat(service.Socket); err != nil || st.Mode()&os.ModeSocket == 0 {
			// A disabled background item isn't an application update.
			return "unavailable"
		}
		return "enabled"
	} else if !os.IsNotExist(err) {
		return "missing"
	}
	if h.daemon != 0 {
		switch send(h.daemon, "status") {
		case 1:
			return "enabled"
		case 2:
			return "approval"
		case 3:
			return "missing"
		}
	}
	return "available"
}

// macOS performs authentication. No password, path or executable comes
// from WebKit. The administrator sees the purpose before approving.
const manageScript = `on run argv
 set toolPath to quoted form of (item 1 of argv)
 set opFlag to quoted form of (item 2 of argv)
 set explanation to item 3 of argv
 do shell script (toolPath & " " & opFlag) with prompt explanation with administrator privileges
end run`

const setupKey = "helperSetupBuild"

func (w *window) helperBuild() string {
	bundle := send(class("NSBundle"), "mainBundle")
	return value(send(bundle, "objectForInfoDictionaryKey:", str("CFBundleVersion")))
}

func (w *window) rememberHelper(value string) {
	send(w.defaults, "setObject:forKey:", str(value), str(setupKey))
}

// Called once, after WebKit is ready and after the --check-ui early exit.
func (w *window) beginHelperSetup() {
	state := w.helper.status()
	tried := value(send(w.defaults, "stringForKey:", str(setupKey)))
	build := w.helperBuild()
	w.helper.launch.pending = w.prefs.AutoConnect
	if shouldInstallHelper(state, tried, build) {
		w.manageHelper("helperInstall")
		return
	}
	if state == "unavailable" {
		// At login the job may exist before its socket is ready. Allow
		// launchd the same bounded warm-up as a freshly installed service.
		w.probeHelper()
		return
	}
	if state == "enabled" && tried != build {
		w.rememberHelper(build)
	}
	w.finishHelper("", state != "enabled" && state != "available")
}

func (w *window) showHelper(note string, reveal bool) {
	h := &w.helper
	h.state, h.note = h.status(), note
	w.refreshTray()
	if !w.ready {
		return
	}
	state, _ := json.Marshal([]any{h.state, note, reveal})
	send(w.view, "evaluateJavaScript:completionHandler:", str("window.helperUpdate(..."+string(state)+")"), id(0))
}

func (w *window) finishHelper(note string, reveal bool) {
	w.showHelper(note, reveal || note != "")
	if w.helper.launch.ready(w.helper.state, note != "") && w.prefs.AutoConnect && w.input == nil && w.last.State == "idle" {
		w.execute(command{Action: "connect", Options: w.options, automatic: true})
	}
}

// Check from the bundled, unprivileged core. Sending a ping from the UI
// itself would (correctly) be rejected by the helper's signature check.
func checkHelper(tool string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if exec.CommandContext(ctx, filepath.Join(filepath.Dir(tool), "byebyerkn-core"), "--check-helper").Run() != nil {
		return "Помощник не ответил. Разрешите фоновую работу ByeByeRKN в «Объектах входа» macOS и повторите подключение."
	}
	return ""
}

func (w *window) verifyRegistration() {
	if w.helper.status() != "enabled" {
		w.finishHelper("", true)
		return
	}
	w.probeHelper()
}

func (w *window) probeHelper() {
	w.helper.busy = make(chan string, 1)
	w.showHelper("", false)
	go func(tool string, done chan string) { done <- checkHelper(tool) }(w.helper.tool, w.helper.busy)
}

func (w *window) manageHelper(action string) {
	h := &w.helper
	if action == "helperStatus" {
		if h.state == "approval" && h.status() == "enabled" {
			w.verifyRegistration()
			return
		}
		w.showHelper(h.note, false)
		return
	}
	if h.busy != nil || w.input != nil {
		return
	}
	st := h.status()
	if action == "helperApprove" && st == "approval" {
		send(class("SMAppService"), "openSystemSettingsLoginItems")
		return
	}
	install := action == "helperInstall"
	if install && st != "available" && st != "outdated" && st != "unavailable" {
		w.finishHelper("", false)
		return
	}
	if !install && (action != "helperRemove" || (st != "enabled" && st != "outdated" && st != "approval" && st != "legacy" && st != "unavailable")) {
		return
	}
	if install {
		// Record before authorization, including if the user cancels or quits.
		w.rememberHelper(w.helperBuild())
	}
	if h.daemon != 0 && st != "legacy" {
		fn := "registerAndReturnError:"
		if !install {
			fn = "unregisterAndReturnError:"
		}
		var problem id
		ok := objc.Send[bool](h.daemon, sel(fn), &problem)
		if !ok && h.status() != "approval" {
			w.finishHelper("macOS не изменила регистрацию. Проверьте объекты входа.", true)
			return
		}
		if install {
			w.verifyRegistration()
		} else {
			w.rememberHelper("removed")
			w.finishHelper("", false)
		}
		return
	}
	flag := "--install-local"
	prompt := "Установить помощник ByeByeRKN, чтобы подключать VPN без повторного ввода пароля? Он будет запускаться по запросу."
	if st == "outdated" || st == "unavailable" {
		prompt = "Обновить системный помощник ByeByeRKN для подключения VPN без повторного ввода пароля?"
	}
	if !install {
		flag = "--remove-local"
		prompt = "Удалить системный помощник ByeByeRKN? При новом запуске VPN потребуется пароль."
	}
	prompt = w.tr(prompt)
	h.busy = make(chan string, 1)
	h.removing = !install
	w.showHelper("", false)
	go func(path string, done chan string) {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", manageScript, path, flag, prompt)
		if log, err := cmd.CombinedOutput(); err != nil {
			if bytes.Contains(log, []byte("(-128)")) || bytes.Contains(log, []byte("(-60006)")) {
				if install && st == "available" {
					done <- "Установка отменена. Без помощника macOS будет запрашивать пароль после каждого запуска."
				} else {
					done <- "Действие отменено."
				}
				return
			}
			done <- "macOS не применила изменения. Проверьте права и подпись приложения."
			return
		}
		if install {
			done <- checkHelper(path)
		} else {
			done <- ""
		}
	}(h.tool, h.busy)
}

func (w *window) pollHelper() {
	if w.helper.busy != nil {
		select {
		case note := <-w.helper.busy:
			w.helper.busy = nil
			if w.helper.removing && note == "" {
				w.rememberHelper("removed")
			}
			w.helper.removing = false
			w.finishHelper(note, false)
		default:
		}
	} else if w.helper.state == "approval" && w.helper.daemon != 0 && send(w.helper.daemon, "status") != 2 {
		w.verifyRegistration()
	}
}
