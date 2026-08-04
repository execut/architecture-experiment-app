package domain

// ListFilter — параметры фильтрации списка товаров.
type ListFilter struct {
    Status   ProductStatus
    Category string
}
