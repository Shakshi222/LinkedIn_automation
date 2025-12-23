package message

import (
	"time"

	"github.com/go-rod/rod"
)

func Send(page *rod.Page, profileURL string, msg string) error {
	page.MustNavigate(profileURL)
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	msgBtn, err := page.ElementR("button", "Message")
	if err != nil {
		return nil
	}

	msgBtn.MustClick()
	time.Sleep(2 * time.Second)

	box := page.MustElement(`div[role="textbox"]`)
	box.MustInput(msg)

	page.MustElementR("button", "Send").MustClick()
	time.Sleep(2 * time.Second)

	return nil
}
