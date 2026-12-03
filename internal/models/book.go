package models

// Book — книга в библиотеке.
type Book struct {
	ID              int    `json:"id"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	Year            int    `json:"year"`
	Genre           string `json:"genre"`
	TotalCopies     int    `json:"totalCopies"`
	AvailableCopies int    `json:"availableCopies"`
}

// BookInput — тело запроса на создание/обновление книги.
type BookInput struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	Year        int    `json:"year"`
	Genre       string `json:"genre"`
	TotalCopies int    `json:"totalCopies"`
}

// BookFilter — параметры фильтрации книг (query-параметры).
type BookFilter struct {
	Title  string
	Author string
	Genre  string
	Year   int
}
