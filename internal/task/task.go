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
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewTask(id int, description string, status Status) Task {
	return Task{ID: id, Description: description, Status: status, CreatedAt: time.Now(), UpdatedAt: time.Now()}
}

func (t Task) String() string {
	return fmt.Sprintf("id: %d, description: %q, status: %q", t.ID, t.Description, t.Status)
}
