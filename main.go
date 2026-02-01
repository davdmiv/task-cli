package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Неверная комманда")
		return
	}

	switch os.Args[1] {
	case "add":
		if os.Args[2] == "" {
			fmt.Println("Неверный формат названия задачи")
			return
		}

		addTask(os.Args[2])
	case "update":
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Неверный формат id, нужно целое число")
			return
		}

		if os.Args[3] == "" {
			fmt.Println("Неверный формат названия задачи")
			return
		}

		updateTask(id, os.Args[3])
	case "delete":
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Неверный формат id, нужно целое число")
			return
		}

		deleteTask(id)
	case "mark-in-progress":
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Неверный формат id, нужно целое число")
			return
		}

		setTaskInProgress(id)
	case "mark-done":
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Неверный формат id, нужно целое число")
			return
		}

		setTaskDone(id)
	case "list":
		if len(os.Args) >= 3 {
			getList(os.Args[2])
			return
		}

		getList("")
	default:
		fmt.Println("wrong arguments")
	}
}
