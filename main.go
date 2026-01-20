package main

// importing formatting
import (
	"fmt"
)

// function for testing
func defaultTasks() []string {
	return []string{"shop", "mow", "dishes"}
}

func main() {

	// List of chores
	tasks := []string{"shop", "mow", "dishes"}

	var input, arg string

	for {
		fmt.Print("Enter new task (quit to exit) > ")

		n, err := fmt.Scanln(&input, &arg)
		if err != nil && n == 0 {

			continue

		}

		//exits program
		switch input {
		case "quit":
			return

		// adds task to list
		case "add":
			if n < 2 || arg == "" {
				fmt.Println("usage: add task")
				break
			}
			tasks = append(tasks, arg)
			fmt.Println("added:", tasks)

		// lists the chores
		case "list":
			for i, t := range tasks {
				fmt.Printf("%d) %s\n", i+1, t)
			}

		// essentially a hl
		default:
			fmt.Println("help:\nadds (adds to list)\nlist (displays list of chores)\nquit (exits program)\n")
		}

		arg = ""
	}

}
