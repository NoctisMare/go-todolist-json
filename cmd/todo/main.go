package main

import (
	"fmt"
	"time"

	. "github.com/NoctisMare/go-todolist-json/internal/input"
	"github.com/NoctisMare/go-todolist-json/internal/storage"
	. "github.com/NoctisMare/go-todolist-json/internal/terminal"
	. "github.com/NoctisMare/go-todolist-json/internal/todo"
)

var Todos []Todo = []Todo{}

func main() {
	todos, err := storage.LoadTodos()
	if err != nil {
		fmt.Println("[!] Failed to load todos:", err)
		return
	}
	Todos = todos
	options := []string{
		"Add todo",
		"List todo",
		"Mark todo as complete",
		"Delete todo",
		"Exit",
	}

	printTodo := false

	for {
		ClearScreen()

		fmt.Println(`
  ____           _____         _       _ _     _            _
 / ___| ___     |_   _|__   __| | ___ | (_)___| |_         | |___  ___  _ __
| |  _ / _ \ _____| |/ _ \ / _  |/ _ \| | / __| __|____ _  | / __|/ _ \| '_ \
| |_| | (_) |_____| | (_) | (_| | (_) | | \__ \ ||_____| |_| \__ \ (_) | | | |
 \____|\___/      |_|\___/ \__,_|\___/|_|_|___/\__|     \___/|___/\___/|_| |_|
------------------------------------------------------------------------------------`)

		// Display todos
		if printTodo {
			if len(Todos) == 0 {
				fmt.Println("\n[!] Todos are empty.")
			} else {
				fmt.Println("\n### TODOS")

				for index, todo := range Todos {
					status := "pending"

					if todo.Completed {
						status = "completed"
					}

					fmt.Printf(`
    Index: #%d
    Title: %s
    Description: %s
    Status: %s
    --------------------------------
`, index+1, todo.Title, todo.Description, status)
				}
			}
		}

		printTodo = false

		for index, value := range options {
			fmt.Printf("\n[%d]. %s", index+1, value)
		}

		choice, err := GetLine[int8]("\n\n[*] Enter your choice: ")

		if err != nil {
			fmt.Println("[!] Please enter a valid number.")
			time.Sleep(time.Second)
			continue
		}

		switch choice {
		case 1:
			ClearScreen()

			fmt.Println("### Create TODO:")
			fmt.Println("----------------------------")
			title, _ := GetLine[string]("[*] Enter title: ")
			description, _ := GetLine[string]("[*] Enter description: ")

			todo := Todo{
				Title:       title,
				Description: description,
				Completed:   false,
			}
			Todos = append(Todos, todo)

			if err := storage.SaveTodos(Todos); err != nil {
				fmt.Println("\n[!] Failed to save todo:", err)
			} else {
				fmt.Println("\n[+] Todo created successfully!")
			}

			time.Sleep(time.Second)

		case 2:
			printTodo = true
		case 3:
			fmt.Println("\n### Mark TODO as complete:")
			fmt.Println("----------------------------")
			index, err := GetLine[int]("[*] Enter Index: ")
			if err != nil || index < 1 || index > len(Todos) {
				fmt.Println("\n[!] Todo not found.")
				time.Sleep(time.Second)
				continue
			}
			index--
			if Todos[index].Completed {
				fmt.Println("\n[!] Todo is already completed.")
				time.Sleep(time.Second)
				continue
			}

			Todos[index].Completed = true

			if err := storage.SaveTodos(Todos); err != nil {
				fmt.Println("\n[!] Failed to save changes:", err)
			} else {
				fmt.Println("\n[+] Todo marked as complete!")
			}
			time.Sleep(time.Second)

		case 4:
			fmt.Println("\n### Delete TODO:")
			fmt.Println("----------------------------")
			index, err := GetLine[int]("[*] Enter Index: ")
			if err != nil || index < 1 || index > len(Todos) {
				fmt.Println("\n[!] Todo not found.")
				time.Sleep(time.Second)
				continue
			}

			index--
			Todos = append(Todos[:index], Todos[index+1:]...)

			if err := storage.SaveTodos(Todos); err != nil {
				fmt.Println("\n[!] Failed to save changes:", err)
			} else {
				fmt.Println("\n[+] Todo deleted!")
			}
			time.Sleep(time.Second)
		case 5:
			fmt.Println("\n[+] Exiting...")
			return

		default:
			fmt.Println("\n[!] Invalid choice. Try again.")
			time.Sleep(time.Second)
		}
	}
}
