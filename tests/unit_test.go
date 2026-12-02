package tests

import (
	"fmt"
	"testing"

	"github.com/NostalgicWinters/todoList--GOLang/internal/database"
)

func TestAddTasks(t *testing.T) {
	tests := []struct {
		name, description string
	}{
		{"1st Task", "Testing 1"},
		{"2nd Task", "Testing 2"},
		{"3rd Task", "Testing 3"},
		{"4th Task", "Testing 4"},
		{"5th Task", "Testing 5"},
	}

	for _, tt := range tests {
		testname := fmt.Sprintf("%v,%v", tt.name, tt.description)

		t.Run(testname, func(t *testing.T) {
			ans := database.AddTask(tt.name, tt.description)
			if ans.Name != tt.name || ans.Description != tt.description {
				t.Error("Got a different value.")
			}
		})
	}
}
