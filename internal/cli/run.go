package cli

import (
	"fmt"
	"strconv"

	"github.com/ookioy/task-cli/internal/service"
	"github.com/ookioy/task-cli/internal/task"
)

func Run(s *service.Service, args []string) error {
	if len(args) == 0 {
		fmt.Println("Commands:\n add `description` - adds a task;\n update `ID` `description` - updates the description of task with `ID`;\n delete `ID` - deletes the task with `ID`;\n mark-in-progress\\mark-done `ID` - updates the status of task with `ID`;\n list -\\done\\todo\\in-progress - lists all the tasks without additional argument, or lists the tasks with status from additional argument.")
		return nil
	}

	switch args[0] {
	case "add":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'add'")
		}
		id, err := s.Add(args[1])
		if err != nil {
			return err
		}
		fmt.Printf("Task added successfully (ID: %d)\n", id)
		return nil
	case "update":
		if len(args) != 3 {
			return fmt.Errorf("wrong used command 'update'")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		return s.Update(id, args[2])
	case "delete":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'delete'")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		return s.Delete(id)
	case "mark-in-progress":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-in-progress'")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		return s.MarkInProgress(id)
	case "mark-done":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-done'")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid ID: %w", err)
		}
		return s.MarkDone(id)
	case "list":
		if len(args) > 2 {
			return fmt.Errorf("wrong used command 'list'")
		}

		var (
			tasks []task.Task
			err   error
		)

		if len(args) == 1 {
			tasks, err = s.List()
		} else {
			switch args[1] {
			case "done":
				tasks, err = s.ListDone()
			case "todo":
				tasks, err = s.ListToDo()
			case "in-progress":
				tasks, err = s.ListInProgress()
			default:
				return fmt.Errorf("unknown command 'list %s'", args[1])
			}
		}

		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		for _, t := range tasks {
			fmt.Println(t)
		}
		return nil
	default:
		return fmt.Errorf("unknown argument: %q", args[0])
	}
}
