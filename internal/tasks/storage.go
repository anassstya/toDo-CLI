package tasks

import (
	"encoding/json"
	"log"
	"os"
)

var filePath = "./tasks.json"

type Task struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"done"`
}

type TaskList struct {
	Tasks []Task
}

func (t *TaskList) Load() {
	data, err := os.ReadFile(filePath)
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Error reading file: %v", err)
	}

	if len(data) > 0 {
		if err := json.Unmarshal(data, &t.Tasks); err != nil {
			log.Fatalf("Error unmarshalling: %v", err)
		}
	}
}

func (t *TaskList) Save() {
	b, err := json.MarshalIndent(t.Tasks, "", "  ")
	if err != nil {
		log.Fatalf("error marshaling: %v", err)
	}

	if err := os.WriteFile(filePath, b, 0644); err != nil {
		log.Fatalf("error writing file: %v", err)
	}
}
