package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
)

var (
	counter  int = 0
	taskList     = make(map[int]*Task)
	mu       sync.RWMutex
)

type Task struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      bool   `json:"status"`
}

func addTask(n string, d string) *Task {
	counter += 1
	t := &Task{ID: counter, Name: n, Description: d, Status: false}
	taskList[t.ID] = t
	return t
}

func (t *Task) deleteTask() {
	delete(taskList, t.ID)
}

func (t *Task) checkTask() {
	t.Status = true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func getTasksHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	writeJSON(w, http.StatusOK, taskList)
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	mu.RLock()
	defer mu.RUnlock()

	task, exists := taskList[id]

	if !exists {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil || input.Name == "" {
		http.Error(w, "Invalid Input", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	task := addTask(input.Name, input.Description)
	writeJSON(w, http.StatusCreated, task)
}

func checkTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	task, exists := taskList[id]
	if !exists {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	task.checkTask()
	writeJSON(w, http.StatusOK, task)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, error := strconv.Atoi(r.PathValue("id"))
	if error != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	task, exists := taskList[id]
	if !exists {
		http.Error(w, "Task Not found", http.StatusNotFound)
		return
	}

	task.deleteTask()
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", getTasksHandler)
	mux.HandleFunc("GET /tasks/{id}", getTaskHandler)
	mux.HandleFunc("POST /tasks", addTaskHandler)
	mux.HandleFunc("PATCH /tasks/{id}", checkTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}", deleteTaskHandler)

	log.Println("Server is running on port 8000")
	log.Fatal(http.ListenAndServe(":8000", mux))
}
