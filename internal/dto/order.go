package dto

type Order struct {
	Id         int     `json:"id"`
	Items      []Items `json:"items"`
	TotalPrice int64   `json:"total_price"`
}

type Items struct {
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

type FilterPriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

type Filter struct {
	Search string           `json:"search"`
	Price  FilterPriceRange `json:"price"`
}
