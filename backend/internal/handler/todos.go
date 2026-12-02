package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type Todos struct {
	db *sql.DB
}

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func NewTodos(db *sql.DB) *Todos {
	return &Todos{db: db}
}

func (t *Todos) GetTodos(w http.ResponseWriter, r *http.Request) {
	rows, err := t.db.Query("SELECT id, title, completed from todos")

	if err != nil {
		http.Error(w, "Failed to query todos", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	todos := []Todo{}

	for rows.Next() {
		var todo Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed)
		if err != nil {
			http.Error(w, "Failed to scan todo", http.StatusInternalServerError)
			return
		}
		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to iterate todos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}
