// Step 2 — you merged two very different things together. "Initiate the list" and "check if file exists" and "append" are actually three separate steps that happen in a specific order:

// 2a. Try to read tasks.json (this is before anything else — you need to know what's already there)
// 2b. Branch: if the file doesn't exist → your tasks slice starts empty. If it does exist → Unmarshal those bytes into your tasks slice.
// 2c. Now — and only now — compute the new id (loop through whatever tasks you loaded, find highest id, add 1).
// 2d. Build the new Task struct: id (from 2c), description (from os.Args[2]), status ("todo"), createdAt/updatedAt (current time).
// 2e. Append that new Task onto the slice.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Task struct {
	ID          int       `json:"id,omitempty"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		} else {
			return []Task{}, fmt.Errorf("failed to read file: %w", err)
		}
	}

	var tasks []Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return []Task{}, fmt.Errorf("failed to unmarshal file: %w", err)
	}

	return tasks, nil
}

func handleAdd(description string) ([]Task, error) {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return []Task{}, err
	}

	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}

	newTask := Task{
		ID:          maxID + 1,
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	content, err := json.Marshal(newTask)
	if err != nil {
		fmt.Println("Error marshalling task:", err)
		return []Task{}, err
	}

	err = os.WriteFile("tasks.json", content, 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return []Task{}, err
	}

	return append(tasks, newTask), nil
}

func mutateTasks() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <command> <description>")
		return
	}

	switch os.Args[1] {
	case "add":
		tasks, err := handleAdd(os.Args[2])
		if err != nil {
			fmt.Println("Error adding task:", err)
			return
		}
		fmt.Println("Task successfully added:", tasks)
	case "list":
		fmt.Println("Listing tasks")
	case "update":
		fmt.Println("Updating task:", os.Args[2])
	case "delete":
		fmt.Println("Deleting task:", os.Args[2])
	default:
		fmt.Println("Unrecognized command")
	}
}

func main() {
	mutateTasks()
}
