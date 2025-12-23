package search

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"example.com/linkedin-automation-poc/internal/config"

	"github.com/go-rod/rod"
)

func FindProfiles(page *rod.Page, cfg config.Config) []string {
	results := make(map[string]bool)

	searchURL := fmt.Sprintf(
		"https://www.linkedin.com/search/results/people/?keywords=%s",
		url.QueryEscape(cfg.Keyword),
	)

	page.MustNavigate(searchURL)
	page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	for len(results) < cfg.MaxProfiles {
		page.MustEval(`window.scrollTo(0, document.body.scrollHeight)`)
		time.Sleep(2 * time.Second)

		links := page.MustElements(`a[href*="/in/"]`)
		for _, l := range links {
			href := l.MustProperty("href").String()
			href = strings.Trim(href, `"`)

			if strings.Contains(href, "/in/") {
				results[href] = true
			}
			if len(results) >= cfg.MaxProfiles {
				break
			}
		}

		if len(links) == 0 {
			break
		}
	}

	final := make([]string, 0, len(results))
	for k := range results {
		final = append(final, k)
	}

	return final
}
