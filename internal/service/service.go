package service

import (
	"fmt"
	"slices"
	"time"

	"github.com/ookioy/task-cli/internal/storage"
	"github.com/ookioy/task-cli/internal/task"
)

type Service struct {
	store *storage.JSONStore
}

func NewService(filepath string) *Service {
	return &Service{store: storage.NewJSONStore(filepath)}
}

func (s *Service) Add(description string) (int, error) {
	tasks, err := s.store.Load()
	if err != nil {
		return 0, fmt.Errorf("load storage: %w", err)
	}

	id := 1
	for _, t := range tasks {
		if t.ID >= id {
			id = t.ID + 1
		}
	}

	if err := s.store.Save(append(tasks, task.NewTask(id, description))); err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Service) Update(id int, description string) error {
	tasks, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load storage: %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = description
			tasks[i].UpdatedAt = time.Now()
			return s.store.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (s *Service) Delete(id int) error {
	tasks, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load storage: %w", err)
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks = slices.Delete(tasks, i, i+1)
			return s.store.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (s *Service) MarkInProgress(id int) error {
	tasks, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load storage: %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = task.InProgress
			tasks[i].UpdatedAt = time.Now()
			return s.store.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (s *Service) MarkDone(id int) error {
	tasks, err := s.store.Load()
	if err != nil {
		return fmt.Errorf("load storage: %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = task.Done
			tasks[i].UpdatedAt = time.Now()
			return s.store.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (s *Service) List() ([]task.Task, error) {
	tasks, err := s.store.Load()
	if err != nil {
		return nil, fmt.Errorf("load storage: %w", err)
	}

	return tasks, nil
}

func (s *Service) ListDone() ([]task.Task, error) {
	return s.listByStatus(task.Done)
}

func (s *Service) ListToDo() ([]task.Task, error) {
	return s.listByStatus(task.Todo)
}

func (s *Service) ListInProgress() ([]task.Task, error) {
	return s.listByStatus(task.InProgress)
}

func (s *Service) listByStatus(status task.Status) ([]task.Task, error) {
	tasks, err := s.store.Load()
	if err != nil {
		return nil, fmt.Errorf("load storage: %w", err)
	}

	var filtered []task.Task
	for _, t := range tasks {
		if t.Status == status {
			filtered = append(filtered, t)
		}
	}

	return filtered, nil
}
