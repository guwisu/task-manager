package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"task-manager/internal/task"
)

type storeData struct {
	NextID int         `json:"next_id"`
	Tasks  []task.Task `json:"tasks"`
}

func LoadTasks(path string) ([]task.Task, int, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []task.Task{}, 1, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", path, err)
	}

	storedData := &storeData{
		NextID: 1,
	}

	err = json.Unmarshal(data, storedData)
	if err != nil {
		return []task.Task{}, 1, err
	}
	if storedData.NextID < 1 {
		storedData.NextID = 1
	}
	return storedData.Tasks, storedData.NextID, nil
}

func SaveTasks(path string, tasks []task.Task, nextID int) error {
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

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("rename %s: %w", tempPath, err)
	}
	return nil
}
