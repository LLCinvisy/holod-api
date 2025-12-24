package model

import "time"

type HistoryEvent struct {
	ID        string    `json:"id"`
	ProduktID string    `json:"produkt_id"`
	Deystvie  string    `json:"deystvie"` // ispolzovan | utilizirovan | dobavlen
	Kolvo     float64   `json:"kolvo"`
	HranID    string    `json:"hran_id"`
	Vremya    time.Time `json:"vremya"`
	Prichina  string    `json:"prichina,omitempty"`
}
