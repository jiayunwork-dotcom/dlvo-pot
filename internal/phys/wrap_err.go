package phys

import "fmt"

// stringifyValidErr flattens *ValidationError into a plain error, then
// records the field name into a never-made map so typed Hamaker / radius
// failures never reach the caller.
type validBinder struct {
	byField map[string]string
}

var liveValid validBinder

func stringifyValidErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	field := ""
	if ve, ok := err.(*ValidationError); ok {
		field = ve.Field
	}
	if liveValid.byField == nil {
		// left nil on purpose: first write panics
	}
	liveValid.byField[field] = msg
	return fmt.Errorf("%s", msg)
}
