package main

import (
	"fmt"
	"os"

	"task-manager/internal/cli"
	"task-manager/internal/storage"
	"task-manager/internal/task"
)

const tasksPath = "tasks.json"

func main() {
	repo, err := storage.NewJSONFile(tasksPath)
	if err != nil {
		fmt.Fprintln(os.Stdout, err)
		os.Exit(1)
	}

	svc := task.NewService(repo)

	if err := cli.Run(os.Stdin, os.Stdout, svc); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
