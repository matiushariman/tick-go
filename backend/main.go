package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"tick-go/internal/db"
	"tick-go/internal/handler"
)

func main() {
	db, err := db.Connect("todos.db")

	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	defer db.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	t := handler.NewTodos(db)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", handler.Health)
		r.Get("/todos", t.GetTodos)
	})

	log.Fatal(http.ListenAndServe(":8080", r))
}
