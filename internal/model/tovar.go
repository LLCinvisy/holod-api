package model

type Tovar struct {
	ID        string `json:"id"`
	Shtrih    string `json:"shtrih"`
	Nazvanie  string `json:"nazvanie"`
	Brend     string `json:"brend"`
	Kategoria string `json:"kategoria"`

	Edinica string  `json:"edinica"` // sht, kg, l
	Obyem   float64 `json:"obyem"`   // 1, 0.5 и т.д.

	Aktiv bool `json:"aktiv"`
}
