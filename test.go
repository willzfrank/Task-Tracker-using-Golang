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

func handleAdd(description string) (Task, error) {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return Task{}, err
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

	updatedTasks := append(tasks, newTask)
	content, err := json.Marshal(updatedTasks)
	if err != nil {
		fmt.Println("Error marshalling task:", err)
		return newTask, err
	}

	err = os.WriteFile("tasks.json", content, 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return newTask, err
	}

	return newTask, nil
}

func handleList(command string) error {

	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return err
	}

	switch command {
	case "done":
		found := false
		for _, task := range tasks {

			if task.Status == "done" {
				fmt.Printf("ID: %d, Description: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n", task.ID, task.Description, task.Status, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339))
				found = true
			}

		}
		if !found {
			fmt.Println("No tasks found")
		}
	case "todo":
		found := false
		for _, task := range tasks {
			if task.Status == "todo" {
				fmt.Printf("ID: %d, Description: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n", task.ID, task.Description, task.Status, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339))
				found = true
			}

		}
		if !found {
			fmt.Println("No tasks found")
		}
	case "inprogress":
		found := false
		for _, task := range tasks {
			if task.Status == "inprogress" {
				fmt.Printf("ID: %d, Description: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n", task.ID, task.Description, task.Status, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339))
				found = true
			}

		}
		if !found {
			fmt.Println("No tasks found")
		}
	default:
		found := false
		for _, task := range tasks {
			fmt.Printf("ID: %d, Description: %s, Status: %s, CreatedAt: %s, UpdatedAt: %s\n", task.ID, task.Description, task.Status, task.CreatedAt.Format(time.RFC3339), task.UpdatedAt.Format(time.RFC3339))
			found = true
		}

		if !found {
			fmt.Println("No tasks found")
		}

	}

	return nil
}

func mutateTasks() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <command> <description>")
		return
	}

	switch os.Args[1] {
	case "add":
		newTask, err := handleAdd(os.Args[2])
		if err != nil {
			fmt.Println("Error adding task:", err)
			return
		}
		fmt.Printf("Task added successfully (ID: %d)\n", newTask.ID)
	case "list":
		filter := ""
		if len(os.Args) >= 3 {
			filter = os.Args[2]
		}

		err := handleList(filter)
		if err != nil {
			fmt.Println("Error listing tasks:", err)
			return
		}
		return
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
