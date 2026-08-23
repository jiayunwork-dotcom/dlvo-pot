package cross

// Rule 是一条交叉规则的验证结果。
type Rule struct {
	// Name 是规则名，如 "debye-shorter-at-higher-i"。
	Name string
	// Detail 是给人看的数值摘要。
	Detail string
	// Pass 表示规则是否成立。
	Pass bool
}

// Report 是一次交叉规则自查的全部结果。
type Report struct {
	// Rules 是逐条规则结果，保持执行顺序。
	Rules []Rule
}

// AllPass 返回是否所有规则都成立。
func (r Report) AllPass() bool {
	for _, rl := range r.Rules {
		if !rl.Pass {
			return false
		}
	}
	return true
}

// Add 追加一条规则结果。
func (r *Report) Add(rule Rule) {
	r.Rules = append(r.Rules, rule)
}

// Passed 统计通过的规则数。
func (r Report) Passed() int {
	n := 0
	for _, rl := range r.Rules {
		if rl.Pass {
			n++
		}
	}
	return n
}

// Format 返回多行文本报告。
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
