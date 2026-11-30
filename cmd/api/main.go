package main

import (
	"log"
	"net/http"

	"github.com/NostalgicWinters/todoList--GOLang/internal/routes"
)

func main() {
	mux := routes.NewRouter()

	log.Println("Server is running on port 8000")

	log.Fatal(http.ListenAndServe(":8000", mux))
}
