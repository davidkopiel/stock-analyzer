package fmp

import (
	"testing"
)

func TestParseQuoteResponse_stableStyleEPS(t *testing.T) {
	body := []byte(`[{"symbol":"FROG","price":50.61,"earningsPerShare":0.42,"peRatio":28.5}]`)
	rows, err := ParseQuoteResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Eps != 0.42 || rows[0].Pe != 28.5 {
		t.Fatalf("got %+v", rows)
	}
}

func TestParseQuoteResponse_singleObject(t *testing.T) {
	body := []byte(`{"symbol":"AAPL","eps":6.42,"pe":30}`)
	rows, err := ParseQuoteResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Eps != 6.42 {
		t.Fatalf("got %+v", rows)
	}
}

func TestParseSearchSymbolResponse(t *testing.T) {
	body := []byte(`[{"symbol":"AAPL","name":"Apple Inc.","stockExchange":"NASDAQ"}]`)
	hits, err := ParseSearchSymbolResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Symbol != "AAPL" || hits[0].Name != "Apple Inc." || hits[0].Exchange != "NASDAQ" {
		t.Fatalf("got %+v", hits)
	}
}
