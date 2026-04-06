package zacks

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseQuoteHTML_fixture(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "quote_sample.html"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	out := ParseQuoteHTML(string(b))
	if !out.ScrapeOK {
		t.Fatalf("expected scrape ok, err=%q", out.ScrapeError)
	}
	if out.RankScore != 2 {
		t.Fatalf("rank score: got %d want 2", out.RankScore)
	}
	if out.ESPPercent == nil || *out.ESPPercent != 1.25 {
		t.Fatalf("esp: got %v", out.ESPPercent)
	}
	if out.CurrentYearEPSEstimate == nil || *out.CurrentYearEPSEstimate != 6.42 {
		t.Fatalf("eps: got %v", out.CurrentYearEPSEstimate)
	}
}

func TestParseQuoteHTML_botPage(t *testing.T) {
	out := ParseQuoteHTML(`<html><title>Pardon Our Interruption</title></html>`)
	if out.ScrapeError != "blocked_or_challenge_page" {
		t.Fatalf("want blocked, got %#v", out)
	}
}
