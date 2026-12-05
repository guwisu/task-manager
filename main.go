package main

import (
	"bufio"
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

type Task struct {
	ID        int
	Title     string
	Status    Status
	CreatedAt time.Time
	DoneAt    *time.Time
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	tasks := []Task{}
	id := 1

	for {
		fmt.Print("Enter your command: ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Input error")
			}
			break
		}

		text := scanner.Text()

		fields := strings.Fields(text)

		if len(fields) == 0 {
			break
		}

		command := fields[0]

		if command == "exit" {
			break
		}

		switch command {
		case "add":
			if len(fields) < 2 {
				fmt.Println("You need to enter a task name")
				break
			}
			title := strings.Join(fields[1:], " ")

			if utf8.RuneCountInString(title) > 200 {
				fmt.Println("Title is too long (maximum 200 symbols)")
				break
			}

			tasks = append(tasks, Task{
				ID:        id,
				Title:     title,
				Status:    StatusToDo,
				CreatedAt: time.Now(),
			})
			fmt.Printf("You added: %s (id=%d)\n", title, id)
			id++
		case "done":
			if len(fields) < 2 {
				fmt.Println("You need to enter a task id")
				break
			}
			taskID, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Println("Error: invalid id")
				break
			}
			var task Task
			for i := range tasks {
				if taskID == tasks[i].ID {
					if tasks[i].Status != StatusDone {
						now := time.Now()
						tasks[i].DoneAt = &now
						tasks[i].Status = StatusDone
					}
					task = tasks[i]
					break
				}
			}
			if task.ID == 0 {
				fmt.Printf("Task with id=%d not found\n", taskID)
				break
			}
			fmt.Printf("You done: %s\n", task.Title)
		case "delete":
			if len(fields) < 2 {
				fmt.Println("You need to enter a task id")
				break
			}
			taskID, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Println("Error: invalid id")
				break
			}
			var task Task
			for i := range tasks {
				if taskID == tasks[i].ID {
					task = tasks[i]
					tasks = slices.Delete(tasks, i, i+1)
					break
				}
			}
			if task.ID == 0 {
				fmt.Printf("Task with id=%d not found\n", taskID)
				break
			}
			fmt.Printf("You deleted: %s\n", task.Title)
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
