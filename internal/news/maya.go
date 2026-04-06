package news

// Israeli market news — uses Globes English RSS (Israel's main financial newspaper).
// TASE/Maya blocks Docker container IPs with 403; Globes RSS is publicly accessible.
// Primary feed:   https://en.globes.co.il/en/rssfeed-en.aspx
// Capital market: https://en.globes.co.il/en/rssfeedcategory-en.aspx?catid=5

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var israeliFeeds = []struct {
	url    string
	source string
}{
	{"https://en.globes.co.il/en/rssfeedcategory-en.aspx?catid=5", "globes"}, // capital markets
	{"https://en.globes.co.il/en/rssfeed-en.aspx", "globes"},                 // general business
}

type globesFeed struct {
	XMLName xml.Name      `xml:"rss"`
	Channel globesChannel `xml:"channel"`
}

type globesChannel struct {
	Items []globesItem `xml:"item"`
}

type globesItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
	Desc    string `xml:"description"`
}

// FetchMaya fetches Israeli financial news from Globes English RSS feeds.
// (Named FetchMaya to preserve the existing engine interface.)
func FetchMaya(ctx context.Context, client *http.Client) ([]Item, error) {
	var all []Item
	var lastErr error

	for _, feed := range israeliFeeds {
		items, err := fetchGlobesFeed(ctx, client, feed.url, feed.source)
		if err != nil {
			lastErr = err
			continue
		}
		all = append(all, items...)
		// One successful fetch is enough to avoid duplicate articles.
		if len(all) > 0 {
			break
		}
	}

	if len(all) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return all, nil
}

func fetchGlobesFeed(ctx context.Context, client *http.Client, feedURL, source string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: fetch failed: %w", source, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %d", source, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("%s: read body: %w", source, err)
	}

	var feed globesFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("%s: parse xml: %w", source, err)
	}

	now := time.Now().UTC()
	var items []Item
	for _, raw := range feed.Channel.Items {
		headline := strings.TrimSpace(raw.Title)
		if headline == "" {
			continue
		}
		pub := parseRSSDate(raw.PubDate)
		sentiment, kws := ClassifySentiment(headline, raw.Desc)
		id := ArticleID(source, raw.Link, headline)
		items = append(items, Item{
			ID:          id,
			Source:      source,
			Headline:    headline,
			Summary:     strings.TrimSpace(raw.Desc),
			URL:         strings.TrimSpace(raw.Link),
			PublishedAt: pub,
			FetchedAt:   now,
			Sentiment:   sentiment,
			Keywords:    kws,
		})
	}
	return items, nil
}
