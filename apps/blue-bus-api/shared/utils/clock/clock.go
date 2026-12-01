// Package clock abstracts time so it can be faked in tests.
package clock

import "time"

// Clock returns the current time.
type Clock func() time.Time

// Real returns a Clock backed by time.Now.
func Real() Clock { return time.Now }
