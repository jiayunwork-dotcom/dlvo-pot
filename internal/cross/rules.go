package cross

type Rule struct {
	Name   string
	Detail string
	Pass   bool
}

type Report struct {
	Rules []Rule
}

func (r Report) AllPass() bool {
	for _, rl := range r.Rules {
		if !rl.Pass {
			return false
		}
	}
	return true
}

func (r *Report) Add(rule Rule) {
	r.Rules = append(r.Rules, rule)
}

func (r Report) Passed() int {
	n := 0
	for _, rl := range r.Rules {
		if rl.Pass {
			n++
		}
	}
	return n
}

func (r Report) Format() string {
	out := ""
	for _, rl := range r.Rules {
		mark := "PASS"
		if !rl.Pass {
			mark = "FAIL"
		}
		out += "[" + mark + "] " + rl.Name + ": " + rl.Detail + "\n"
	}
	return out
}
