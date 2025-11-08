// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"slices"
)

// todo app
// todo - {title, description, completed}
// create a todo
// update a todo
// list todos
// delete a todo

type Todo struct {
	id        int
	title     string
	desc      string
	completed bool
}

type TodoList []Todo

type TodoApp struct {
	TodoList
	totalTodos int
}

func (t *TodoApp) createTodo(newTodo Todo) {
	t.totalTodos++
	newTodo.id = t.totalTodos
	t.TodoList = append(t.TodoList, newTodo)
}

func (t *TodoApp) readTodos() {
	for _, item := range t.TodoList {
		fmt.Printf("{ id: %d, title: %s, desc: %s, completed: %t\n", item.id, item.title, item.desc, item.completed)
	}
}

func (t *TodoApp) deleteTodo(id int) {
	if t.totalTodos == 0 {
		fmt.Println("No todos to delete. The todos are empty")
		return
	}
	todos := t.TodoList
	hasTodo := slices.ContainsFunc(todos, func(t Todo) bool {
		return t.id == id
	})

	if !hasTodo {
		fmt.Println("The todo id doesnt exist in TodoList")
		return
	}

	newTodos := slices.DeleteFunc(todos, func(n Todo) bool {
		return n.id == id
	})
	t.TodoList = newTodos
	fmt.Println("Todo deleted successfully")
	t.totalTodos--
	return

}

func (t *TodoApp) updateTodo(todo Todo) {
	if t.totalTodos == 0 {
		fmt.Println("Todos are empty. Nothing to update")
		return
	}
	todos := t.TodoList
	hasTodo := slices.ContainsFunc(todos, func(n Todo) bool {
		return n.id == todo.id
	})

	if !hasTodo {
		fmt.Println("Todo doesnt exist to update")
		return
	}

	fmt.Println("Update has todo")

	for i, item := range todos {
		if item.id == todo.id {
			todos[i] = todo
		}
	}
	return
}

func (t *TodoApp) toggleCompletedStatus(id int) {
	if t.totalTodos == 0 {
		fmt.Println("Empty Todos List")
		return
	}
	todos := t.TodoList
	hasTodo := slices.ContainsFunc(todos, func(n Todo) bool {
		return n.id == id
	})

	if !hasTodo {
		fmt.Println("No todo found with this id")
	}

	for i, item := range todos {
		if item.id == id {
			todos[i].completed = !item.completed
		}
	}
	fmt.Println("Toggled Todo item completed status")
	return
}

func main() {
	fmt.Println("Hello, 世界")
	app := TodoApp{}

	todo := Todo{title: "Todo program", desc: "To write the todo program", completed: false}
	todo2 := Todo{title: "Todo2 program", desc: "To write the todo2 program", completed: false}

	app.createTodo(todo)
	app.createTodo(todo2)
	app.createTodo(todo)
	app.createTodo(todo)
	app.createTodo(todo2)

	app.readTodos()

	app.deleteTodo(2)
	app.deleteTodo(3)
	app.deleteTodo(4)

	app.updateTodo(Todo{id: 1, title: "Todo update program", desc: "To upate the todo program", completed: false})

	app.toggleCompletedStatus(1)
	app.toggleCompletedStatus(5)

	app.readTodos()
	app.toggleCompletedStatus(1)
	app.readTodos()
}

