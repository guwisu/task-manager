package storage

import (
	"slices"
	"task-manager/internal/task"
)

type Memory struct {
	tasks  []task.Task
	nextID int
}

func NewMemory() *Memory {
	return &Memory{nextID: 1}
}

func (m *Memory) Create(t task.Task) (task.Task, error) {
	t.ID = m.nextID
	m.nextID++
	m.tasks = append(m.tasks, t)
	return t, nil
}

func (m *Memory) Get(id int) (task.Task, error) {
	i, err := m.findIndex(id)
	if err != nil {
		return task.Task{}, err
	}
	return m.tasks[i], nil
}

func (m *Memory) List() ([]task.Task, error) {
	return slices.Clone(m.tasks), nil
}

func (m *Memory) Update(t task.Task) error {
	i, err := m.findIndex(t.ID)
	if err != nil {
		return task.ErrNotFound
	}
	m.tasks[i] = t
	return nil
}

func (m *Memory) Delete(id int) error {
	i, err := m.findIndex(id)
	if err != nil {
		return task.ErrNotFound
	}
	m.tasks = slices.Delete(m.tasks, i, i+1)
	return nil
}

func (m *Memory) findIndex(id int) (int, error) {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return i, nil
		}
	}
	return -1, task.ErrNotFound
}

var _ task.Repository = (*Memory)(nil)
