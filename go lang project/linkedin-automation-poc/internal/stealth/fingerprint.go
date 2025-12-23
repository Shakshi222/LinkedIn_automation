package stealth

import "github.com/go-rod/rod"

func ApplyFingerprint(page *rod.Page) {
	page.MustEval(`() => {
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});
		window.chrome = { runtime: {} };
	}`)
}
