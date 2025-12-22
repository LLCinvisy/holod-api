package model

import "time"

type EventType string

const (
	EventAdd EventType = "add"
	EventEat EventType = "eat"
	EventLost EventType = "lost"
)

type Event struct {
	ID int
	ProdID int
	Type EventType
	At time.Time
}
