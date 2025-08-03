# ToDo CLI

A simple command-line to-do manager built in Go using the Cobra library.

## Features 
- Add new tasks
- List all tasks
- Mark tasks as complete
- Delete tasks
- Persistent storage in JSON format

## Installation 

```bash
# Clone the repository
git clone https://github.com/NulledGarp/todocli.git
cd todo-cli
```
### Usage 
**Add a new task**

go run main.go add "Your task description here"

**Example:**
``` 
go run main.go add "Learn Go"
go run main.go add "Program Today"
```
### List all tasks
```
go run main.go list
```

### Complete a task
```
go run main.go complete <task-id>
# Example (to complete task with ID 1):
go run main.go complete 1
```
### Delete a task
```
go run main.go delete <task-id>
# Example (to delete task with ID 1):
go run main.go delete 1
```
## Data Storage 💾
Tasks are stored locally in tasks.json in the root directory of the project. This file is automatically created and updated when you use the application.