package task

import (
	"fmt"
	"time"
)

type Status string

const (
	InProgress Status = "in-progress"
	Todo       Status = "todo"
	Done       Status = "done"
)

type Task struct {
	ID          int
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(id int, description string, status Status, createdAt, updatedAt time.Time) *Task {
	return &Task{ID: id, Description: description, Status: status, CreatedAt: createdAt, UpdatedAt: updatedAt}
}

func (t Task) String() string {
	return fmt.Sprintf("id: %v, description: %v, status: %v", t.ID, t.Description, t.Status)
}
