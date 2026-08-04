package domain

// ProductCreated — событие о создании товара.
type ProductCreated struct {
    ID     string
    UserID string
    Name   string
}

// ProductLoaded — событие о загрузке текущего состояния товара из хранилища.
type ProductLoaded struct {
    ID     string
    UserID string
    Name   string
    Status ProductStatus
}

// ProductUpdated — событие об обновлении названия товара.
type ProductUpdated struct {
    ID     string
    UserID string
    Name   string
}
