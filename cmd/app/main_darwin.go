package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"structs"

	"github.com/alexus282/ByeByeRKN-macOS/internal/locale"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/store"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

//go:embed index.html style.css globe.js app.js earth.json icon.png tray/*.png language.js
var assets embed.FS

func resource(name string) string {
	data, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(data)
}

var page = strings.NewReplacer(
	"{{css}}", resource("style.css"),
	"{{strings}}", locale.WebJSON(),
	"{{language}}", resource("language.js"),
	"{{earth}}", resource("earth.json"),
	"{{globe}}", resource("globe.js"),
	"{{app}}", resource("app.js"),
	"{{icon}}", base64.StdEncoding.EncodeToString([]byte(resource("icon.png"))),
).Replace(resource("index.html"))

type rect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}
type id = objc.ID

var sel = objc.RegisterName

func send(obj id, name string, args ...any) id { return obj.Send(sel(name), args...) }
func class(name string) id                     { return id(objc.GetClass(name)) }
func str(text string) id                       { return send(class("NSString"), "stringWithUTF8String:", text) }
func value(obj id) string {
	if obj == 0 {
		return ""
	}
	return objc.Send[string](obj, sel("UTF8String"))
}

type window struct {
	app, view, defaults, win id
	controller
	helper         helperUI
	tray           tray
	ready, started bool
	mainMenu       id
	menuLanguage   string
}

func (w *window) render() {
	w.translateMenus()
	w.refreshTray()
	if !w.ready {
		return
	}
	event, _ := json.Marshal(w.displayEvent())
	choices, _ := json.Marshal(w.options)
	prefs, _ := json.Marshal(w.prefs)
	send(w.view, "evaluateJavaScript:completionHandler:", str("window.update("+string(event)+","+string(choices)+","+string(prefs)+")"), id(0))
}

func (w *window) execute(m command) {
	if m.Action == "connect" {
		if !w.started || w.helper.busy != nil || w.input != nil {
			return
		}
		// Also cover the menu bar and an approval revoked while the window was hidden.
		state := w.helper.status()
		if state != "enabled" && (m.automatic || !allowTemporary(state)) {
			w.reopen()
			w.showHelper("", true)
			return
		}
		w.allowTemporary = allowTemporary(state)
	}
	if !w.apply(m) {
		return
	}
	if m.Action == "select" || m.Action == "connect" {
		send(w.defaults, "setObject:forKey:", str(w.options.Provider), str("provider"))
		send(w.defaults, "setObject:forKey:", str(w.options.Region), str("region"))
	}
	if m.Action == "settings" {
		data, _ := json.Marshal(w.prefs)
		send(w.defaults, "setObject:forKey:", str(string(data)), str("preferencesV3"))
	}
	w.render()
}

func (w *window) message(_ id, _ objc.SEL, _ id, message id) {
	if !objc.Send[bool](send(message, "frameInfo"), sel("isMainFrame")) {
		return
	}
	body := send(message, "body")
	if !objc.Send[bool](body, sel("isKindOfClass:"), class("NSString")) {
		return
	}
	var m command
	if json.Unmarshal([]byte(value(body)), &m) != nil {
		return
	}
	if strings.HasPrefix(m.Action, "helper") {
		if w.ready {
			w.manageHelper(m.Action)
		}
		return
	}
	if m.Action == "copyLog" {
		if !w.ready || len(m.Log) > 128*1024 || !strings.HasPrefix(m.Log, "ByeByeRKN ") {
			return
		}
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			m.Log = strings.ReplaceAll(m.Log, home, "~")
		}
		board := send(class("NSPasteboard"), "generalPasteboard")
		send(board, "clearContents")
		result := "false"
		if objc.Send[bool](board, sel("setString:forType:"), str(m.Log), str("public.utf8-plain-text")) {
			result = "true"
		}
		send(w.view, "evaluateJavaScript:completionHandler:", str("window.logCopied("+result+")"), id(0))
		return
	}
	if m.Action == "ready" {
		w.ready = true
		w.render()
		if len(os.Args) == 2 && os.Args[1] == "--check-ui" {
			if w.tray.item == 0 || w.tray.button == 0 || len(w.tray.places) != len(protocol.Regions) {
				os.Exit(1)
			}
			os.Exit(0)
		}
		// WebKit can restart its renderer independently. Only the initial app
		// launch can trigger an automatic connection, never a renderer reload.
		if !w.started {
			w.started = true
			w.beginHelperSetup()
		} else {
			// A WebKit reload only refreshes the controls.
			w.showHelper(w.helper.note, false)
		}
		return
	}
	w.execute(m)
}

func (w *window) flush(_ id, _ objc.SEL, _ id) {
	w.pollHelper()
	for _, e := range w.drain() {
		if w.receive(e) {
			if e.State == "connected" && w.helper.note != "" {
				w.showHelper("", false)
			}
			w.render()
		}
	}
}

func init() { runtime.LockOSThread() }
func main() {
	for _, framework := range []string{"Cocoa", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+framework+".framework/"+framework, purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			panic(err)
		}
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	w := &window{app: send(class("NSApplication"), "sharedApplication"), defaults: send(class("NSUserDefaults"), "standardUserDefaults"), controller: controller{last: protocol.Event{State: "idle"}}}
	w.initHelper()
	w.storePath, _ = store.DefaultPath()
	w.resetPending = store.ServerResetPending(w.storePath)
	w.prefs = preferences{
		Motion:    !objc.Send[bool](w.defaults, sel("boolForKey:"), str("disableMotion")),
		ShowSpeed: objc.Send[bool](w.defaults, sel("boolForKey:"), str("showSpeed")),
	}
	saved := value(send(w.defaults, "stringForKey:", str("preferencesV3")))
	var prefs preferences
	if json.Unmarshal([]byte(saved), &prefs) == nil && prefs.NetworkSettings.Valid() {
		w.prefs = prefs
	}
	if !locale.Valid(w.prefs.Language) {
		preferred := send(class("NSLocale"), "preferredLanguages")
		var langs []string
		for i := 0; i < int(send(preferred, "count")); i++ {
			langs = append(langs, value(send(preferred, "objectAtIndex:", i)))
		}
		w.prefs.Language = locale.Preferred(langs)
	}
	w.options = protocol.Options{Provider: value(send(w.defaults, "stringForKey:", str("provider"))), Region: value(send(w.defaults, "stringForKey:", str("region")))}
	if !w.options.Valid() {
		w.options = protocol.Options{Provider: "psiphon", Region: "DE"}
	}
	send(w.app, "setActivationPolicy:", 0)
	send(w.app, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", str("NSAppearanceNameDarkAqua")))
	// WebKit is an embedded renderer for one offline document. No local HTTP server.
	var protocols []*objc.Protocol
	if handler := objc.GetProtocol("WKScriptMessageHandler"); handler != nil {
		protocols = append(protocols, handler)
	}
	delegate, err := objc.RegisterClass("ByeByeRKNDelegate", objc.GetClass("NSObject"), protocols, nil, []objc.MethodDef{
		{Cmd: sel("userContentController:didReceiveScriptMessage:"), Fn: w.message},
		{Cmd: sel("flush:"), Fn: w.flush},
		{Cmd: sel("toggleVPN:"), Fn: w.toggleVPN},
		{Cmd: sel("chooseProvider:"), Fn: w.chooseProvider},
		{Cmd: sel("chooseRegion:"), Fn: w.chooseRegion},
		{Cmd: sel("showWindow:"), Fn: w.showWindow},
		{Cmd: sel("windowShouldClose:"), Fn: w.shouldClose},
		{Cmd: sel("windowDidMiniaturize:"), Fn: func(id, objc.SEL, id) { w.visible(false) }},
		{Cmd: sel("windowDidDeminiaturize:"), Fn: func(id, objc.SEL, id) { w.visible(true) }},
		{Cmd: sel("applicationDidHide:"), Fn: func(id, objc.SEL, id) { w.visible(false) }},
		{Cmd: sel("applicationDidUnhide:"), Fn: func(id, objc.SEL, id) { w.visible(true) }},
		{Cmd: sel("applicationShouldHandleReopen:hasVisibleWindows:"), Fn: func(_ id, _ objc.SEL, _ id, _ bool) bool { w.reopen(); return false }},
		{Cmd: sel("applicationShouldTerminateAfterLastWindowClosed:"), Fn: func(id, objc.SEL, id) bool { return w.prefs.QuitOnClose || !w.hasTray() }},
		{Cmd: sel("applicationWillTerminate:"), Fn: func(id, objc.SEL, id) { w.stop() }},
		{Cmd: sel("webViewWebContentProcessDidTerminate:"), Fn: func(id, objc.SEL, id) { w.ready = false; send(w.view, "loadHTMLString:baseURL:", str(page), id(0)) }},
	})
	if err != nil {
		panic(err)
	}
	target := send(id(delegate), "new")
	send(w.app, "setDelegate:", target)
	menu := send(class("NSMenu"), "new")
	appItem := send(menu, "addItemWithTitle:action:keyEquivalent:", str("ByeByeRKN"), objc.SEL(0), str(""))
	submenu := send(class("NSMenu"), "new")
	w.mainMenu = submenu
	send(submenu, "addItemWithTitle:action:keyEquivalent:", str("Скрыть ByeByeRKN"), sel("hide:"), str("h"))
	send(submenu, "addItemWithTitle:action:keyEquivalent:", str("Закрыть окно"), sel("performClose:"), str("w"))
	send(submenu, "addItemWithTitle:action:keyEquivalent:", str("Завершить ByeByeRKN"), sel("terminate:"), str("q"))
	send(appItem, "setSubmenu:", submenu)
	send(w.app, "setMainMenu:", menu)
	frame := rect{W: 1000, H: 640}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:", frame, 7|(1<<15), 2, false)
	w.win = win
	send(win, "setDelegate:", target)
	send(win, "setTitleVisibility:", 1)
	send(win, "setTitlebarAppearsTransparent:", true)
	send(win, "setTitle:", str("ByeByeRKN"))
	send(win, "setReleasedWhenClosed:", false)
	send(win, "center")
	cfg := send(class("WKWebViewConfiguration"), "new")
	send(cfg, "setWebsiteDataStore:", send(class("WKWebsiteDataStore"), "nonPersistentDataStore"))
	send(send(cfg, "userContentController"), "addScriptMessageHandler:name:", target, str("client"))
	w.view = send(send(class("WKWebView"), "alloc"), "initWithFrame:configuration:", frame, cfg)
	send(w.view, "setNavigationDelegate:", target)
	send(win, "setContentView:", w.view)
	w.installTray(target)
	w.translateMenus()
	send(w.view, "loadHTMLString:baseURL:", str(page), id(0))
	send(class("NSTimer"), "scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:", 0.20, target, sel("flush:"), id(0), true)
	send(win, "makeKeyAndOrderFront:", id(0))
	send(w.app, "activateIgnoringOtherApps:", true)
	send(w.app, "run")
}
