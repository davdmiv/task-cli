package main

import (
	"fmt"
	"time"
)

type Status string

const (
	StatusTODO       Status = "todo"
	StatusDone       Status = "done"
	StatusInProgress Status = "in-progress"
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
