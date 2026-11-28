package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

const BaseURL = "https://api.discogs.com"

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type SearchResult struct {
	ID       int    `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Resource string `json:"resource_url"`
	URI      string `json:"uri"`
	Year     int    `json:"year,omitempty"`
	Thumb    string `json:"thumb"`
}

func (r *SearchResult) UnmarshalJSON(data []byte) error {
	type searchResult SearchResult
	decoded := struct {
		*searchResult
		Year json.RawMessage `json:"year"`
	}{
		searchResult: (*searchResult)(r),
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	if len(decoded.Year) == 0 || string(decoded.Year) == "null" {
		r.Year = 0
		return nil
	}
	if err := json.Unmarshal(decoded.Year, &r.Year); err == nil {
		return nil
	}

	var year string
	if err := json.Unmarshal(decoded.Year, &year); err != nil {
		return fmt.Errorf("decode search result year: %w", err)
	}
	parsedYear, err := strconv.Atoi(year)
	if err != nil {
		r.Year = 0
		return nil
	}
	r.Year = parsedYear
	return nil
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

type Release struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Artists     []Artist `json:"artists"`
	Year        int      `json:"year"`
	Genres      []string `json:"genres"`
	Styles      []string `json:"styles"`
	Country     string   `json:"country"`
	Released    string   `json:"released"`
	Labels      []Label  `json:"labels"`
	Formats     []Format `json:"formats"`
	Thumb       string   `json:"thumb"`
	ResourceURL string   `json:"resource_url"`
	URI         string   `json:"uri"`
	Notes       string   `json:"notes,omitempty"`
	Tracklist   []Track  `json:"tracklist,omitempty"`
}

type Artist struct {
	ID          int            `json:"id"`
	Name        string         `json:"name"`
	RealName    string         `json:"realname"`
	ResourceURL string         `json:"resource_url"`
	Profile     string         `json:"profile"`
	URLs        []string       `json:"urls"`
	Members     []ArtistMember `json:"members"`
}

type ArtistMember struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type LabelDetails struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	ContactInfo string   `json:"contactinfo"`
	Profile     string   `json:"profile"`
	URLs        []string `json:"urls"`
	Sublabels   []Label  `json:"sublabels"`
}

type Label struct {
	Name  string `json:"name"`
	Catno string `json:"catno"`
}

type Format struct {
	Name         string   `json:"name"`
	Descriptions []string `json:"descriptions"`
}

type Track struct {
	Title    string `json:"title"`
	Duration string `json:"duration"`
	Position string `json:"position"`
}

// NewClient creates a new Discogs API client
func NewClient(token string) *Client {
	return &Client{
		baseURL:    BaseURL,
		token:      token,
		httpClient: &http.Client{},
	}
}

// Search searches for releases, artists, or labels on Discogs
func (c *Client) Search(query string, searchType string) ([]SearchResult, error) {
	searchURL := fmt.Sprintf("%s/database/search", c.baseURL)

	params := url.Values{}
	if searchType == "track" {
		params.Add("track", query)
		params.Add("type", "release")
	} else {
		params.Add("q", query)
	}
	if searchType != "" && searchType != "track" {
		params.Add("type", searchType)
	}
	params.Add("token", c.token)

	req, err := http.NewRequest("GET", searchURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "TiscogsApp/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var searchResp SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	return searchResp.Results, nil
}

// GetRelease fetches details of a specific release
func (c *Client) GetRelease(releaseID int) (*Release, error) {
	var release Release
	if err := c.get(fmt.Sprintf("/releases/%d", releaseID), &release); err != nil {
		return nil, err
	}
	return &release, nil
}

// GetArtist fetches details of a specific artist
func (c *Client) GetArtist(artistID int) (*Artist, error) {
	var artist Artist
	if err := c.get(fmt.Sprintf("/artists/%d", artistID), &artist); err != nil {
		return nil, err
	}
	return &artist, nil
}

// GetLabel fetches details of a specific label.
func (c *Client) GetLabel(labelID int) (*LabelDetails, error) {
	var label LabelDetails
	if err := c.get(fmt.Sprintf("/labels/%d", labelID), &label); err != nil {
		return nil, err
	}
	return &label, nil
}

func (c *Client) get(path string, target any) error {
	requestURL := c.baseURL + path
	params := url.Values{}
	params.Add("token", c.token)

	req, err := http.NewRequest("GET", requestURL+"?"+params.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "TiscogsApp/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return err
	}
	return nil
}
