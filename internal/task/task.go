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

func NewTask(id int, description string) Task {
	return Task{ID: id, Description: description, Status: Todo, CreatedAt: time.Now(), UpdatedAt: time.Now()}
}

func (t Task) String() string {
	return fmt.Sprintf("id: %d, description: %q, status: %q, created at: %s, updated at: %s", t.ID, t.Description, t.Status, t.CreatedAt.Format(time.DateTime), t.UpdatedAt.Format(time.DateTime))
}
