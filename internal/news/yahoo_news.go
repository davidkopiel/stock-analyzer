package news

// Yahoo Finance RSS — free, no API key, per-symbol and general market news.
// Per-symbol: https://finance.yahoo.com/rss/headline?s=AAPL
// General:    https://finance.yahoo.com/news/rssindex

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const yahooGeneralFeed = "https://finance.yahoo.com/news/rssindex"
const yahooSymbolFeed  = "https://finance.yahoo.com/rss/headline?s="

type yahooFeed struct {
	XMLName xml.Name     `xml:"rss"`
	Channel yahooChannel `xml:"channel"`
}

type yahooChannel struct {
	Items []yahooItem `xml:"item"`
}

type yahooItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
	Desc    string `xml:"description"`
}

// FetchYahooNews fetches news from Yahoo Finance RSS.
// If symbols is non-empty, fetches per-symbol feeds (max 5 symbols to avoid rate limits).
// Always also fetches the general market feed.
func FetchYahooNews(ctx context.Context, client *http.Client, symbols []string) ([]Item, error) {
	urls := []string{yahooGeneralFeed}

	// Add per-symbol feeds (cap at 5 to avoid hammering Yahoo).
	limit := 5
	for _, sym := range symbols {
		if limit == 0 {
			break
		}
		sym = strings.TrimSpace(strings.ToUpper(sym))
		if sym != "" {
			urls = append(urls, yahooSymbolFeed+sym)
			limit--
		}
	}

	type result struct {
		items []Item
		err   error
	}
	ch := make(chan result, len(urls))
	for _, u := range urls {
		u := u
		go func() {
			items, err := fetchYahooFeed(ctx, client, u)
			ch <- result{items, err}
		}()
	}

	var all []Item
	var lastErr error
	for range urls {
		r := <-ch
		if r.err != nil {
			lastErr = r.err
			continue
		}
		all = append(all, r.items...)
	}
	if len(all) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return all, nil
}

func fetchYahooFeed(ctx context.Context, client *http.Client, feedURL string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yahoo news: fetch %s: %w", feedURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo news: status %d for %s", resp.StatusCode, feedURL)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("yahoo news: read body: %w", err)
	}

	var feed yahooFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("yahoo news: parse xml for %s: %w", feedURL, err)
	}

	// Extract symbol from per-symbol feed URL.
	sym := ""
	if idx := strings.Index(feedURL, "?s="); idx >= 0 {
		sym = strings.ToUpper(feedURL[idx+3:])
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
		id := ArticleID("yahoo", raw.Link, headline)
		items = append(items, Item{
			ID:          id,
			Source:      "yahoo",
			Symbol:      sym,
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
