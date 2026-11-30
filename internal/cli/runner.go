package cli

import (
	"fmt"
	"strconv"

	"github.com/ookioy/task-cli/internal/service"
)

func Run(s service.Service, args []string) error {
	// Read the arguments and run functions. Return fatal error in case something is bad.
	if len(args) == 0 {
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
		_, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument.")
		}
	case "delete":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'delete'")
		}
		_, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument.")
		}
	case "mark-in-progress":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-in-progress'")
		}
		_, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument.")
		}
	case "mark-done":
		if len(args) != 2 {
			return fmt.Errorf("wrong used command 'mark-done'")
		}
		_, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("atoi error. wrong argument.")
		}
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
