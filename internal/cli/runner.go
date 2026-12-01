package cli

import (
	"fmt"
	"strconv"

	"github.com/ookioy/task-cli/internal/service"
)

func Run(s service.Service, args []string) error {
	// Read the arguments and run functions. Return fatal error in case something is bad.
	if len(args) == 0 {
		fmt.Println("Commands:\n add `description` - adds a task;\n update `ID` `description` - updates the description of task with `ID`;\n delete `ID` - deletes the task with `ID`;\n mark-in-progress\\mark-done `ID` - updates the status of task with `ID`;\n list -\\done\\todo\\in-progress - lists all the tasks without additional argument, or lists the tasks with status from additional argument. ")
		return nil
	}

	switch args[0] {
	case "add":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'add'")
		}
		s.Add(args[1])
	case "update":
		if len(args) != 3 {
			return fmt.Errorf("wrong used command 'update'")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument. %w", err)
		}
		s.Update(id, args[2])
	case "delete":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'delete'")
		}

		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument. %w", err)
		}

		s.Delete(id)
	case "mark-in-progress":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-in-progress'")
		}

		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument. %w", err)
		}
		s.MarkInProgress(id)
	case "mark-done":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-done'")
		}

		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument.")
		}

		s.MarkDone(id)
	case "list":
		if len(args) > 2 {
			return fmt.Errorf("wrong used command 'list'")
		}
		if len(args) == 1 {
			s.List()
			return nil
		}
		switch args[1] {
		case "done":
			s.ListDone()
		case "todo":
			s.ListToDo()
		case "in-progress":
			s.ListInProgress()
		default:
			return fmt.Errorf("unknown command 'list %s'", args[1])
		}
	default:
		return fmt.Errorf("unknown argument: %q", args[0])
	}
	return nil
}
