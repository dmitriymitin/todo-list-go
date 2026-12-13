package domain

type User struct {
	ID         int64
	RowVersion int64

	FullName    string
	PhoneNumber *string
}
