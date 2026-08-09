package contract

// ProductUpdate — набор изменяемых полей товара при расширенном обновлении.
// Указатели nil означают «поле не изменяется».
type ProductUpdate struct {
    Name        string
    NewStatus   ProductStatus
    Category    *string
    Price       *uint64
    Quantity    *uint64
    Description *string
}

// ProductEventRecord — событие, записываемое в таблицу event для истории товара.
type ProductEventRecord struct {
    Type    ProductEvent
    Payload ProductEventPayload
}

// ProductEventPayload — содержимое события (JSON в таблице event).
type ProductEventPayload struct {
    Name            string
    ModeratorID     string
    ApproveReason   ProductApproveReason
    RejectionReason ProductRejectionReason
    Price           uint64
    Quantity        uint64
    Category        string
    Reason          string
}
