package auth

import (
	"errors"
	"os"
	"time"

	"github.com/go-rod/rod"
)

// Login handles both normal login & "Welcome back" flow
func Login(page *rod.Page) error {
	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("LINKEDIN_EMAIL or LINKEDIN_PASSWORD not set")
	}

	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()
	time.Sleep(2 * time.Second)

	// ---------- CASE 1: Full login page (email + password) ----------
	if ok, _, _ := page.Has(`input[name="session_key"]`); ok {
		page.MustElement(`input[name="session_key"]`).MustInput(email)
		page.MustElement(`input[name="session_password"]`).MustInput(password)
		page.MustElement(`button[type="submit"]`).MustClick()
		return waitForLogin(page)
	}

	// ---------- CASE 2: Welcome back page (password only) ----------
	if ok, _, _ := page.Has(`input[type="password"]`); ok {
		page.MustElement(`input[type="password"]`).MustInput(password)
		page.MustElement(`button[type="submit"]`).MustClick()
		return waitForLogin(page)
	}

	return errors.New("unknown LinkedIn login screen (captcha / checkpoint likely)")
}

// Wait until login succeeds or checkpoint appears
func waitForLogin(page *rod.Page) error {
	time.Sleep(3 * time.Second)

	// Success condition
	if page.MustInfo().URL != "https://www.linkedin.com/login" {
		return nil
	}

	// Failure conditions
	if page.MustHas("input[name='pin']") {
		return errors.New("2FA required")
	}

	if page.MustHas("iframe[src*='captcha']") {
		return errors.New("captcha detected")
	}

	return errors.New("login failed")
}
