package storage

import (
	"encoding/json"
	"os"
	"sync"
	"todo-test/models"
)

var Todos []models.Todo
var Mutex sync.Mutex

const Filename = "todos.json"

func LoadTodos() {
	file, err := os.ReadFile(Filename)
	if err != nil {
		return
	}
	json.Unmarshal(file, &Todos)
}
func SaveTodos() {
	data, _ := json.MarshalIndent(Todos, "", " ")
	os.WriteFile(Filename, data, 0644)
}
