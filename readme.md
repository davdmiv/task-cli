## Требования
оригинал: https://roadmap.sh/projects/task-tracker


Приложение должно запускаться из командной строки, 
принимать действия и ввод пользователя в качестве аргументов и сохранять задачи в JSON-файле. 

Пользователь должен иметь возможность:
* Добавление, обновление и удаление задач
* Отметьте задачу как «в процессе» или «выполнено».
* Перечислите все задачи
* Перечислите все выполненные задачи.
* Перечислите все невыполненные задачи.
* Перечислите все задачи, которые находятся в процессе выполнения.

Вот некоторые ограничения, которые следует учитывать при реализации:

* Для создания этого проекта можно использовать любой язык программирования.
* Используйте позиционные аргументы в командной строке для приема ввода от пользователя.
* Для хранения задач в текущем каталоге используйте JSON-файл.  
* Если JSON-файл не существует, его следует создать.
* Для взаимодействия с JSON-файлом используйте встроенный модуль файловой системы вашего языка программирования.
* Для сборки этого проекта не используйте никакие внешние библиотеки или фреймворки.
* Обеспечьте корректную обработку ошибок и нестандартных ситуаций.

```bash
# Adding a new task
task-cli add "Buy groceries"
# Output: Task added successfully (ID: 1)

# Updating and deleting tasks
task-cli update 1 "Buy groceries and cook dinner"
task-cli delete 1

# Marking a task as in progress or done
task-cli mark-in-progress 1
task-cli mark-done 1

# Listing all tasks
task-cli list

# Listing tasks by status
task-cli list done
task-cli list todo
task-cli list in-progress
```
Свойства задачи
Каждая задача должна обладать следующими свойствами:

* `id`: Уникальный идентификатор для данной задачи
* `description`: Краткое описание задачи
* `status`: Статус задачи ( todo, in-progress, done)
* `createdAt`: Дата и время создания задачи.
* `updatedAt`: Дата и время последнего обновления задачи.
Обязательно добавляйте эти свойства в JSON-файл при добавлении новой задачи и обновляйте их при обновлении задачи.

## Сборка и запуск проекта 
```bash
go build -o task-cli 
./task-cli add "test 1"
./task-cli add "test 2"
./task-cli add "test 3"
./task-cli update 1 "test 11"
./task-cli mark-in-progress 1
./task-cli mark-done 2
./task-cli list
./task-cli list todo
./task-cli list done
./task-cli list in-progress
```
