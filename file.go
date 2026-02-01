package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const (
	TASKS_JSON_FILE_NAME = "tasks.json"
)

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
