package storage

import (
	"task-manager/internal/task"
)

func FindIndex(tasks []task.Task, id int) (int, error) {
	foundIndex := -1
	for index := range tasks {
		if id == tasks[index].ID {
			foundIndex = index
			break
		}
	}
	if foundIndex == -1 {
		return 0, task.ErrTaskNotFound
	}
	return foundIndex, nil
}
