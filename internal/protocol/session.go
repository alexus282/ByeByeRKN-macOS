package protocol

import "github.com/alexus282/ByeByeRKN-macOS/internal/locale"

// Only the app and its unprivileged core see this message. The root helper
// has a separate, restricted socket protocol and never receives credentials.
type SessionRequest struct {
	Stop           bool
	AllowTemporary bool   `json:",omitempty"`
	Language       string `json:",omitempty"`
	Options
	Settings NetworkSettings
}

func (c SessionRequest) Valid() bool {
	if c.Stop {
		return c == (SessionRequest{Stop: true})
	}
	return c.Options.Valid() && c.Settings.Valid() && (c.Language == "" || locale.Valid(c.Language))
}
