package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ookioy/task-cli/internal/task"
)

type JSONStore struct {
	filePath string
}

func NewJSONStore(filePath string) *JSONStore {
	return &JSONStore{filePath: filePath}
}

func (s *JSONStore) Load() ([]task.Task, error) {
	// Read s.filePath; return empty slice if os.IsNotExist(err)
	b, err := os.ReadFile(s.filePath)
	if os.IsNotExist(err) || len(b) == 0 {
		return make([]task.Task, 0), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read tasks file: %w", err)
	}

	tasks := []task.Task{}
	err = json.Unmarshal(b, &tasks)
	if err != nil {
		return nil, fmt.Errorf("unmarshal tasks: %w", err)
	}

	return tasks, nil
}

func (s *JSONStore) Save(tasks []task.Task) error {
	// Marshal with indentation and write via os.WriteFile
	b, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		return fmt.Errorf("marshal tasks: %w", err)
	}

	err = os.WriteFile(s.filePath, b, 0644)
	if err != nil {
		return fmt.Errorf("write tasks file: %w", err)
	}
	return nil
}
