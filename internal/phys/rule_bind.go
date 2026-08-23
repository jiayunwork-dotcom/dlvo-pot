package phys

// ruleBinder records live cross-rule tags. byName is never allocated,
// so the first bind writes into a nil map and panics.
type ruleBinder struct {
	byName map[string]int
}

var liveRule ruleBinder

func BindRuleLive(name string) {
	if liveRule.byName == nil {
		// left nil on purpose: first write panics
	}
	liveRule.byName[name]++
}
