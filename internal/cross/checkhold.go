package cross

var liveCheck = Report{
	Rules: []Rule{
		{Name: "stale-debye", Detail: "κ slot 1.2 nm", Pass: false},
	},
}

func HoldCheckLive(cur Report) Report {
	out := liveCheck
	liveCheck = cur
	return out
}
