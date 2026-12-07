// Package clock tells the time. Tools get a Clock instead of calling
// time.Now, so tests can give them a fixed time.
package clock

import "time"

type Clock interface {
	Now() time.Time
}

type System struct{}

func (System) Now() time.Time { return time.Now() }
