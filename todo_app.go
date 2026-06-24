package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Todo struct {
	Task string
	Done bool
}

var todos []Todo

func addTodo(task string) {
	todos = append(todos, Todo{
		Task: task,
		Done: false,
	})
}

func listTodos() {
	if len(todos) == 0 {
		fmt.Println("No todos found")
		return
	}

	for i, todo := range todos {
		status := "❌"
		if todo.Done == true {
			status = "✅"
		}

		fmt.Printf("%d. %s %s\n", i+1, status, todo.Task)
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== TODO APP ===")
		fmt.Println("1. Add Todo")
		fmt.Println("2. List Todos")
		fmt.Println("3. Exit")
		fmt.Print("Choose: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {

		case "1":
			fmt.Print("Enter task: ")

			task, _ := reader.ReadString('\n')
			task = strings.TrimSpace(task)

			addTodo(task)

			fmt.Println("Todo Added!")

		case "2":
			listTodos()

		case "3":
			fmt.Println("Bye!")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
