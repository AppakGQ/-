package models

// Reader — читатель библиотеки.
type Reader struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Age       int    `json:"age"`
	IsActive  bool   `json:"isActive"`
}

// ReaderInput — тело запроса на создание/обновление читателя.
// IsActive — указатель, чтобы отличить «не передано» (nil) от false.
type ReaderInput struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Age       int    `json:"age"`
	IsActive  *bool  `json:"isActive"`
}
