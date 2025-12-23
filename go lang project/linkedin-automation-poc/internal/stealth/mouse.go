package stealth

import (
	"math"
	"time"

	"github.com/go-rod/rod"
)

func HumanMove(page *rod.Page, x1, y1, x2, y2 float64) {
	steps := 30

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		x := x1 + (x2-x1)*t
		y := y1 + (y2-y1)*math.Sin(t*math.Pi)

		page.MustEval(`(x, y) => {
			const event = new MouseEvent("mousemove", {
				clientX: x,
				clientY: y,
				bubbles: true
			});
			document.dispatchEvent(event);
		}`, x, y)

		time.Sleep(10 * time.Millisecond)
	}
}
