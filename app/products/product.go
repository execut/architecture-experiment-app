package products

// Product — модель товара.
type Product struct {
    ID              string
    UserID          string
    Name            string
    Category        string
    Status          string
    ApproveReason   string
    RejectionReason string
    Version         int
}
