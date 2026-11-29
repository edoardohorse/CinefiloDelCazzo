// Package films implements the per-user film watchlist.
package films

import (
	"errors"
	"time"
)

type Type string

const (
	TypeFilm   Type = "film"
	TypeAnime  Type = "anime"
	TypeSeries Type = "series"
)

func (t Type) Valid() bool { return t == TypeFilm || t == TypeSeries || t == TypeAnime }

var (
	ErrNotFound  = errors.New("film not found")
	ErrDuplicate = errors.New("a film with this name already exists")
)

// Date is a calendar date serialised as YYYY-MM-DD.
type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) {
	return []byte(`"` + d.Format(time.DateOnly) + `"`), nil
}

type Film struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Slug is the URL key from the title, unique per owner (CDC-13).
	Slug        string   `json:"slug"`
	Description *string  `json:"description"`
	Type        Type     `json:"type"`
	ReleaseDate *Date    `json:"releaseDate"`
	EndDate     *Date    `json:"endDate"`
	Links       []string `json:"links"`
	Seen        bool     `json:"seen"`
	InLibrary   bool     `json:"inLibrary"`
	Platforms   []string `json:"platforms"`
	TMDBID      *int64   `json:"tmdbId"`
	TMDBType    *string  `json:"tmdbType"`
	// QueuePos orders the unseen films of one type; nil means not ordered yet.
	QueuePos     *int      `json:"queuePos"`
	ThumbnailURL *string   `json:"thumbnailUrl"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// Input is the writable part of a film. Nil Thumbnail on update keeps the existing one.
type Input struct {
	Name        string
	Description *string
	Type        Type
	ReleaseDate *time.Time
	EndDate     *time.Time
	Links       []string
	Seen        bool
	InLibrary   bool
	Platforms   []string
	// TMDBID/TMDBType link the film to a TMDB title (both nil when typed by hand).
	TMDBID        *int64
	TMDBType      *string
	Thumbnail     []byte
	ThumbnailMIME string
	// RemoveThumbnail clears the stored thumbnail on update.
	RemoveThumbnail bool
	// PosterURL is a remote cover to download when no file is uploaded.
	PosterURL string
}

type Thumbnail struct {
	Data      []byte
	MIME      string
	UpdatedAt time.Time
}

type Sort struct {
	Field string // name | release_date | created_at
	Desc  bool
}

// ListQuery selects and orders the films returned by List.
type ListQuery struct {
	Sort Sort
	// Q keeps only films whose name contains it (case-insensitive); empty means all.
	Q string
	// Upcoming keeps only films releasing today or later.
	Upcoming bool
}
