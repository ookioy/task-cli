package task

import "fmt"

type Status string

const (
	InProgress Status = "in-progress"
	Todo       Status = "todo"
	Done       Status = "done"
)

type Task struct {
	Id          int
	Description string
	Status      Status
}

func (t Task) String() string {
	return fmt.Sprintf("id: %v, description: %v, status: %v", t.Id, t.Description, t.Status)
}
