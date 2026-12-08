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

type JSONFile struct {
	path string
	mem  *Memory
}

func NewJSONFile(path string) (*JSONFile, error) {
	tasks, nextID, err := loadTasks(path)
	if err != nil {
		return nil, err
	}
	return &JSONFile{
		path: path,
		mem:  &Memory{tasks: tasks, nextID: nextID},
	}, nil
}

func (f *JSONFile) save() error {
	return saveTasks(f.path, f.mem.tasks, f.mem.nextID)
}

func (f *JSONFile) Create(t task.Task) (task.Task, error) {
	created, err := f.mem.Create(t)
	if err != nil {
		return task.Task{}, err
	}
	if err := f.save(); err != nil {
		return task.Task{}, err
	}
	return created, nil
}

func (f *JSONFile) Update(t task.Task) error {
	err := f.mem.Update(t)
	if err != nil {
		return err
	}
	if err := f.save(); err != nil {
		return err
	}
	return nil
}

func (f *JSONFile) Delete(id int) error {
	err := f.mem.Delete(id)
	if err != nil {
		return err
	}
	if err := f.save(); err != nil {
		return err
	}
	return nil
}

func (f *JSONFile) Get(id int) (task.Task, error) {
	return f.mem.Get(id)
}

func (f *JSONFile) List() ([]task.Task, error) {
	return f.mem.List()
}

func loadTasks(path string) ([]task.Task, int, error) {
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

func saveTasks(path string, tasks []task.Task, nextID int) error {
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

var _ task.Repository = (*JSONFile)(nil)
