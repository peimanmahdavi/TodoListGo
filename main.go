package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	Description string
	Completed   bool
}

type TodoList []Task

func (tl *TodoList) AddTask(desc string) {
	*tl = append(*tl, Task{Description: desc, Completed: false})
	fmt.Printf("Added task: %s\n", desc)
}
func (tl *TodoList) ListTasks() {
	if len(*tl) == 0 {
		fmt.Println("No Tasks yet!")
	}
	for i, task := range *tl {
		status := "Pending"
		if task.Completed {
			status = "Completed"
		}
		fmt.Printf("%d: %s (%s)\n", i+1, task.Description, status)
	}
}
func (tl *TodoList) CompletedTask(index int) {
	if index < 1 || index > len((*tl)) {
		fmt.Println("Invalid task number")
		return
	}
	(*tl)[index-1].Completed = true
	fmt.Printf("Completed task: %s\n", (*tl)[index-1].Description)
}
func (tl *TodoList) DeleteTask(index int) {
	if index < 1 || index > len(*tl) {
		fmt.Println("Invalid task number")
		return
	}
	*tl = append((*tl)[:index-1], (*tl)[index:]...)
	fmt.Println("task deleted")
}
func (tl *TodoList) LoadTask() error {
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, tl)
}
func (tl *TodoList) SaveTasks() error {
	data, err := json.MarshalIndent(tl, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile("tasks.json", data, 0644)
}
func main() {
	var tl TodoList
	if err := tl.LoadTask(); err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Todo List App (commands: add <desc>, list, complete <num>, delete <num>, quit)")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		parts := strings.SplitN(input, " ", 2)
		cmd := parts[0]

		switch cmd {
		case "add":
			if len(parts) < 2 {
				fmt.Println("Usage: add <description>")
				continue
			}
			tl.AddTask(parts[1])
		case "list":
			tl.ListTasks()
		case "complete":
			if len(parts) < 2 {
				fmt.Println("Usage: complete <number>")
				continue
			}
			num, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid number")
				continue
			}
			tl.CompletedTask(num)
		case "delete":
			if len(parts) < 2 {
				fmt.Println("Usage: delete <number>")
				continue
			}
			num, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid number")
				continue
			}
			tl.DeleteTask(num)
		case "quit":
			fmt.Println("Goodbye!")
			os.Exit(0)
		default:
			fmt.Println("Unknown command")
		}

		if err := tl.SaveTasks(); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
		}

	}

}
