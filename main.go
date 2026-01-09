package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID int `json:"id"`
	Desc string `json:"desc"`
	Done bool `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func convert(parts []string) int {
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		panic(err)
	}

	return id
}

func saveTask(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile("tasks.json", data, 0644)
	
}


func addTask(desc string) {

	tasks := loadTasks()

	task := Task{
		ID: len(tasks) + 1,
		Desc: desc,
		Done: false,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, task)

	if err := saveTask(tasks); err != nil {
		panic(err)
	}

	fmt.Println("Task added successfully")
}

func loadTasks() []Task {
	var tasks []Task
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}
		}

		panic(err)
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return []Task{}
	}

	return tasks
}

func completeTask(id int) {
	tasks := loadTasks()

	if len(tasks) == 0 {
		fmt.Println("Tasks is empty, add one")
		return 
	}

	var newTasks []Task
	for _, task := range tasks {
		if task.ID == id {
			task.Done = true
		}

		newTasks = append(newTasks, task)
	}

	if err := saveTask(tasks); err != nil {
		panic(err)
	}
}

func deleteTask(id int) {
	tasks := loadTasks()

	if len(tasks) == 0 {
		fmt.Println("Tasks is empty, add one")
		return
	}

	var newTasks []Task
	for _, task := range tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		}
	}

	if err := saveTask(tasks); err != nil {
		panic(err)
	}
}

func main () {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}

		input := scanner.Text()

		parts := strings.Fields(input)

		command := parts[0]

		switch command {
		case "add":
			desc := strings.Join(parts[1:], " ")
			addTask(desc)
		case "list":
			tasks := loadTasks()
			fmt.Println(tasks)
		case "done":
			id := convert(parts)
			completeTask(id)
		case "del":
			id := convert(parts)
			deleteTask(id)
		default:
			fmt.Print("Unknown command")	
		}	
	}	
}