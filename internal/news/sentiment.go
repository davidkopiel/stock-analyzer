package news

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// ClassifySentiment returns the sentiment for a headline/summary pair and
// the list of trigger keywords that were matched.
func ClassifySentiment(headline, summary string) (Sentiment, []string) {
	text := strings.ToLower(headline + " " + summary)
	var matched []string
	for _, kw := range TriggerKeywords {
		if strings.Contains(text, kw) {
			matched = append(matched, kw)
		}
	}
	if len(matched) > 0 {
		return SentimentPositive, matched
	}
	for _, kw := range NegativeKeywords {
		if strings.Contains(text, kw) {
			return SentimentNegative, nil
		}
	}
	return SentimentNeutral, nil
}

// ArticleID builds a stable 16-char hex ID from source + url (falls back to headline).
func ArticleID(source, url, headline string) string {
	key := source + "|" + url
	if url == "" {
		key = source + "|" + headline
	}
	h := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", h[:8])
}
