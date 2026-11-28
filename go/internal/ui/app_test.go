package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joefearnley/tiscogs/internal/api"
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

func TestSearchTypeCanBeChangedWithTab(t *testing.T) {
	app := NewApp("test-token")

	app.Update(tea.KeyMsg{Type: tea.KeyTab})
	if got := searchCategories[app.searchCategoryIndex].label; got != "Artist" {
		t.Fatalf("search type after Tab = %q, want Artist", got)
	}

	app.Update(tea.KeyMsg{Type: tea.KeyTab})
	app.Update(tea.KeyMsg{Type: tea.KeyTab})
	app.Update(tea.KeyMsg{Type: tea.KeyTab})
	if got := searchCategories[app.searchCategoryIndex].label; got != "Album / Release" {
		t.Fatalf("search type after cycling = %q, want Album / Release", got)
	}

	app.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if got := searchCategories[app.searchCategoryIndex].label; got != "Label" {
		t.Fatalf("search type after Shift+Tab = %q, want Label", got)
	}
}

func TestEnterOnResultStartsLoadingReleaseDetails(t *testing.T) {
	app := &App{
		state: ResultsState,
		results: []api.SearchResult{
			{ID: 42, Type: "release", Title: "Test Album"},
		},
	}

	_, cmd := app.handleResultsInput(tea.KeyMsg{Type: tea.KeyEnter})
	if app.state != DetailsLoadingState {
		t.Fatalf("state = %v, want DetailsLoadingState", app.state)
	}
	if cmd == nil {
		t.Fatal("expected a command to fetch release details")
	}
}

func TestRenderDetailsViewShowsReleaseMetadataAndTracklist(t *testing.T) {
	app := &App{
		release: &api.Release{
			Title:   "Test Album",
			Artists: []api.Artist{{Name: "Test Artist"}},
			Year:    1994,
			Genres:  []string{"Electronic"},
			Tracklist: []api.Track{{
				Position: "A1",
				Title:    "Opening Track",
				Duration: "3:45",
			}},
		},
	}

	view := app.renderDetailsView()
	for _, want := range []string{"Test Album", "Test Artist", "1994", "Electronic", "A1. Opening Track (3:45)"} {
		if !strings.Contains(view, want) {
			t.Errorf("details view missing %q: %q", want, view)
		}
	}
}

func TestRenderResultsViewKeepsSelectedResultVisible(t *testing.T) {
	app := &App{
		height:        8,
		selectedIdx:   2,
		resultsOffset: 1,
		results: []api.SearchResult{
			{Title: "First"},
			{Title: "Second"},
			{Title: "Third"},
			{Title: "Fourth"},
		},
	}

	view := app.renderResultsView()
	if strings.Contains(view, "First") {
		t.Fatalf("results view unexpectedly includes items above the visible window: %q", view)
	}
	for _, want := range []string{"Second", "Third"} {
		if !strings.Contains(view, want) {
			t.Errorf("results view missing visible item %q: %q", want, view)
		}
	}
}
