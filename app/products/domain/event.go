package domain

// ProductCreated — событие о создании товара.
type ProductCreated struct {
    ID     string
    UserID string
    Name   string
}

// ProductLoaded — событие о загрузке текущего состояния товара из хранилища.
type ProductLoaded struct {
    ID              string
    UserID          string
    Name            string
    Status          ProductStatus
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
}

// ProductUpdated — событие об обновлении названия товара.
type ProductUpdated struct {
    ID     string
    UserID string
    Name   string
}

// ProductApproved — событие об одобрении товара.
type ProductApproved struct {
    ID          string
    ModeratorID string
    Reason      ProductApproveReason
}

// ProductRejected — событие об отклонении товара.
type ProductRejected struct {
    ID          string
    ModeratorID string
    Reason      ProductRejectionReason
}
