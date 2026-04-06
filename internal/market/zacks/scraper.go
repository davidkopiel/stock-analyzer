package zacks

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const quoteURLPattern = "https://www.zacks.com/stock/quote/%s"

// QuotePageData holds fields scraped from the public Zacks quote page.
// Scraping may fail when the site serves a bot challenge (Cloudflare).
type QuotePageData struct {
	RankText               string   `json:"rank_text"`
	RankScore              int      `json:"rank_score"`
	ESPPercent             *float64 `json:"esp_percent,omitempty"`
	CurrentYearEPSEstimate *float64 `json:"current_year_eps_estimate,omitempty"`
	ScrapeOK               bool     `json:"scrape_ok"`
	ScrapeError            string   `json:"scrape_error,omitempty"`
}

// Client performs HTTP fetch + HTML parse for Zacks quote pages.
type Client struct {
	http      *http.Client
	userAgent string
}

// NewClient builds a scraper client. userAgent should mimic a real browser.
func NewClient(userAgent string) *Client {
	if strings.TrimSpace(userAgent) == "" {
		userAgent = defaultChromeWindowsUA()
	}
	return &Client{
		http:      &http.Client{Timeout: 25 * time.Second},
		userAgent: userAgent,
	}
}

func defaultChromeWindowsUA() string {
	return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
}

// FetchQuotePage GETs the quote page and parses rank, ESP, and current-year EPS estimate.
func (c *Client) FetchQuotePage(ctx context.Context, symbol string) QuotePageData {
	sym := strings.ToUpper(strings.TrimSpace(symbol))
	out := QuotePageData{}
	if sym == "" {
		out.ScrapeError = "empty symbol"
		return out
	}
	u := fmt.Sprintf(quoteURLPattern, sym)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		out.ScrapeError = err.Error()
		return out
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-Ch-Ua", `"Google Chrome";v="131", "Chromium";v="131", "Not_A Brand";v="24"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)

	res, err := c.http.Do(req)
	if err != nil {
		out.ScrapeError = err.Error()
		return out
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		out.ScrapeError = err.Error()
		return out
	}
	if res.StatusCode != http.StatusOK {
		out.ScrapeError = fmt.Sprintf("http %d", res.StatusCode)
		return out
	}
	return ParseQuoteHTML(string(body))
}

var (
	reRank      = regexp.MustCompile(`(?i)\b([1-5])\s*[-–]\s*(Strong\s+Buy|Buy|Hold|Underperform|Sell|Strong\s+Sell)\b`)
	reESP       = regexp.MustCompile(`(?i)expected\s+surprise\s+prediction[^\d%]{0,40}([+-]?\d+(?:\.\d+)?)\s*%`)
	reESPShort  = regexp.MustCompile(`(?i)\bESP\b[^\d%]{0,30}([+-]?\d+(?:\.\d+)?)\s*%`)
	reCurrYear  = regexp.MustCompile(`(?i)current\s+year[^\d$]{0,120}?\$?\s*(\d+(?:\.\d+)?)`)
	reFYEPS     = regexp.MustCompile(`(?i)FY\s*20\d{2}[^\d]{0,40}(\d+(?:\.\d+)?)\s*(?:EPS|eps|\()`)
	reNumLoose  = regexp.MustCompile(`(\d+(?:\.\d+)?)`)
	botMarkers  = []string{"Pardon Our Interruption", "Please stand by", "cf-browser-verification", "challenge-platform"}
)

// ParseQuoteHTML extracts Zacks fields from raw HTML (testable without network).
func ParseQuoteHTML(html string) QuotePageData {
	out := QuotePageData{}
	lower := strings.ToLower(html)
	for _, m := range botMarkers {
		if strings.Contains(lower, strings.ToLower(m)) {
			out.ScrapeError = "blocked_or_challenge_page"
			return out
		}
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		out.ScrapeError = "parse html: " + err.Error()
		return out
	}

	bodyText := normalizeSpace(doc.Text())

	// Zacks rank: class per product docs / markup variations.
	rankText := strings.TrimSpace(doc.Find(".zr_rankbox").First().Text())
	if rankText == "" {
		rankText = strings.TrimSpace(doc.Find(".rank_chip").First().Text())
	}
	if rankText == "" {
		rankText = strings.TrimSpace(doc.Find(`[class*="rank_box"]`).First().Text())
	}
	if rankText == "" {
		if m := reRank.FindStringSubmatch(bodyText); len(m) >= 3 {
			rankText = strings.TrimSpace(fmt.Sprintf("%s-%s", m[1], titleCaseWords(m[2])))
		}
	}
	if rankText != "" {
		out.RankText = rankText
		out.RankScore = extractRankScore(rankText)
	}

	// ESP: table row or body regex.
	if esp := findESPTable(doc); esp != nil {
		out.ESPPercent = esp
	} else if m := reESP.FindStringSubmatch(bodyText); len(m) == 2 {
		out.ESPPercent = parseFloatPtr(m[1])
	} else if m := reESPShort.FindStringSubmatch(bodyText); len(m) == 2 {
		out.ESPPercent = parseFloatPtr(m[1])
	}

	// Current-year EPS estimate.
	if eps := findCurrentYearEPSTable(doc); eps != nil {
		out.CurrentYearEPSEstimate = eps
	} else if m := reCurrYear.FindStringSubmatch(bodyText); len(m) == 2 {
		out.CurrentYearEPSEstimate = parseFloatPtr(m[1])
	} else if m := reFYEPS.FindStringSubmatch(bodyText); len(m) == 2 {
		out.CurrentYearEPSEstimate = parseFloatPtr(m[1])
	}

	out.ScrapeOK = out.RankText != "" || out.ESPPercent != nil || out.CurrentYearEPSEstimate != nil
	if !out.ScrapeOK {
		out.ScrapeError = "no_zacks_fields_matched"
	}
	return out
}

func findESPTable(doc *goquery.Document) *float64 {
	var found *float64
	doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		if found != nil {
			return
		}
		row := normalizeSpace(tr.Text())
		rl := strings.ToLower(row)
		if !strings.Contains(strings.ToUpper(row), "ESP") && !strings.Contains(rl, "expected surprise") {
			return
		}
		tr.Find("td").Each(func(i int, td *goquery.Selection) {
			if found != nil {
				return
			}
			t := strings.ToUpper(normalizeSpace(td.Text()))
			if strings.Contains(t, "ESP") {
				// next td or same row remainder
				if n := td.Next(); n.Length() > 0 {
					if v := parsePercentFromText(n.Text()); v != nil {
						found = v
					}
				}
			}
		})
		if found == nil {
			if v := parsePercentFromText(row); v != nil {
				found = v
			}
		}
	})
	return found
}

func findCurrentYearEPSTable(doc *goquery.Document) *float64 {
	var found *float64
	doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		if found != nil {
			return
		}
		row := normalizeSpace(tr.Text())
		rl := strings.ToLower(row)
		if !strings.Contains(rl, "current") || !strings.Contains(rl, "year") {
			return
		}
		if !strings.Contains(rl, "eps") {
			return
		}
		tr.Find("td").Each(func(_ int, td *goquery.Selection) {
			if found != nil {
				return
			}
			t := normalizeSpace(td.Text())
			if strings.Contains(strings.ToLower(t), "current") && strings.Contains(strings.ToLower(t), "year") {
				if n := td.Next(); n.Length() > 0 {
					if v := parseMoneyEPS(n.Text()); v != nil {
						found = v
					}
				}
			}
		})
		if found == nil {
			if v := parseMoneyEPS(row); v != nil {
				found = v
			}
		}
	})
	return found
}

func parseMoneyEPS(s string) *float64 {
	s = strings.ReplaceAll(s, ",", "")
	if m := reNumLoose.FindStringSubmatch(s); len(m) == 2 {
		return parseFloatPtr(m[1])
	}
	return nil
}

func parsePercentFromText(s string) *float64 {
	s = strings.TrimSpace(s)
	if m := regexp.MustCompile(`([+-]?\d+(?:\.\d+)?)\s*%`).FindStringSubmatch(s); len(m) == 2 {
		return parseFloatPtr(m[1])
	}
	return nil
}

func parseFloatPtr(s string) *float64 {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func extractRankScore(rankText string) int {
	if m := regexp.MustCompile(`^\s*([1-5])\s*[-–]`).FindStringSubmatch(rankText); len(m) == 2 {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	if m := regexp.MustCompile(`\b([1-5])\b`).FindStringSubmatch(rankText); len(m) == 2 {
		n, _ := strconv.Atoi(m[1])
		if n >= 1 && n <= 5 {
			return n
		}
	}
	return 0
}

func normalizeSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func titleCaseWords(s string) string {
	parts := strings.Fields(strings.ToLower(s))
	for i := range parts {
		if len(parts[i]) == 0 {
			continue
		}
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, " ")
}
