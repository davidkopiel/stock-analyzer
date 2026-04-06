package news

// EDGAR monitors SEC's Atom RSS feed for 8-K and 6-K filings (material events).
// Feed URL: https://www.sec.gov/cgi-bin/browse-edgar?action=getcurrent&type=8-K&dateb=&owner=include&count=40&output=atom

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const edgarFeed8K = "https://www.sec.gov/cgi-bin/browse-edgar?action=getcurrent&type=8-K&dateb=&owner=include&count=40&output=atom"
const edgarFeed6K = "https://www.sec.gov/cgi-bin/browse-edgar?action=getcurrent&type=6-K&dateb=&owner=include&count=20&output=atom"

const atomNS = "http://www.w3.org/2005/Atom"

// Atom feed structs — must use explicit namespace to match SEC's xmlns="..." declaration.
type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Entries []atomEntry `xml:"http://www.w3.org/2005/Atom entry"`
}

type atomEntry struct {
	Title   string      `xml:"http://www.w3.org/2005/Atom title"`
	Links   []atomLink  `xml:"http://www.w3.org/2005/Atom link"`
	Updated string      `xml:"http://www.w3.org/2005/Atom updated"`
	Summary string      `xml:"http://www.w3.org/2005/Atom summary"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

func (e atomEntry) href() string {
	for _, l := range e.Links {
		if l.Rel == "alternate" || l.Rel == "" {
			return l.Href
		}
	}
	if len(e.Links) > 0 {
		return e.Links[0].Href
	}
	return ""
}

// FetchEDGAR fetches the latest SEC 8-K and 6-K filings from the EDGAR Atom feed.
func FetchEDGAR(ctx context.Context, client *http.Client) ([]Item, error) {
	var all []Item
	for _, feedURL := range []string{edgarFeed8K, edgarFeed6K} {
		items, err := fetchAtomFeed(ctx, client, feedURL)
		if err != nil {
			// Non-fatal: log at engine level, continue with other feeds.
			continue
		}
		all = append(all, items...)
	}
	return all, nil
}

func fetchAtomFeed(ctx context.Context, client *http.Client, feedURL string) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	// SEC requires a descriptive User-Agent.
	req.Header.Set("User-Agent", "StockAnalyzer/1.0 contact@example.com")
	req.Header.Set("Accept", "application/atom+xml, application/xml, text/xml")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("edgar: fetch %s: %w", feedURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("edgar: read body: %w", err)
	}

	var feed atomFeed
	if xmlErr := xml.Unmarshal(body, &feed); xmlErr != nil {
		return nil, fmt.Errorf("edgar: parse atom: %w", xmlErr)
	}

	now := time.Now().UTC()
	var items []Item
	for _, entry := range feed.Entries {
		headline := strings.TrimSpace(entry.Title)
		if headline == "" {
			continue
		}
		link := entry.href()
		symbol := extractEdgarTicker(headline)
		pub := parseAtomDate(entry.Updated)
		sentiment, kws := ClassifySentiment(headline, entry.Summary)
		id := ArticleID("edgar", link, headline)
		items = append(items, Item{
			ID:          id,
			Source:      "edgar",
			Symbol:      symbol,
			Headline:    headline,
			Summary:     strings.TrimSpace(entry.Summary),
			URL:         link,
			PublishedAt: pub,
			FetchedAt:   now,
			Sentiment:   sentiment,
			Keywords:    kws,
		})
	}
	return items, nil
}

// extractEdgarTicker parses the ticker from EDGAR titles like "APPLE INC (AAPL) (8-K)".
func extractEdgarTicker(title string) string {
	// Walk backwards through parenthesized groups looking for a short symbol.
	rest := title
	for {
		start := strings.LastIndex(rest, "(")
		end := strings.LastIndex(rest, ")")
		if start < 0 || end <= start {
			break
		}
		candidate := strings.TrimSpace(rest[start+1 : end])
		// Accept 1–6 uppercase/digit chars with no hyphens as a ticker.
		if len(candidate) >= 1 && len(candidate) <= 6 && !strings.Contains(candidate, "-") {
			return strings.ToUpper(candidate)
		}
		rest = rest[:start]
	}
	return ""
}

func parseAtomDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}
