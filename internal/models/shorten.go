package models

import "time"

type ShortenURL struct {
	ID int `json:"id"`
	URL string `json:"url"`
	ShortCode string `json:"short_code"`
	Clicks int `json:"clicks"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ShortenURLRequest struct {
	URL string `json:"url"`
}