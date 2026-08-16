package domain

type ProductCreated struct {
    ID     ProductID
    UserID UserID
    Name   ProductName
}

type ProductUpdated struct {
    ID   ProductID
    Name ProductName
}
