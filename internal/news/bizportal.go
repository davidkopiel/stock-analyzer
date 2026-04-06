package news

// Bizportal is an Israeli financial news portal (bizportal.co.il).
// We scrape their capital-markets news page using GoQuery since
// their RSS feed returns HTML (geo-blocked or URL changed).

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const bizportalNewsURL = "https://www.bizportal.co.il/capitalmarket/news"

// FetchBizportal scrapes the latest Israeli capital-market headlines from Bizportal.
func FetchBizportal(ctx context.Context, client *http.Client) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, bizportalNewsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "he-IL,he;q=0.9,en-US;q=0.8,en;q=0.7")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bizportal: fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bizportal: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("bizportal: read body: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("bizportal: parse html: %w", err)
	}

	now := time.Now().UTC()
	var items []Item

	// Bizportal news articles appear in <article> tags or divs with a news-item class.
	// Try multiple selectors to be resilient to layout changes.
	doc.Find("article, .news-item, .newsItem, [class*='news_item'], [class*='article']").Each(func(_ int, s *goquery.Selection) {
		// Headline: look for <h2>, <h3>, or <a> with title text.
		headline := strings.TrimSpace(s.Find("h2, h3, .title, [class*='title']").First().Text())
		if headline == "" {
			headline = strings.TrimSpace(s.Find("a").First().Text())
		}
		if headline == "" || len(headline) < 5 {
			return
		}

		link, _ := s.Find("a").First().Attr("href")
		if link != "" && !strings.HasPrefix(link, "http") {
			link = "https://www.bizportal.co.il" + link
		}

		summary := strings.TrimSpace(s.Find("p, .summary, [class*='summary'], [class*='desc']").First().Text())

		sentiment, kws := ClassifySentiment(headline, summary)
		id := ArticleID("bizportal", link, headline)
		items = append(items, Item{
			ID:          id,
			Source:      "bizportal",
			Headline:    headline,
			Summary:     summary,
			URL:         link,
			PublishedAt: now, // Bizportal timestamps require JS rendering; approximate with now.
			FetchedAt:   now,
			Sentiment:   sentiment,
			Keywords:    kws,
		})
	})

	if len(items) == 0 {
		// Fallback: grab every <a> with a meaningful href that looks like a news link.
		doc.Find("a[href*='/capitalmarket/'], a[href*='/news/']").Each(func(_ int, s *goquery.Selection) {
			headline := strings.TrimSpace(s.Text())
			if len(headline) < 10 {
				return
			}
			link, _ := s.Attr("href")
			if !strings.HasPrefix(link, "http") {
				link = "https://www.bizportal.co.il" + link
			}
			sentiment, kws := ClassifySentiment(headline, "")
			id := ArticleID("bizportal", link, headline)
			items = append(items, Item{
				ID:          id,
				Source:      "bizportal",
				Headline:    headline,
				URL:         link,
				PublishedAt: now,
				FetchedAt:   now,
				Sentiment:   sentiment,
				Keywords:    kws,
			})
		})
	}

	return items, nil
}
