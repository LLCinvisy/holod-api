
package model

import "time"

type Produkt struct {
	ID       string    `json:"id"`
	Nazvanie string    `json:"nazvanie"`
	Kolvo    float64   `json:"kolvo"`
	HranID   string    `json:"hran_id"`
	SrokDo   time.Time `json:"srok_do"`
	UpakOpen bool      `json:"upak_open"`
	Status   string    `json:"status"`
	Shtrih   string    `json:"shtrih"`
	AddedAt  time.Time `json:"added_at"`
}
