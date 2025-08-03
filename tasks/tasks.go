package tasks

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

const fileName = "tasks.json"

func LoadTasks() []Task {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return []Task{}
	}
	var tasks []Task
	json.Unmarshal(data, &tasks)
	return tasks
}

func SaveTasks(tasks []Task) {
	data, _ := json.MarshalIndent(tasks, "", "  ")
	os.WriteFile(fileName, data, 0644)
}

func AddTask(tasks []Task, title string) []Task {
	id := 1
	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}
	t := Task{ID: id, Title: title}
	return append(tasks, t)
}

func ListTasks(tasks []Task) {
	for _, t := range tasks {
		status := "❌"
		if t.Completed {
			status = "✅"
		}
		fmt.Printf("[%s] %d: %s\n", status, t.ID, t.Title)
	}
}

func CompleteTask(tasks []Task, id int) []Task {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Completed = true
		}
	}
	return tasks
}

func DeleteTask(tasks []Task, id int) []Task {
	result := []Task{}
	for _, t := range tasks {
		if t.ID != id {
			result = append(result, t)
		}
	}
	return result
}
