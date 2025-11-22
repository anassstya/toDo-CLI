package tasks

import (
	"fmt"
	"time"
)

func (t *TaskList) List() {
	t.Load()

	if len(t.Tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	for i, task := range t.Tasks {
		status := "–"
		if task.Done {
			status = "✔"
		}

		fmt.Printf("%d. [%s] – %v (ID: %v) \n", i+1, status, task.Name, task.Id)
	}
}

func (t *TaskList) Add(action string) {
	t.Load()

	t.Tasks = append(t.Tasks, Task{
		Id:   time.Now().UnixNano(),
		Name: action,
		Done: false,
	})

	t.Save()
}

func (t *TaskList) Delete(id int64) {
	t.Load()

	found := false

	for i, task := range t.Tasks {
		if id == task.Id {
			t.Tasks = append(t.Tasks[:i], t.Tasks[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Task not found")
		return
	}

	t.Save()
}

func (t *TaskList) SaveDone(id int64, done bool) {
	t.Load()

	for i := range t.Tasks {
		if t.Tasks[i].Id == id {
			t.Tasks[i].Done = done
			t.Save()
			return
		}
	}
	fmt.Println("Task not found")
}

func (t *TaskList) Done(id int64) {
	t.SaveDone(id, true)

}

func (t *TaskList) Undone(id int64) {
	t.SaveDone(id, false)
}

func (t *TaskList) FilterByStatus(done bool) {
	t.Load()

	if len(t.Tasks) == 0 {
		fmt.Println("No tasks yet.")
		return
	}

	found := false
	idx := 0

	for _, task := range t.Tasks {
		if task.Done != done {
			continue
		}
		idx++
		found = true

		status := "–"
		if task.Done {
			status = "✔"
		}

		fmt.Printf("%d. [%s] – %v (ID: %v) \n", idx, status, task.Name, task.Id)
	}

	if !found {
		fmt.Println("No matching tasks found.")
	}
}
