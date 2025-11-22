package main

import (
	"flag"
	"fmt"
	"strconv"
	"todo-cli/internal/tasks"
)

var flagvar string
var showDone bool
var showUndone bool

func init() {
	flag.StringVar(&flagvar, "command", "list", "Write command from: list, add, delete, done, undone")
	flag.BoolVar(&showDone, "d", false, "show only done tasks")
	flag.BoolVar(&showUndone, "u", false, "show only undone tasks")
}

var tl tasks.TaskList

func main() {
	flag.Parse()
	data := flag.Args()

	switch flagvar {
	case "add":
		if len(data) == 0 {
			fmt.Println("Please provide a task text")
			return
		}
		tl.Add(data[0])
	case "delete":
		if len(data) == 0 {
			fmt.Println("Please provide a task to delete")
			return
		}

		id, err := strconv.ParseInt(data[0], 10, 64)
		if err != nil {
			fmt.Println("Invalid ID:", data[0])
			return
		}
		tl.Delete(id)
	case "done":
		if len(data) == 0 {
			fmt.Println("Please provide a task to mark as done")
			return
		}

		id, err := strconv.ParseInt(data[0], 10, 64)
		if err != nil {
			fmt.Println("Invalid ID:", data[0])
			return
		}

		tl.Done(id)
	case "undone":
		if len(data) == 0 {
			fmt.Println("Please provide a task to mark as undone")
			return
		}
		id, err := strconv.ParseInt(data[0], 10, 64)
		if err != nil {
			fmt.Println("Invalid ID:", data[0])
			return
		}

		tl.Undone(id)
	case "list":
		if showDone {
			tl.FilterByStatus(true)
		} else if showUndone {
			tl.FilterByStatus(false)
		} else {
			tl.List()
		}
	}

}
