package domain

import (
	"time"
)

// Game is a board game the app knows about, owned or not. A nil field is unknown.
// ID is internal to the server and never serialized; clients use PublicID.
type Game struct {
	ID                    int64      `json:"-"`
	PublicID              string     `json:"publicId"`
	BGGID                 *int64     `json:"bggId"`
	Name                  string     `json:"name"`
	YearPublished         *int       `json:"yearPublished"`
	ImageURL              *string    `json:"imageUrl"`
	ThumbnailURL          *string    `json:"thumbnailUrl"`
	MinPlayers            *int       `json:"minPlayers"`
	MaxPlayers            *int       `json:"maxPlayers"`
	MinPlayingTimeMinutes *int       `json:"minPlayingTimeMinutes"`
	MaxPlayingTimeMinutes *int       `json:"maxPlayingTimeMinutes"`
	Weight                *float64   `json:"weight"`
	Description           *string    `json:"description"`
	BGGSyncedAt           *time.Time `json:"bggSyncedAt"`
	CreatedAt             time.Time  `json:"createdAt"`
	UpdatedAt             time.Time  `json:"updatedAt"`
}
