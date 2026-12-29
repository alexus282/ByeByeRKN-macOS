package main

import (
	"encoding/base64"
	"structs"

	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/ebitengine/purego/objc"
)

type tray struct {
	item, button, status, action, provider, region id
	modes, places                                  []id
	openApp, quitApp                               id
	symbol                                         string
}

func menuItem(menu, target id, title, selector string) id {
	var action objc.SEL
	if selector != "" {
		action = sel(selector)
	}
	item := send(menu, "addItemWithTitle:action:keyEquivalent:", str(title), action, str(""))
	if target != 0 {
		send(item, "setTarget:", target)
	}
	return item
}
func newMenu() id {
	menu := send(class("NSMenu"), "new")
	send(menu, "setAutoenablesItems:", false)
	return menu
}
func separator(menu id) { send(menu, "addItem:", send(class("NSMenuItem"), "separatorItem")) }

func (w *window) installTray(target id) {
	t := &w.tray
	// NSVariableStatusItemLength lets the optional rate label change width.
	t.item = send(send(class("NSStatusBar"), "systemStatusBar"), "statusItemWithLength:", float64(-1))
	if t.item == 0 {
		return
	}
	send(t.item, "retain")
	t.button = send(t.item, "button")
	menu := newMenu()
	t.status = menuItem(menu, 0, "", "")
	send(t.status, "setEnabled:", false)
	t.action = menuItem(menu, target, "Подключить", "toggleVPN:")
	separator(menu)
	t.provider = menuItem(menu, 0, "Режим", "")
	providers := newMenu()
	for i, name := range []string{"WARP", "Psiphon через WARP"} {
		item := menuItem(providers, target, name, "chooseProvider:")
		send(item, "setTag:", i)
		t.modes = append(t.modes, item)
	}
	send(t.provider, "setSubmenu:", providers)
	t.region = menuItem(menu, 0, "Страна", "")
	locations := newMenu()
	for i, code := range protocol.Regions {
		item := menuItem(locations, target, regionName(code), "chooseRegion:")
		send(item, "setTag:", i)
		t.places = append(t.places, item)
	}
	send(t.region, "setSubmenu:", locations)
	separator(menu)
	t.openApp = menuItem(menu, target, "Открыть ByeByeRKN", "showWindow:")
	t.quitApp = menuItem(menu, w.app, "Завершить ByeByeRKN", "terminate:")
	send(t.item, "setMenu:", menu)
	w.refreshTray()
}

func check(item id, selected bool) {
	state := 0
	if selected {
		state = 1
	}
	send(item, "setState:", state)
}

func (w *window) translateMenus() {
	if w.menuLanguage == w.prefs.Language {
		return
	}
	w.menuLanguage = w.prefs.Language
	for i, title := range []string{"Скрыть ByeByeRKN", "Закрыть окно", "Завершить ByeByeRKN"} {
		send(send(w.mainMenu, "itemAtIndex:", i), "setTitle:", str(w.tr(title)))
	}
	t := &w.tray
	if t.item == 0 {
		return
	}
	send(t.openApp, "setTitle:", str(w.tr("Открыть ByeByeRKN")))
	send(t.quitApp, "setTitle:", str(w.tr("Завершить ByeByeRKN")))
	send(t.modes[1], "setTitle:", str(w.tr("Psiphon через WARP")))
	for i, item := range t.places {
		send(item, "setTitle:", str(w.tr(regionName(protocol.Regions[i]))))
	}
}

func (w *window) refreshTray() {
	t := &w.tray
	if t.item == 0 {
		return
	}
	m := w.menuState()
	if m.symbol != t.symbol {
		icon := menuIcon(m.symbol)
		send(t.button, "setImage:", icon)
		opacity := 0.56
		if m.symbol == "checkmark.shield.fill" {
			opacity = 1
		} else if m.symbol != "shield" {
			opacity = .76
		}
		send(t.button, "setAlphaValue:", opacity)
		send(icon, "release")
		send(t.button, "setImagePosition:", 2)
		t.symbol = m.symbol
	}
	send(t.button, "setTitle:", str(m.speed))
	hint := m.status
	if w.last.State == "error" {
		hint = w.tr(w.last.Text)
	}
	send(t.button, "setToolTip:", str("ByeByeRKN · "+hint))
	send(t.status, "setTitle:", str(m.status))
	send(t.action, "setTitle:", str(m.action))
	send(t.action, "setEnabled:", m.canToggle && w.started && w.helper.busy == nil)
	psi := w.options.Provider == "psiphon"
	provider := "WARP"
	if psi {
		provider = "Psiphon"
	}
	send(t.provider, "setTitle:", str(w.tr("Режим")+" · "+provider))
	send(t.provider, "setEnabled:", m.canSelect)
	send(t.region, "setHidden:", !psi)
	send(t.region, "setTitle:", str(w.tr("Страна")+" · "+w.tr(regionName(w.options.Region))))
	send(t.region, "setEnabled:", m.canSelect)
	check(t.modes[0], !psi)
	check(t.modes[1], psi)
	for i, item := range t.places {
		check(item, protocol.Regions[i] == w.options.Region)
	}
}

func (w *window) toggleVPN(_ id, _ objc.SEL, _ id) {
	action := "connect"
	if w.input != nil {
		action = "stop"
	}
	w.execute(command{Action: action, Options: w.options})
}
func (w *window) chooseProvider(_ id, _ objc.SEL, sender id) {
	o := w.options
	if send(sender, "tag") == 1 {
		o.Provider = "psiphon"
	} else {
		o.Provider = "warp"
	}
	w.execute(command{Action: "select", Options: o})
}
func (w *window) chooseRegion(_ id, _ objc.SEL, sender id) {
	i := int(send(sender, "tag"))
	if i < 0 || i >= len(protocol.Regions) || w.options.Provider != "psiphon" {
		return
	}
	o := w.options
	o.Region = protocol.Regions[i]
	w.execute(command{Action: "select", Options: o})
}

func (w *window) showWindow(_ id, _ objc.SEL, _ id) { w.reopen() }
func (w *window) reopen() {
	send(w.app, "unhide:", id(0))
	if objc.Send[bool](w.win, sel("isMiniaturized")) {
		send(w.win, "deminiaturize:", id(0))
	}
	send(w.win, "makeKeyAndOrderFront:", id(0))
	send(w.app, "activateIgnoringOtherApps:", true)
	w.visible(true)
}
func (w *window) visible(flag bool) {
	if !w.ready {
		return
	}
	js := "window.setVisible(false)"
	if flag {
		js = "window.setVisible(true)"
	}
	send(w.view, "evaluateJavaScript:completionHandler:", str(js), id(0))
}
func (w *window) hasTray() bool {
	return w.tray.item != 0 && w.tray.button != 0 && objc.Send[bool](w.tray.item, sel("isVisible"))
}
func (w *window) shouldClose(_ id, _ objc.SEL, _ id) bool {
	// Closing the window keeps the single session alive. Explicit Quit still
	// closes the control pipe, causing the core and its helper to shut down.
	if w.prefs.QuitOnClose || !w.hasTray() {
		return true
	}
	send(w.win, "orderOut:", id(0))
	w.visible(false)
	return false
}

// Native menu templates follow the contrast of the menu bar, independent of the window theme.
type iconSize struct {
	_    structs.HostLayout
	W, H float64
}

func menuIcon(symbol string) id {
	native := send(class("NSImage"), "imageWithSystemSymbolName:accessibilityDescription:", str(symbol), str("ByeByeRKN"))
	configClass := class("NSImageSymbolConfiguration")
	if native != 0 && objc.Send[bool](configClass, sel("respondsToSelector:"), sel("configurationWithPointSize:weight:")) &&
		objc.Send[bool](native, sel("respondsToSelector:"), sel("imageWithSymbolConfiguration:")) {
		config := send(configClass, "configurationWithPointSize:weight:", float64(16), float64(0))
		icon := send(native, "imageWithSymbolConfiguration:", config)
		if icon != 0 {
			img := send(icon, "copy")
			send(img, "setTemplate:", true)
			return img
		}
	}
	// Template mask fallback if a symbol is unavailable on this OS.
	state := "idle"
	switch symbol {
	case "checkmark.shield.fill":
		state = "connected"
	case "shield.lefthalf.filled":
		state = "working"
	case "exclamationmark.shield":
		state = "error"
	}
	bytes := base64.StdEncoding.EncodeToString([]byte(resource("tray/" + state + ".png")))
	data := send(send(class("NSData"), "alloc"), "initWithBase64EncodedString:options:", str(bytes), 0)
	img := send(send(class("NSImage"), "alloc"), "initWithData:", data)
	send(data, "release")
	send(img, "setSize:", iconSize{W: 20, H: 20})
	send(img, "setTemplate:", true)
	send(img, "setAccessibilityDescription:", str("ByeByeRKN"))
	return img
}
