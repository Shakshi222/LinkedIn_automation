package connect

import (
	"time"

	"github.com/go-rod/rod"
)

func Send(page *rod.Page, profileURL string) error {
	page.MustNavigate(profileURL)
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	btns := page.MustElements("button")
	for _, btn := range btns {
		text := btn.MustText()
		if text == "Connect" {
			btn.MustClick()
			time.Sleep(1 * time.Second)

			// Send without note
			send := page.MustElementR("button", "Send")
			send.MustClick()
			time.Sleep(2 * time.Second)
			return nil
		}
	}
	return nil
}
