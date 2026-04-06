package news

import "time"

// Sentiment represents the market direction implied by a news item.
type Sentiment string

const (
	SentimentPositive Sentiment = "positive"
	SentimentNegative Sentiment = "negative"
	SentimentNeutral  Sentiment = "neutral"
)

// TriggerKeywords are headline phrases that trigger an immediate alert.
var TriggerKeywords = []string{
	"buyback", "buy-back", "share repurchase",
	"dividend", "special dividend",
	"acquisition", "takeover", "merger", "deal",
	"surprise", "beats estimates", "beat expectations",
	"upgrade", "raised guidance", "raised target",
}

// NegativeKeywords downgrade sentiment.
var NegativeKeywords = []string{
	"downgrade", "miss", "missed estimates", "warning",
	"loss", "recall", "investigation", "fraud", "lawsuit",
	"layoff", "restructuring", "guidance cut",
}

// Item is a single news article normalised from any source.
type Item struct {
	// ID is a stable hash of Source+URL (or Source+Headline) for dedup.
	ID string `json:"id"`
	// Source identifies the feed: "maya", "bizportal", "edgar", "fmp".
	Source string `json:"source"`
	// Symbol is the primary ticker associated with this article (may be empty for macro news).
	Symbol string `json:"symbol,omitempty"`
	// Headline is the article title (English where available).
	Headline string `json:"headline"`
	// Summary is a short blurb (may be empty).
	Summary string `json:"summary,omitempty"`
	// URL is the canonical article link.
	URL string `json:"url,omitempty"`
	// PublishedAt is the article publication time.
	PublishedAt time.Time `json:"published_at"`
	// FetchedAt is when the engine first saw this item.
	FetchedAt time.Time `json:"fetched_at"`
	// Sentiment is derived from TriggerKeywords / NegativeKeywords matching.
	Sentiment Sentiment `json:"sentiment"`
	// Keywords lists every matched trigger keyword found in the headline/summary.
	Keywords []string `json:"keywords,omitempty"`
	// HighPriority is true when the stock is technically undervalued AND the news is positive.
	HighPriority bool `json:"high_priority"`
}
