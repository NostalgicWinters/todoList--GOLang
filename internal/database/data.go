package database

import (
	"sync"

	"github.com/NostalgicWinters/todoList--GOLang/internal/models"
)

var (
	counter  int
	taskList = make(map[int]models.Task)
	mu       sync.RWMutex
)

func AddTask(n, d string) models.Task {
	mu.Lock()
	defer mu.Unlock()

	counter++

	t := models.Task{
		ID:          counter,
		Name:        n,
		Description: d,
	}

	taskList[t.ID] = t
	return t
}

func GetTasks() map[int]models.Task {
	mu.RLock()
	defer mu.RUnlock()

	result := make(map[int]models.Task, len(taskList))

	for id, t := range taskList {
		result[id] = t
	}

	return result
}

func GetTask(id int) (models.Task, bool) {
	mu.RLock()
	defer mu.RUnlock()

	t, ok := taskList[id]
	return t, ok
}

func CheckTask(id int) (models.Task, bool) {
	mu.Lock()
	defer mu.Unlock()

	t, ok := taskList[id]

	if !ok {
		return t, false
	}

	t.Status = true
	taskList[id] = t

	return t, true
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := taskList[id]; !ok {
		return false
	}

	delete(taskList, id)
	return true
}
