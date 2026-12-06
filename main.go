package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

type Status string

const (
	StatusToDo Status = "todo"
	StatusDone Status = "done"
)

const (
	tasksPath string = "tasks.json"
)

type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Status    Status     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at"`
}

type storeData struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

func parseID(fields []string) (int, error) {
	if len(fields) < 2 {
		return 0, errors.New("enter task id")
	}
	taskID, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, errors.New("invalid id")
	}
	return taskID, nil
}

func findIndex(tasks []Task, id int) (int, error) {
	foundIndex := -1
	for index := range tasks {
		if id == tasks[index].ID {
			foundIndex = index
			break
		}
	}
	if foundIndex == -1 {
		return 0, ErrTaskNotFound
	}
	return foundIndex, nil
}

func addTask(tasks []Task, title string, id int) ([]Task, Task, error) {
	task := Task{
		ID:        id,
		Title:     title,
		Status:    StatusToDo,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, task)

	return tasks, task, nil
}

func completeTask(tasks []Task, index int) Task {
	if tasks[index].Status != StatusDone {
		now := time.Now()
		tasks[index].DoneAt = &now
		tasks[index].Status = StatusDone
	}
	return tasks[index]
}

func deleteTask(tasks []Task, index int) ([]Task, string) {
	title := tasks[index].Title
	return slices.Delete(tasks, index, index+1), title
}

func loadTasks(path string) ([]Task, int, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, 1, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", path, err)
	}

	storedData := &storeData{
		NextID: 1,
	}

	err = json.Unmarshal(data, storedData)
	if err != nil {
		return []Task{}, 1, err
	}
	if storedData.NextID < 1 {
		storedData.NextID = 1
	}
	return storedData.Tasks, storedData.NextID, nil
}

func saveTasks(path string, tasks []Task, nextID int) error {
	data := storeData{
		NextID: nextID,
		Tasks:  tasks,
	}
	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}
	tempPath := path + ".tmp"
	err = os.WriteFile(tempPath, jsonData, 0644)
	if err != nil {
		return err
	}

	os.Rename(tempPath, path)
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	tasks, id, err := loadTasks(tasksPath)
	if err != nil {
		fmt.Println(err)
		return
	}

	for {
		fmt.Print("Enter your command: ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("input error")
			}
			break
		}

		text := scanner.Text()

		fields := strings.Fields(text)

		if len(fields) == 0 {
			continue
		}

		command := fields[0]

		if command == "exit" {
			break
		}

		switch command {
		case "add":
			var (
				err  error
				task Task
			)

			if len(fields) < 2 {
				fmt.Println("You need to enter a task name")
				break
			}

			title := strings.Join(fields[1:], " ")

			if utf8.RuneCountInString(title) > 200 {
				fmt.Println("Title is too long (maximum 200 symbols)")
				break
			}

			tasks, task, err = addTask(tasks, title, id)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			err = saveTasks(tasksPath, tasks, id+1)

			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			fmt.Printf("You added: %s (id=%d)\n", task.Title, id)
			id++
		case "done":
			taskID, err := parseID(fields)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}
			index, err := findIndex(tasks, taskID)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			task := completeTask(tasks, index)

			err = saveTasks(tasksPath, tasks, id)

			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			fmt.Printf("You done: %s\n", task.Title)

		case "delete":
			taskID, err := parseID(fields)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			index, err := findIndex(tasks, taskID)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			var title string

			tasks, title = deleteTask(tasks, index)

			err = saveTasks(tasksPath, tasks, id)

			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}
			fmt.Printf("You deleted: %s\n", title)

		case "list":
			if len(tasks) == 0 {
				fmt.Println("Tasks list is empty")
				break
			}
			fmt.Println("===== Tasks =====")
			for _, t := range tasks {
				fmt.Printf("%s ID=%d Status: %s\n", t.Title, t.ID, t.Status)
			}
		case "help":
			fmt.Println("Commands: add ... , done ... , delete ... , list, exit")
		default:
			fmt.Println("Unknown command")
		}
	}
}
