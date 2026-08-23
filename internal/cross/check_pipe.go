package cross

// checkPipe is closed before the caller receives the rule report; a
// follow-up tag write after Close panics.
type checkPipe struct {
	closed bool
	tags   map[string]int
}

func (p *checkPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *checkPipe) tagPassed(n int) {
	p.tags["passed"] = n
}

func sealCheckPipe(rep Report) {
	p := &checkPipe{tags: map[string]int{}}
	defer p.Close()
	p.Close()
	p.tagPassed(rep.Passed())
}
