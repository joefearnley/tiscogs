package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joefearnley/tiscogs/internal/api"
)

type AppState int

const (
	SearchState AppState = iota
	ResultsState
	DetailsState
	LoadingState
	DetailsLoadingState
)

type searchCategory struct {
	label string
	value string
}

var searchCategories = []searchCategory{
	{label: "Album / Release", value: "release"},
	{label: "Artist", value: "artist"},
	{label: "Song / Track", value: "track"},
	{label: "Label", value: "label"},
}

type App struct {
	state               AppState
	apiClient           *api.Client
	width               int
	height              int
	searchView          *SearchView
	searchCategoryIndex int
	results             []api.SearchResult
	release             *api.Release
	artist              *api.Artist
	label               *api.LabelDetails
	selectedIdx         int
	resultsOffset       int
	err                 error
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170")).
			Padding(1, 0)

	subtleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246"))

	highlightStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("39")).
			Foreground(lipgloss.Color("230"))
)

// NewApp creates a new App instance
func NewApp(token string) *App {
	return &App{
		state:      SearchState,
		apiClient:  api.NewClient(token),
		searchView: NewSearchView(),
	}
}

// Init initializes the app
func (a *App) Init() tea.Cmd {
	return nil
}

// Update handles user input and state updates
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		}

		switch a.state {
		case SearchState:
			return a.handleSearchInput(msg)
		case ResultsState:
			return a.handleResultsInput(msg)
		case DetailsLoadingState:
			if msg.String() == "b" {
				a.state = ResultsState
			}
		case DetailsState:
			return a.handleDetailsInput(msg)
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil

	case SearchResultsMsg:
		a.results = msg.Results
		a.selectedIdx = 0
		a.resultsOffset = 0
		a.state = ResultsState
		a.err = msg.Err
		return a, nil

	case ReleaseDetailsMsg:
		if a.state != DetailsLoadingState {
			return a, nil
		}
		a.release = msg.Release
		a.artist = nil
		a.label = nil
		a.err = msg.Err
		a.state = DetailsState
		return a, nil

	case ArtistDetailsMsg:
		if a.state != DetailsLoadingState {
			return a, nil
		}
		a.release = nil
		a.artist = msg.Artist
		a.label = nil
		a.err = msg.Err
		a.state = DetailsState
		return a, nil

	case LabelDetailsMsg:
		if a.state != DetailsLoadingState {
			return a, nil
		}
		a.release = nil
		a.artist = nil
		a.label = msg.Label
		a.err = msg.Err
		a.state = DetailsState
		return a, nil
	}

	return a, nil
}

// View renders the app display
func (a *App) View() string {
	if a.width == 0 {
		return "Initializing..."
	}

	switch a.state {
	case SearchState:
		return a.renderSearchView()
	case ResultsState:
		return a.renderResultsView()
	case DetailsState:
		return a.renderDetailsView()
	case LoadingState:
		return a.renderLoadingView()
	case DetailsLoadingState:
		return titleStyle.Render("Loading details...") + "\n\nPlease wait..."
	}

	return ""
}

func (a *App) renderSearchView() string {
	return a.searchView.View(searchCategories[a.searchCategoryIndex].label)
}

func (a *App) renderResultsView() string {
	title := titleStyle.Render("Search Results")

	if a.err != nil {
		return title + "\n\nSearch failed: " + a.err.Error() + "\n\n" +
			subtleStyle.Render("Press 'b' to go back or 'q' to quit.")
	}

	if len(a.results) == 0 {
		return title + "\n\nNo results found. Press 'b' to go back or 'q' to quit."
	}

	visibleCount := a.height - 6
	if visibleCount < 1 {
		visibleCount = 1
	}
	start := a.resultsOffset
	end := start + visibleCount
	if end > len(a.results) {
		end = len(a.results)
	}

	var results strings.Builder
	results.WriteString("\n")
	for i := start; i < end; i++ {
		result := a.results[i]
		if i == a.selectedIdx {
			results.WriteString(highlightStyle.Render("▶ " + result.Title))
		} else {
			results.WriteString("  " + result.Title)
		}
		results.WriteString("\n")
	}

	rangeText := fmt.Sprintf("%d-%d of %d", start+1, end, len(a.results))
	footer := "\n" + subtleStyle.Render(rangeText+" | ↑/↓: Navigate | Enter: Details | b: Back | q: Quit")
	return title + results.String() + footer
}

func (a *App) renderDetailsView() string {
	if a.err != nil {
		return titleStyle.Render("Details") + "\n\nCould not load details: " +
			a.err.Error() + "\n\n" + subtleStyle.Render("Press 'b' to return to results or 'q' to quit.")
	}
	if a.artist != nil {
		return a.renderArtistDetails()
	}
	if a.label != nil {
		return a.renderLabelDetails()
	}
	if a.release == nil {
		return titleStyle.Render("Details") + "\n\nNo details available.\n\n" +
			subtleStyle.Render("Press 'b' to return to results or 'q' to quit.")
	}

	release := a.release
	title := titleStyle.Render(release.Title)
	var details strings.Builder
	details.WriteString("\n\n")

	if len(release.Artists) > 0 {
		artists := make([]string, 0, len(release.Artists))
		for _, artist := range release.Artists {
			artists = append(artists, artist.Name)
		}
		fmt.Fprintf(&details, "Artist: %s\n", strings.Join(artists, ", "))
	}
	if release.Year > 0 {
		fmt.Fprintf(&details, "Year: %d\n", release.Year)
	}
	if release.Released != "" && release.Released != fmt.Sprint(release.Year) {
		fmt.Fprintf(&details, "Released: %s\n", release.Released)
	}
	if release.Country != "" {
		fmt.Fprintf(&details, "Country: %s\n", release.Country)
	}
	if len(release.Genres) > 0 {
		fmt.Fprintf(&details, "Genre: %s\n", strings.Join(release.Genres, ", "))
	}
	if len(release.Styles) > 0 {
		fmt.Fprintf(&details, "Style: %s\n", strings.Join(release.Styles, ", "))
	}
	for _, label := range release.Labels {
		if label.Catno != "" {
			fmt.Fprintf(&details, "Label: %s (%s)\n", label.Name, label.Catno)
		} else {
			fmt.Fprintf(&details, "Label: %s\n", label.Name)
		}
	}
	for _, format := range release.Formats {
		formatText := format.Name
		if len(format.Descriptions) > 0 {
			formatText += " - " + strings.Join(format.Descriptions, ", ")
		}
		fmt.Fprintf(&details, "Format: %s\n", formatText)
	}
	if len(release.Tracklist) > 0 {
		details.WriteString("\nTracklist:\n")
		for _, track := range release.Tracklist {
			position := track.Position
			if position != "" {
				position += ". "
			}
			duration := ""
			if track.Duration != "" {
				duration = " (" + track.Duration + ")"
			}
			fmt.Fprintf(&details, "  %s%s%s\n", position, track.Title, duration)
		}
	}
	if release.Notes != "" {
		fmt.Fprintf(&details, "\nNotes: %s\n", release.Notes)
	}

	footer := "\n" + subtleStyle.Render("b: Back to results | q: Quit")
	return title + details.String() + footer
}

func (a *App) renderArtistDetails() string {
	artist := a.artist
	var details strings.Builder
	details.WriteString("\n\n")
	if artist.RealName != "" {
		fmt.Fprintf(&details, "Real name: %s\n", artist.RealName)
	}
	if len(artist.Members) > 0 {
		names := make([]string, 0, len(artist.Members))
		for _, member := range artist.Members {
			names = append(names, member.Name)
		}
		fmt.Fprintf(&details, "Members: %s\n", strings.Join(names, ", "))
	}
	if artist.Profile != "" {
		fmt.Fprintf(&details, "\n%s\n", artist.Profile)
	}
	if len(artist.URLs) > 0 {
		fmt.Fprintf(&details, "\nLinks: %s\n", strings.Join(artist.URLs, ", "))
	}
	return titleStyle.Render(artist.Name) + details.String() + "\n" +
		subtleStyle.Render("b: Back to results | q: Quit")
}

func (a *App) renderLabelDetails() string {
	label := a.label
	var details strings.Builder
	details.WriteString("\n\n")
	if label.ContactInfo != "" {
		fmt.Fprintf(&details, "Contact: %s\n", label.ContactInfo)
	}
	if len(label.Sublabels) > 0 {
		names := make([]string, 0, len(label.Sublabels))
		for _, sublabel := range label.Sublabels {
			names = append(names, sublabel.Name)
		}
		fmt.Fprintf(&details, "Sublabels: %s\n", strings.Join(names, ", "))
	}
	if label.Profile != "" {
		fmt.Fprintf(&details, "\n%s\n", label.Profile)
	}
	if len(label.URLs) > 0 {
		fmt.Fprintf(&details, "\nLinks: %s\n", strings.Join(label.URLs, ", "))
	}
	return titleStyle.Render(label.Name) + details.String() + "\n" +
		subtleStyle.Render("b: Back to results | q: Quit")
}

func (a *App) renderLoadingView() string {
	return titleStyle.Render("Searching...") + "\n\nPlease wait..."
}

func (a *App) handleSearchInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab":
		a.searchCategoryIndex = (a.searchCategoryIndex + 1) % len(searchCategories)
		return a, nil
	case "shift+tab":
		a.searchCategoryIndex = (a.searchCategoryIndex - 1 + len(searchCategories)) % len(searchCategories)
		return a, nil
	case "enter":
		query := a.searchView.GetQuery()
		if query != "" {
			a.state = LoadingState
			return a, a.performSearch(query, searchCategories[a.searchCategoryIndex].value)
		}
	}

	var cmd tea.Cmd
	a.searchView, cmd = a.searchView.Update(msg)
	return a, cmd
}

func (a *App) handleResultsInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		if a.selectedIdx > 0 {
			a.selectedIdx--
			if a.selectedIdx < a.resultsOffset {
				a.resultsOffset = a.selectedIdx
			}
		}
	case "down":
		if a.selectedIdx < len(a.results)-1 {
			a.selectedIdx++
			visibleCount := a.height - 6
			if visibleCount < 1 {
				visibleCount = 1
			}
			if a.selectedIdx >= a.resultsOffset+visibleCount {
				a.resultsOffset = a.selectedIdx - visibleCount + 1
			}
		}
	case "enter":
		if a.selectedIdx >= 0 && a.selectedIdx < len(a.results) {
			a.state = DetailsLoadingState
			a.release = nil
			a.artist = nil
			a.label = nil
			a.err = nil
			result := a.results[a.selectedIdx]
			switch result.Type {
			case "artist":
				return a, a.performGetArtist(result.ID)
			case "label":
				return a, a.performGetLabel(result.ID)
			default:
				return a, a.performGetRelease(result.ID)
			}
		}
	case "b":
		a.state = SearchState
	}
	return a, nil
}

func (a *App) handleDetailsInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "b":
		a.state = ResultsState
	}
	return a, nil
}

func (a *App) performSearch(query string, searchType string) tea.Cmd {
	return func() tea.Msg {
		results, err := a.apiClient.Search(query, searchType)
		return SearchResultsMsg{Results: results, Err: err}
	}
}

func (a *App) performGetRelease(releaseID int) tea.Cmd {
	return func() tea.Msg {
		release, err := a.apiClient.GetRelease(releaseID)
		return ReleaseDetailsMsg{Release: release, Err: err}
	}
}

func (a *App) performGetArtist(artistID int) tea.Cmd {
	return func() tea.Msg {
		artist, err := a.apiClient.GetArtist(artistID)
		return ArtistDetailsMsg{Artist: artist, Err: err}
	}
}

func (a *App) performGetLabel(labelID int) tea.Cmd {
	return func() tea.Msg {
		label, err := a.apiClient.GetLabel(labelID)
		return LabelDetailsMsg{Label: label, Err: err}
	}
}
