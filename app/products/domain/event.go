package domain

type ProductCreatedPayload struct {
	Name string
	User string
}

type ProductRenamedPayload struct {
	OldName string
	NewName string
	User    string
}
