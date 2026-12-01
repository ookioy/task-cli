package service

import (
	"fmt"
	"slices"

	"github.com/ookioy/task-cli/internal/storage"
	"github.com/ookioy/task-cli/internal/task"
)

type Service struct {
	s *storage.JSONStore
}

func NewService(filepath string) *Service {
	return &Service{s: storage.NewJSONStore(filepath)}
}

func (service *Service) Add(description string) error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	id := 1
	if len(tasks) != 0 {
		for _, t := range tasks {
			if t.ID >= id {
				id = t.ID + 1
			}
		}
	}

	return service.s.Save(append(tasks, task.NewTask(id, description)))
}

func (service *Service) Update(id int, description string) error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = description
			return service.s.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (service *Service) Delete(id int) error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for i, t := range tasks {
		if t.ID == id {
			tasks = slices.Delete(tasks, i, i+1)
			return service.s.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (service *Service) MarkInProgress(id int) error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = task.InProgress
			return service.s.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (service *Service) MarkDone(id int) error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = task.Done
			return service.s.Save(tasks)
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (service *Service) List() error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for _, t := range tasks {
		fmt.Println(t)
	}

	return nil
}

func (service *Service) ListDone() error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for _, t := range tasks {
		if t.Status == task.Done {
			fmt.Println(t)
		}
	}

	return nil
}

func (service *Service) ListToDo() error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for _, t := range tasks {
		if t.Status == task.Todo {
			fmt.Println(t)
		}
	}

	return nil
}

func (service *Service) ListInProgress() error {
	tasks, err := service.s.Load()
	if err != nil {
		return fmt.Errorf("error ocured in loading storage %w", err)
	}

	for _, t := range tasks {
		if t.Status == task.InProgress {
			fmt.Println(t)
		}
	}

	return nil
}
