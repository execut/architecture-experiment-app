package domain

// ListFilter — параметры фильтрации списка товаров.
type ListFilter struct {
	Status    ProductStatus
	Category  string
	PriceFrom uint64
	PriceTo   uint64
	SortBy    string
	SortOrder string
	CreatedFrom string
	CreatedTo   string
}
