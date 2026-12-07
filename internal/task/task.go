package task

import (
	"errors"
	"time"
)

var (
	ErrNotFound     = errors.New("task not found")
	ErrEmptyTitle   = errors.New("title must not be empty")
	ErrTitleTooLong = errors.New("title is too long (max 200 characters)")
)

const (
	StatusToDo Status = "todo"
	StatusDone Status = "done"
)

type Status string

type Task struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Status    Status     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	DoneAt    *time.Time `json:"done_at"`
}
