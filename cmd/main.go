package main

import (
	"fmt"
	"os"

	"github.com/ookioy/task-cli/internal/cli"
	"github.com/ookioy/task-cli/internal/service"
)

func main() {
	s := service.NewService("storage.json")
	if err := cli.Run(*s, os.Args[1:]); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
