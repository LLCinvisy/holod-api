package domain

// TipHran — тип хранения
type TipHran string

const (
	TipFridge       TipHran = "fridge"        // холодильник
	TipFreezerVert  TipHran = "freezer_vert"  // вертикальная морозилка
	TipFreezerChest TipHran = "freezer_chest" // ларь
	TipColdStorage  TipHran = "cold_storage"  // холодный сарай
)

// Storage — место хранения продуктов
type Storage struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Tip      TipHran `json:"tip"`
	Location string  `json:"location"`
}
