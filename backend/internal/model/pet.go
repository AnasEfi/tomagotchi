package model

import "time"

type Pet struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	PhotoURL    string    `json:"photo_url"`
	Hunger      int       `json:"hunger"`
	Happiness   int       `json:"happines"`
	Energy      int       `json:"energy"`
	LastUpdated time.Time `json:"last_updated"`
}
