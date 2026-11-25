package ui

import (
	"errors"
	"strings"
	"testing"
)

func TestRenderResultsViewShowsSearchError(t *testing.T) {
	const searchError = "API error: 401 - unauthorized"
	app := &App{err: errors.New(searchError)}

	view := app.renderResultsView()
	if !strings.Contains(view, "Search failed: "+searchError) {
		t.Fatalf("results view does not show search error: %q", view)
	}
	if strings.Contains(view, "No results found") {
		t.Fatalf("results view reports an error as an empty result set: %q", view)
	}
}
