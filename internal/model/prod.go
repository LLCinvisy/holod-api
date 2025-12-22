package model

import "time"

type Prod struct {
	ID int
	Name string
	Qty float64
	Unit string

	Pack bool
	PackOpen bool
	PackAt time.Time

	BuyAt time.Time
	ExpAt time.Time

	PlaceID int
}
