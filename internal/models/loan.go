package models

import "time"

// Loan — операция выдачи книги читателю.
type Loan struct {
	ID         int        `json:"id"`
	BookID     int        `json:"bookId"`
	ReaderID   int        `json:"readerId"`
	BorrowedAt time.Time  `json:"borrowedAt"`
	DueDate    time.Time  `json:"dueDate"`
	ReturnedAt *time.Time `json:"returnedAt"`
	IsReturned bool       `json:"isReturned"`
}

// LoanInput — тело запроса на выдачу книги.
// Days — срок выдачи в днях (необязательно, по умолчанию 14).
type LoanInput struct {
	BookID   int `json:"bookId"`
	ReaderID int `json:"readerId"`
	Days     int `json:"days"`
}

// TopBook — элемент рейтинга самых популярных книг.
type TopBook struct {
	BookID    int    `json:"bookId"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	LoanCount int    `json:"loanCount"`
}

// MonthCount — количество выдач за месяц.
type MonthCount struct {
	Month int    `json:"month"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Statistics — статистика библиотеки.
type Statistics struct {
	TotalBooks          int          `json:"totalBooks"`
	TotalCopies         int          `json:"totalCopies"`
	AvailableCopies     int          `json:"availableCopies"`
	AvailabilityPercent float64      `json:"availabilityPercent"`
	TotalReaders        int          `json:"totalReaders"`
	ActiveLoans         int          `json:"activeLoans"`
	OverdueLoans        int          `json:"overdueLoans"`
	TopBooks            []TopBook    `json:"topBooks"`
	LoansByMonth        []MonthCount `json:"loansByMonth"`
}
