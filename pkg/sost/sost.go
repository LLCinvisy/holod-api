package sost

import "time"

type Sost string

const (
	Red Sost = "red"
	Yellow Sost = "yellow"
	Green Sost = "green"
)

func Calc(exp time.Time) Sost {
	days := time.Until(exp).Hours() / 24
	if days < 0 {
		return Red
	}
	if days <= 2 {
		return Yellow
	}
	return Green
}
