package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/alexus282/ByeByeRKN-macOS/internal/locale"
	"github.com/alexus282/ByeByeRKN-macOS/internal/protocol"
	"github.com/alexus282/ByeByeRKN-macOS/store"
)

// Both the WebKit bridge and native status item run on the main thread.
type controller struct {
	storePath                 string
	resetPending, resetFailed bool
	reconnect                 bool
	session
	options protocol.Options
	last    protocol.Event
	prefs   preferences
}

type preferences struct {
	Language string
	protocol.NetworkSettings
	AutoConnect, QuitOnClose, HideIP, HideOrbits, Megabits bool
	Motion                                                 bool
	ShowSpeed                                              bool
}

type command struct {
	automatic bool // internal launch request, never supplied by WebKit
	Action    string
	Log       string
	protocol.Options
	Settings preferences
}

func (c *controller) displayEvent() protocol.Event {
	if c.resetPending {
		c.resetPending = store.ServerResetPending(c.storePath)
	}
	e := c.last
	e.ResetPending, e.ResetFailed = c.resetPending, c.resetFailed
	return e
}

func (c *controller) apply(m command) bool {
	switch m.Action {
	case "resetServer":
		c.resetFailed = store.RequestServerReset(c.storePath) != nil
		c.resetPending = !c.resetFailed
	case "stop", "reconnect":
		if m.Action == "reconnect" && c.last.State != "connected" {
			return false
		}
		if c.input == nil || c.stopping {
			return false
		}
		c.reconnect = m.Action == "reconnect"
		c.stop()
		c.last = protocol.Event{State: "stopping", Text: "Отключаю VPN…"}
	case "select", "connect":
		if c.input != nil || !m.Valid() {
			return false
		}
		c.options = m.Options
		c.last = protocol.Event{State: "idle"}
		if m.Action == "connect" {
			c.last = protocol.Event{State: "working", Text: "Запускаю VPN…"}
			if err := c.start(c.options, c.prefs.NetworkSettings, c.prefs.Language); err != nil {
				c.last = protocol.Event{State: "error", Text: "Не удалось запустить ядро VPN. Проверьте установку"}
			}
		}
	case "settings":
		if !m.Settings.NetworkSettings.Valid() || (m.Settings.Language != "" && !locale.Valid(m.Settings.Language)) {
			return false
		}
		if m.Settings.Language == "" {
			m.Settings.Language = c.prefs.Language
		}
		c.prefs = m.Settings
	default:
		return false
	}
	return true
}

func (c *controller) receive(e protocol.Event) bool {
	if e.State == "idle" || e.State == "error" {
		c.input = nil
		c.stopping = false
		restart := c.reconnect
		c.reconnect = false
		if restart && e.State == "idle" {
			return c.apply(command{Action: "connect", Options: c.options})
		}
	}
	if c.stopping {
		return false
	}
	c.last = e
	return true
}

type menuView struct {
	symbol, status, action, speed string
	canToggle, canSelect          bool
}

var regionNames = map[string]string{
	"AUTO": "Автоматически", "AT": "Австрия", "CA": "Канада", "CH": "Швейцария", "DE": "Германия",
	"FI": "Финляндия", "FR": "Франция", "GB": "Великобритания", "JP": "Япония", "NL": "Нидерланды",
	"SE": "Швеция", "SG": "Сингапур", "US": "США", "RU": "Россия", "KZ": "Казахстан", "BY": "Беларусь", "UA": "Украина",
}

func regionName(code string) string {
	if name := regionNames[code]; name != "" {
		return name
	}
	return code
}

func speedLabel(rate int64) string {
	if rate < 1024*1024 {
		return fmt.Sprintf(" ↓ %.0f КБ/с", math.Max(0, float64(rate)/1024))
	}
	return strings.ReplaceAll(fmt.Sprintf(" ↓ %.1f МБ/с", float64(rate)/(1024*1024)), ".", ",")
}

func (c *controller) tr(phrase string) string { return locale.Text(c.prefs.Language, phrase) }

func (c *controller) menuState() menuView {
	e := c.last
	m := menuView{symbol: "shield", status: "Не подключено", action: "Подключить", canToggle: !c.stopping, canSelect: c.input == nil}
	switch e.State {
	case "working":
		m.symbol = "shield.lefthalf.filled"
		m.status = e.Text
		m.action = "Отменить подключение"
	case "stopping":
		m.symbol = "shield.lefthalf.filled"
		m.status = "Отключение…"
		m.action = "Отключение…"
		m.canToggle = false
	case "connected":
		m.symbol = "checkmark.shield.fill"
		country := e.Region
		if country == "" {
			country = e.Country
		}
		m.status = "Подключено · " + regionName(country)
		m.action = "Отключить"
		if c.prefs.ShowSpeed {
			m.speed = speedLabel(e.RateDown)
			if c.prefs.Megabits {
				m.speed = strings.ReplaceAll(fmt.Sprintf(" ↓ %.1f Мбит/с", float64(e.RateDown)*8/1e6), ".", ",")
			}
		}
	case "error":
		m.symbol = "exclamationmark.shield"
		m.status = "Ошибка подключения"
		m.action = "Повторить подключение"
	}
	m.action = c.tr(m.action)
	m.status = c.tr(m.status)
	m.speed = c.tr(m.speed)
	if c.prefs.Language == "en" || c.prefs.Language == "fa" {
		m.speed = strings.ReplaceAll(m.speed, ",", ".")
	}
	return m
}
