package agent

// Logging connection problems without repeating them.

import "log/slog"

// problemLog writes a problem once, not on every attempt, and says when it is over.
type problemLog struct{ last string }

func (p *problemLog) note(err error) {
	text := ""
	if err != nil {
		text = err.Error()
	}
	switch {
	case text != "" && text != p.last:
		slog.Warn("no connection to the control host; traffic flows with the last settings", "err", err)
	case text == "" && p.last != "":
		slog.Info("connected to the control host again")
	}
	p.last = text
}
