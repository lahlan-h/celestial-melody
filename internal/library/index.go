package library

import (
	"encoding/json/jsontext"
	"slices"
	"time"
)

// indexVersion goes up only when an older app could no longer make sense of the file. New fields do not
// need that: an app keeps the ones it does not know, so going back a release and forward again loses nothing.
const indexVersion = 1

// index is the content of index.json. Once it is current it is never modified: a change is made to a
// clone, in which each album still shares its photos with the original.
type index struct {
	Version int            `json:"version"`
	Albums  []storedAlbum  `json:"albums"`
	Newer   jsontext.Value `json:",embed"`
}

type storedAlbum struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	InRotation bool           `json:"in_rotation"`
	Photos     []storedPhoto  `json:"photos"`
	Newer      jsontext.Value `json:",embed"`
}

type storedPhoto struct {
	ID      string    `json:"id"`
	AddedAt time.Time `json:"added_at"`
	// Bytes is the size of the photo's files together, kept here so that nobody has to ask the card.
	Bytes int64          `json:"bytes"`
	Newer jsontext.Value `json:",embed"`
}

func (index *index) clone() *index {
	copied := *index
	copied.Albums = slices.Clone(index.Albums)
	return &copied
}

// find returns an album's position, or -1.
func (index *index) find(albumID string) int {
	return slices.IndexFunc(index.Albums, func(album storedAlbum) bool { return album.ID == albumID })
}

// roomIn reports why an album cannot take another photo, or nil.
func (index *index) roomIn(albumID string) error {
	position := index.find(albumID)
	if position < 0 {
		return ErrAlbumNotFound
	}
	if len(index.Albums[position].Photos) >= MaximumPhotosPerAlbum {
		return ErrAlbumFull
	}
	return nil
}

func (index *index) playlist() []string {
	photoIDs := []string{}
	for _, album := range index.Albums {
		if !album.InRotation {
			continue
		}
		for _, photo := range album.Photos {
			photoIDs = append(photoIDs, photo.ID)
		}
	}
	return photoIDs
}

// find returns a photo's position, or -1.
func (album storedAlbum) find(photoID string) int {
	return slices.IndexFunc(album.Photos, func(photo storedPhoto) bool { return photo.ID == photoID })
}

func (album storedAlbum) summary() Album {
	summary := Album{
		ID:         album.ID,
		Name:       album.Name,
		InRotation: album.InRotation,
		PhotoCount: len(album.Photos),
	}
	if len(album.Photos) > 0 {
		cover := album.Photos[0].ID
		summary.CoverPhotoID = &cover
	}
	return summary
}
