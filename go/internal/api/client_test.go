package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchDecodesDiscogsPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("q"); got != "test query" {
			t.Errorf("query = %q, want %q", got, "test query")
		}
		fmt.Fprintln(w, `{"pagination":{"page":1,"pages":1,"per_page":50,"items":1},"results":[{"id":123,"type":"release","title":"Test Release","year":"1994"}]}`)
	}))
	defer server.Close()

	client := NewClient("test-token")
	client.baseURL = server.URL
	client.httpClient = server.Client()

	results, err := client.Search("test query", "")
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if results[0].Title != "Test Release" {
		t.Errorf("result title = %q, want %q", results[0].Title, "Test Release")
	}
	if results[0].Year != 1994 {
		t.Errorf("result year = %d, want 1994", results[0].Year)
	}
}

func TestSearchResultUnmarshalYearFormats(t *testing.T) {
	tests := []struct {
		name string
		year string
		want int
	}{
		{name: "number", year: `1994`, want: 1994},
		{name: "numeric string", year: `"1994"`, want: 1994},
		{name: "unknown string", year: `"Unknown"`, want: 0},
		{name: "empty string", year: `""`, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result SearchResult
			if err := json.Unmarshal([]byte(`{"year":`+tt.year+`}`), &result); err != nil {
				t.Fatalf("Unmarshal returned error: %v", err)
			}
			if result.Year != tt.want {
				t.Errorf("year = %d, want %d", result.Year, tt.want)
			}
		})
	}
}
