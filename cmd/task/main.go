package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"task-manager/internal/cli"
	"task-manager/internal/storage"
	"task-manager/internal/task"
)

const (
	tasksPath string = "tasks.json"
)

func addTask(tasks []task.Task, title string, id int) ([]task.Task, task.Task, error) {
	task := task.Task{
		ID:        id,
		Title:     title,
		Status:    task.StatusToDo,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, task)

	return tasks, task, nil
}

func completeTask(tasks []task.Task, index int) task.Task {
	if tasks[index].Status != task.StatusDone {
		now := time.Now()
		tasks[index].DoneAt = &now
		tasks[index].Status = task.StatusDone
	}
	return tasks[index]
}

func deleteTask(tasks []task.Task, index int) ([]task.Task, string) {
	title := tasks[index].Title
	return slices.Delete(tasks, index, index+1), title
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	tasks, id, err := storage.LoadTasks(tasksPath)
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
				task task.Task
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

			err = storage.SaveTasks(tasksPath, tasks, id+1)

			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			fmt.Printf("You added: %s (id=%d)\n", task.Title, id)
			id++
		case "done":
			taskID, err := cli.ParseID(fields)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}
			index, err := storage.FindIndex(tasks, taskID)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			task := completeTask(tasks, index)

			err = storage.SaveTasks(tasksPath, tasks, id)

			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			fmt.Printf("You done: %s\n", task.Title)

		case "delete":
			taskID, err := cli.ParseID(fields)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			index, err := storage.FindIndex(tasks, taskID)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				break
			}

			var title string

			tasks, title = deleteTask(tasks, index)

			err = storage.SaveTasks(tasksPath, tasks, id)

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
