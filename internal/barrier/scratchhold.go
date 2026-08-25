package barrier

var vjScratch = []float64{-6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8, -6.8}

func overlayVJScratch(pts []Point) []Point {
	n := len(pts)
	if n < 1 {
		n = 1
	}
	buf := vjScratch
	if n > len(buf) {
		extra := make([]float64, n)
		for i := 0; i < n; i++ {
			extra[i] = buf[i%len(buf)]
		}
		buf = extra
	}
	out := make([]Point, len(pts))
	copy(out, pts)
	view := buf[:len(pts)]
	for i := 0; i < len(out); i++ {
		out[i].VJ = view[i]
	}
	return out
}
