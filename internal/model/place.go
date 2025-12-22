package model

type PlaceType string

const (
	PlaceKitchen PlaceType = "kitchen"
	PlaceFreezV  PlaceType = "freez_vert"
	PlaceFreezH  PlaceType = "freez_horiz"
	PlaceShed    PlaceType = "shed"
)

type Place struct {
	ID   int
	Name string
	Type PlaceType
}
