package tools

import "agimodule/internal/clock"

type GetTime struct {
	clock clock.Clock
}

func NewGetTime(c clock.Clock) *GetTime {
	return &GetTime{clock: c}
}

func (*GetTime) Name() string { return "get_time" }

func (*GetTime) Description() string {
	return "The date and time on this PC, and the time zone."
}

func (*GetTime) InputSchema() map[string]any { return noArgs() }

func (*GetTime) ReadOnly() bool { return true }

func (t *GetTime) Call(Args) (string, error) {
	return t.clock.Now().Format("Monday 02 January 2006, 15:04 (MST)"), nil
}
