// Package tmdb looks up films and series on The Movie Database to prefill the film form.
package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotConfigured = errors.New("tmdb non configurato")
	ErrNotFound      = errors.New("titolo non trovato su TMDB")
	ErrBadPoster     = errors.New("poster non valido")
)

const (
	defaultAPI    = "https://api.themoviedb.org"
	defaultImages = "https://image.tmdb.org/t/p/"
	maxPoster     = 20 << 20
	maxResults    = 8
	cacheTTL      = time.Hour
	genreAnim     = 16
)

var allowedPosterMIME = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// Suggestion is one autocomplete entry.
type Suggestion struct {
	TMDBID        int64   `json:"tmdbId"`
	MediaType     string  `json:"mediaType"` // movie | tv
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	Year          string  `json:"year"`
	PosterThumb   *string `json:"posterThumb"`
	Anime         bool    `json:"anime"`
}

// Details holds the values used to prefill the film form.
type Details struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"` // film | series | anime
	ReleaseDate string   `json:"releaseDate"`
	EndDate     string   `json:"endDate"`
	Links       []string `json:"links"`
	PosterURL   *string  `json:"posterUrl"`
	// TMDBID and MediaType identify the title, so the film can be re-checked later.
	TMDBID    int64  `json:"tmdbId"`
	MediaType string `json:"mediaType"`
	// Platforms are the Italian subscription streaming services (JustWatch data).
	Platforms []string `json:"platforms"`
}

type Client struct {
	token string
	http  *http.Client
	// APIBase and ImageBase are overridable for tests.
	APIBase   string
	ImageBase string

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	d   Details
	exp time.Time
}

func New(token string) *Client {
	return &Client{
		token: token,
		http: &http.Client{
			Timeout: 10 * time.Second,
			// Never follow a redirect to another host (keeps FetchPoster's allowlist meaningful).
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 || req.URL.Host != via[0].URL.Host {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		APIBase:   defaultAPI,
		ImageBase: defaultImages,
		cache:     map[string]cached{},
	}
}

func (c *Client) Configured() bool { return c != nil && c.token != "" }

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if !c.Configured() {
		return ErrNotConfigured
	}
	q.Set("language", "it-IT")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.APIBase+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("tmdb: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case res.StatusCode != http.StatusOK:
		return fmt.Errorf("tmdb: status %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(out)
}

func (c *Client) image(size, path string) *string {
	if path == "" {
		return nil
	}
	u := c.ImageBase + size + path
	return &u
}

func isAnime(genres []int, lang string, countries []string) bool {
	return slices.Contains(genres, genreAnim) && (lang == "ja" || slices.Contains(countries, "JP"))
}

type searchResult struct {
	ID               int64    `json:"id"`
	MediaType        string   `json:"media_type"`
	Title            string   `json:"title"`
	Name             string   `json:"name"`
	OriginalTitle    string   `json:"original_title"`
	OriginalName     string   `json:"original_name"`
	ReleaseDate      string   `json:"release_date"`
	FirstAirDate     string   `json:"first_air_date"`
	PosterPath       string   `json:"poster_path"`
	GenreIDs         []int    `json:"genre_ids"`
	OriginalLanguage string   `json:"original_language"`
	OriginCountry    []string `json:"origin_country"`
}

// Search returns up to 8 movies and series matching q.
func (c *Client) Search(ctx context.Context, q string) ([]Suggestion, error) {
	var body struct {
		Results []searchResult `json:"results"`
	}
	params := url.Values{"query": {q}, "include_adult": {"false"}}
	if err := c.get(ctx, "/3/search/multi", params, &body); err != nil {
		return nil, err
	}
	out := []Suggestion{}
	for _, r := range body.Results {
		if r.MediaType != "movie" && r.MediaType != "tv" {
			continue
		}
		s := Suggestion{
			TMDBID:      r.ID,
			MediaType:   r.MediaType,
			Title:       r.Title,
			PosterThumb: c.image("w92", r.PosterPath),
			Anime:       isAnime(r.GenreIDs, r.OriginalLanguage, r.OriginCountry),
		}
		date := r.ReleaseDate
		s.OriginalTitle = r.OriginalTitle
		if r.MediaType == "tv" {
			s.Title, s.OriginalTitle, date = r.Name, r.OriginalName, r.FirstAirDate
		}
		if len(date) >= 4 {
			s.Year = date[:4]
		}
		out = append(out, s)
		if len(out) == maxResults {
			break
		}
	}
	return out, nil
}

type genre struct {
	ID int `json:"id"`
}

type externalIDs struct {
	IMDbID string `json:"imdb_id"`
}

type movieDetails struct {
	Title            string      `json:"title"`
	Overview         string      `json:"overview"`
	ReleaseDate      string      `json:"release_date"`
	PosterPath       string      `json:"poster_path"`
	Genres           []genre     `json:"genres"`
	OriginalLanguage string      `json:"original_language"`
	OriginCountry    []string    `json:"origin_country"`
	ExternalIDs      externalIDs `json:"external_ids"`
	Providers        providers   `json:"watch/providers"`
	ReleaseDates     struct {
		Results []struct {
			Country string `json:"iso_3166_1"`
			Dates   []struct {
				Date string `json:"release_date"`
				Type int    `json:"type"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
}

type tvDetails struct {
	Name             string      `json:"name"`
	Overview         string      `json:"overview"`
	FirstAirDate     string      `json:"first_air_date"`
	LastAirDate      string      `json:"last_air_date"`
	Status           string      `json:"status"`
	PosterPath       string      `json:"poster_path"`
	Genres           []genre     `json:"genres"`
	OriginalLanguage string      `json:"original_language"`
	OriginCountry    []string    `json:"origin_country"`
	ExternalIDs      externalIDs `json:"external_ids"`
	Providers        providers   `json:"watch/providers"`
}

type providers struct {
	Results map[string]struct {
		Flatrate []struct {
			Name string `json:"provider_name"`
		} `json:"flatrate"`
	} `json:"results"`
}

// providerNames maps TMDB provider names to the shorter names used in the app.
var providerNames = map[string]string{
	"Amazon Prime Video":                "Prime Video",
	"Amazon Prime Video with Ads":       "Prime Video",
	"Disney Plus":                       "Disney+",
	"Netflix basic with Ads":            "Netflix",
	"Netflix Standard with Ads":         "Netflix",
	"Now TV":                            "NOW",
	"NOW":                               "NOW",
	"Apple TV Plus":                     "Apple TV+",
	"Apple TV":                          "Apple TV+",
	"Paramount Plus":                    "Paramount+",
	"Paramount+ Amazon Channel":         "Paramount+",
	"Rai Play":                          "RaiPlay",
	"Mediaset Infinity":                 "Mediaset Infinity",
	"Infinity Selection Amazon Channel": "Mediaset Infinity",
	"Crunchyroll Amazon Channel":        "Crunchyroll",
	"Tim Vision":                        "TIMvision",
	"TimVision":                         "TIMvision",
}

// italian returns the deduplicated Italian subscription providers.
func (p providers) italian() []string {
	out := []string{}
	seen := map[string]bool{}
	for _, f := range p.Results["IT"].Flatrate {
		name := f.Name
		if n, ok := providerNames[name]; ok {
			name = n
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

func genreIDs(gs []genre) []int {
	ids := make([]int, len(gs))
	for i, g := range gs {
		ids[i] = g.ID
	}
	return ids
}

func dateOnly(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

// italianRelease picks the Italian theatrical (type 3), then limited (type 2) release date.
func italianRelease(m movieDetails) string {
	for _, want := range []int{3, 2} {
		for _, r := range m.ReleaseDates.Results {
			if r.Country != "IT" {
				continue
			}
			best := ""
			for _, d := range r.Dates {
				if d.Type == want && (best == "" || d.Date < best) {
					best = d.Date
				}
			}
			if best != "" {
				return dateOnly(best)
			}
		}
	}
	return ""
}

func links(imdbID, mediaType string, id int64) []string {
	l := []string{}
	if strings.HasPrefix(imdbID, "tt") {
		l = append(l, "https://www.imdb.com/title/"+imdbID+"/")
	}
	return append(l, fmt.Sprintf("https://www.themoviedb.org/%s/%d", mediaType, id))
}

// Details fetches the prefill values for a movie or series, cached for an hour.
func (c *Client) Details(ctx context.Context, mediaType string, id int64) (Details, error) {
	if mediaType != "movie" && mediaType != "tv" {
		return Details{}, ErrNotFound
	}
	key := mediaType + "/" + strconv.FormatInt(id, 10)
	c.mu.Lock()
	if e, ok := c.cache[key]; ok && time.Now().Before(e.exp) {
		c.mu.Unlock()
		return e.d, nil
	}
	c.mu.Unlock()

	var d Details
	if mediaType == "movie" {
		var m movieDetails
		params := url.Values{"append_to_response": {"release_dates,external_ids,watch/providers"}}
		if err := c.get(ctx, "/3/movie/"+strconv.FormatInt(id, 10), params, &m); err != nil {
			return d, err
		}
		d = Details{
			Name:        m.Title,
			Description: m.Overview,
			Type:        "film",
			ReleaseDate: italianRelease(m),
			Links:       links(m.ExternalIDs.IMDbID, mediaType, id),
			PosterURL:   c.image("w780", m.PosterPath),
		}
		if d.ReleaseDate == "" {
			d.ReleaseDate = dateOnly(m.ReleaseDate)
		}
		if isAnime(genreIDs(m.Genres), m.OriginalLanguage, m.OriginCountry) {
			d.Type = "anime"
		}
		d.Platforms = m.Providers.italian()
	} else {
		var t tvDetails
		params := url.Values{"append_to_response": {"external_ids,watch/providers"}}
		if err := c.get(ctx, "/3/tv/"+strconv.FormatInt(id, 10), params, &t); err != nil {
			return d, err
		}
		d = Details{
			Name:        t.Name,
			Description: t.Overview,
			Type:        "series",
			ReleaseDate: dateOnly(t.FirstAirDate),
			Links:       links(t.ExternalIDs.IMDbID, mediaType, id),
			PosterURL:   c.image("w780", t.PosterPath),
		}
		if t.Status == "Ended" || t.Status == "Canceled" {
			d.EndDate = dateOnly(t.LastAirDate)
		}
		if isAnime(genreIDs(t.Genres), t.OriginalLanguage, t.OriginCountry) {
			d.Type = "anime"
		}
		d.Platforms = t.Providers.italian()
	}

	d.TMDBID, d.MediaType = id, mediaType
	c.mu.Lock()
	c.cache[key] = cached{d: d, exp: time.Now().Add(cacheTTL)}
	c.mu.Unlock()
	return d, nil
}

// Platforms returns the current Italian subscription platforms of a title.
// Results are cached like Details (cacheTTL), so TMDB is asked at most once per hour per title.
func (c *Client) Platforms(ctx context.Context, mediaType string, id int64) ([]string, error) {
	d, err := c.Details(ctx, mediaType, id)
	if err != nil {
		return nil, err
	}
	return d.Platforms, nil
}

// FetchPoster downloads a TMDB poster. Only URLs under ImageBase are allowed (no SSRF).
func (c *Client) FetchPoster(ctx context.Context, rawURL string) ([]byte, string, error) {
	u, err := url.Parse(rawURL)
	base, _ := url.Parse(c.ImageBase)
	if err != nil || base == nil || u.Scheme != base.Scheme || u.Host != base.Host ||
		!strings.HasPrefix(u.Path, base.Path) || strings.Contains(u.Path, "..") || u.User != nil {
		return nil, "", ErrBadPoster
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("poster: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("poster: status %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxPoster+1))
	if err != nil {
		return nil, "", fmt.Errorf("poster: %w", err)
	}
	if len(data) > maxPoster {
		return nil, "", ErrBadPoster
	}
	mime := http.DetectContentType(data)
	if !allowedPosterMIME[mime] {
		return nil, "", ErrBadPoster
	}
	return data, mime, nil
}
