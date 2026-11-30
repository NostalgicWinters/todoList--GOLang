package routes

import (
	"net/http"

	"github.com/NostalgicWinters/todoList--GOLang/internal/handlers"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", handlers.GetTasksHandler)
	mux.HandleFunc("GET /tasks/{id}", handlers.GetTaskHandler)
	mux.HandleFunc("POST /tasks", handlers.AddTaskHandler)
	mux.HandleFunc("PATCH /tasks/{id}", handlers.CheckTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", handlers.DeleteTaskHandler)

	return mux
}
