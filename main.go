package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Status string

const (
	TASKS_JSON_FILE_NAME        = "tasks.json"
	StatusTODO           Status = "todo"
	StatusDone           Status = "done"
	StatusInProgress     Status = "in-progress"
)

type Task struct {
	Id         int       `json:"id"`
	Dscription string    `json:"description"`
	Status     Status    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (i *Task) SetStatus(s Status) error {
	switch s {
	case StatusTODO, StatusDone, StatusInProgress:
		i.Status = s
		i.UpdatedAt = time.Now().UTC()
		return nil
	default:
		return fmt.Errorf("недопустимый статус: %s", s)
	}
}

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

func getList(s string) {
	_, tasks := readFile()
	switch s {
	case "":
		fmt.Println(tasks)
		return
	case string(StatusTODO):
		fmt.Println(findAllWithStatus(&tasks, StatusTODO))
		return
	case string(StatusDone):
		fmt.Println(findAllWithStatus(&tasks, StatusDone))
		return
	case string(StatusInProgress):
		fmt.Println(findAllWithStatus(&tasks, StatusInProgress))
		return
	default:
		fmt.Printf("недопустимый статус: %s\n", s)
	}
}

func findAllWithStatus(tasks *[]Task, s Status) []Task {
	var result = []Task{}

	for _, task := range *tasks {
		if task.Status == s {
			result = append(result, task)
		}
	}

	return result
}

func createNewTask(s string) Task {
	task := Task{
		Id:         0,
		Dscription: s,
		Status:     StatusTODO,
		UpdatedAt:  time.Now().UTC(),
		CreatedAt:  time.Now().UTC(),
	}
	return task
}

func addTask(s string) {
	task := createNewTask(s)

	_, tasks := readFile()

	task.Id = getNextId(&tasks)

	tasks = append(tasks, task)

	writeFile(&tasks)

	fmt.Printf("Task added successfully (ID: %d)", task.Id)
}

func updateTask(id int, s string) {
	_, tasks := readFile()

	ok, idx := findTaskIdxById(id, &tasks)

	if ok {
		tasks[idx].Dscription = s
		tasks[idx].UpdatedAt = time.Now().UTC()
		writeFile(&tasks)
		return
	}

	fmt.Println("Нет элемента с Id", id)
}

func getNextId(tasks *[]Task) int {
	maxId := 0
	for _, task := range *tasks {
		if task.Id > maxId {
			maxId = task.Id
		}
	}
	return maxId + 1
}

func findTaskIdxById(id int, tasks *[]Task) (bool, int) {

	for idx, task := range *tasks {
		if task.Id == id {
			return true, idx
		}
	}
	return false, 0
}

func deleteTask(id int) {
	_, tasks := readFile()

	ok, idx := findTaskIdxById(id, &tasks)

	if ok {
		tasks = append(tasks[:idx], tasks[idx+1:]...)
		writeFile(&tasks)
		return
	}

	fmt.Println("Нет элемента с Id", id)
}

func setTaskDone(id int) {
	_, tasks := readFile()

	ok, idx := findTaskIdxById(id, &tasks)

	if ok {
		tasks[idx].SetStatus(StatusDone)
		writeFile(&tasks)
		return
	}

	fmt.Println("Нет элемента с Id", id)
}

func setTaskInProgress(id int) {
	_, tasks := readFile()

	ok, idx := findTaskIdxById(id, &tasks)

	if ok {
		tasks[idx].SetStatus(StatusInProgress)
		writeFile(&tasks)
		return
	}

	fmt.Println("Нет элемента с Id", id)
}

func readFile() (bool, []Task) {
	// 1. Читаем файл
	file, err := os.ReadFile(TASKS_JSON_FILE_NAME)
	if err != nil {
		fmt.Println("Не удалось прочиать файл с задачами", err)
		return false, []Task{}
	}

	// 2. Создаем переменную-срез для хранения данных
	var tasks []Task

	// 3. Десериализуем JSON в массив структур
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		fmt.Println("Не удалось десерилизовать задачи из файла", err)
		return false, []Task{}
	}

	return true, tasks
}

func writeFile(tasks *[]Task) {
	// 1. Создание/перезапись файла (os.O_TRUNC очищает файл перед записью)
	file, err := os.OpenFile(TASKS_JSON_FILE_NAME, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer file.Close()

	// 2. Сериализация в JSON с отступами (MarshalIndent)
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		fmt.Println("Ошибка кодирования JSON:", err)
		return
	}

	fmt.Println("Данные успешно перезаписаны в " + TASKS_JSON_FILE_NAME)
}
