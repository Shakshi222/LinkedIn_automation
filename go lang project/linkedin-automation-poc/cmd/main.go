package main

import (
	"log"
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"example.com/linkedin-automation-poc/internal/config"
	"example.com/linkedin-automation-poc/internal/connect"
	"example.com/linkedin-automation-poc/internal/message"
	"example.com/linkedin-automation-poc/internal/search"
)

func main() {
	l := launcher.New().
		Headless(false).
		Set("start-maximized", "true")

	browser := rod.New().ControlURL(l.MustLaunch()).MustConnect()
	defer browser.Close()

	page := browser.MustPage("https://www.linkedin.com")
	page.MustWaitLoad()

	log.Println("⚠️ Please login manually if required...")
	page.MustWaitLoad()

	cfg := config.Config{
		Keyword:     "Frontend Developer",
		MaxProfiles: 5,
		Message:     "Hi, I’d love to connect with you!",
	}

	profiles := search.FindProfiles(page, cfg)
	log.Println("Found profiles:", len(profiles))

	for _, p := range profiles {
		log.Println("Processing:", p)

		_ = connect.Send(page, p)
		_ = message.Send(page, p, cfg.Message)
	}

	log.Println("✅ Automation completed")
	<-make(chan os.Signal)
}
