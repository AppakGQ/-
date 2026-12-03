// Library Management API — точка входа.
// Запуск: go run ./cmd/server
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/router"
	"github.com/AppakGQ/library-management-api/internal/services"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

func main() {
	store := storage.NewMemoryStorage()
	bookSvc := services.NewBookService(store)
	readerSvc := services.NewReaderService(store)
	loanSvc := services.NewLoanService(store)

	if os.Getenv("SEED") != "false" {
		seed(bookSvc, readerSvc)
	}

	handler := router.New(
		handlers.NewBookHandler(bookSvc),
		handlers.NewReaderHandler(readerSvc),
		handlers.NewLoanHandler(loanSvc),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Library Management API запущен на http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// seed добавляет демонстрационные данные (отключается SEED=false).
func seed(books *services.BookService, readers *services.ReaderService) {
	demoBooks := []models.BookInput{
		{Title: "Чистый код", Author: "Robert Martin", Year: 2008, Genre: "IT", TotalCopies: 3},
		{Title: "Чистая архитектура", Author: "Robert Martin", Year: 2017, Genre: "IT", TotalCopies: 2},
		{Title: "Абай жолы", Author: "Мухтар Ауэзов", Year: 1942, Genre: "Роман", TotalCopies: 4},
		{Title: "The Go Programming Language", Author: "Alan Donovan", Year: 2015, Genre: "IT", TotalCopies: 1},
	}
	for _, b := range demoBooks {
		if _, err := books.Create(b); err != nil {
			log.Printf("seed book: %v", err)
		}
	}
	inactive := false
	demoReaders := []models.ReaderInput{
		{FirstName: "Аппак", LastName: "Абдали", Email: "appak@example.com", Age: 20},
		{FirstName: "Айгерим", LastName: "Сапарова", Email: "aigerim@example.com", Age: 22},
		{FirstName: "Ерлан", LastName: "Касымов", Email: "erlan@example.com", Age: 35, IsActive: &inactive},
	}
	for _, r := range demoReaders {
		if _, err := readers.Create(r); err != nil {
			log.Printf("seed reader: %v", err)
		}
	}
}
