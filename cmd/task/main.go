package main

import (
	"fmt"
	"os"

	"task-manager/internal/cli"
	"task-manager/internal/storage"
	"task-manager/internal/task"
)

func main() {
	repo := storage.NewMemory()
	svc := task.NewService(repo)

	if err := cli.Run(os.Stdin, os.Stdout, svc); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
