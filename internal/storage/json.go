package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/NoctisMare/go-todolist-json/internal/todo"
)

const DataFile = "data/todos.json"

func SaveTodos(todos []Todo) error {
	data, err := json.MarshalIndent(todos, "", "    ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(DataFile), 0755); err != nil {
		return err
	}

	return os.WriteFile(DataFile, data, 0644)
}

func LoadTodos() ([]Todo, error) {
	data, err := os.ReadFile(DataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Todo{}, nil
		}
		return nil, err
	}

	var todos []Todo

	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}

	if todos == nil {
		todos = []Todo{}
	}

	return todos, nil
}
