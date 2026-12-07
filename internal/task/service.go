package task

import (
	"strings"
	"time"
	"unicode/utf8"
)

const maxTitleLen = 200

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Add(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	if utf8.RuneCountInString(title) > maxTitleLen {
		return Task{}, ErrTitleTooLong
	}

	t := Task{
		Title:     title,
		Status:    StatusToDo,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(t)
}

func (s *Service) Complete(id int) (Task, error) {
	t, err := s.repo.Get(id)
	if err != nil {
		return Task{}, err
	}
	if t.Status != StatusDone {
		now := time.Now()
		t.Status = StatusDone
		t.DoneAt = &now
	}
	if err := s.repo.Update(t); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *Service) Delete(id int) (Task, error) {
	t, err := s.repo.Get(id)
	if err != nil {
		return Task{}, err
	}
	if err := s.repo.Delete(id); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *Service) List() ([]Task, error) {
	return s.repo.List()
}
