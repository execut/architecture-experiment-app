package domain

type ProductCreated struct {
    Name              Name
    UserID            UserID
    Category          Category
    Price             Price
    Quantity          Quantity
    LowStockThreshold LowStockThreshold
    Description       Description
}

type ProductUpdated struct {
    Name Name
}

type ProductCategoryChanged struct {
    Category Category
}

type ProductDescriptionChanged struct {
    Description Description
}

type ProductPriceChanged struct {
    Price Price
}

type ProductQuantityChanged struct {
    Quantity Quantity
}

type ProductApproved struct {
    Name        Name
    ModeratorID ModeratorID
    Reason      ApproveReason
}

type ProductAutoApproved struct {
    Name   Name
    Reason ApproveReason
}

type ProductRejected struct {
    Name        Name
    ModeratorID ModeratorID
    Reason      RejectionReason
}

type ProductDeleted struct {
    Reason string
}

type ProductRestored struct{}

type ProductBlocked struct {
    Reason string
}

type ProductUnblocked struct{}
