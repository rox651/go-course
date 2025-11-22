package cmd

import (
	"os"
	"fmt"
	"strings"
	"strconv"
	"github.com/spf13/cobra"
	"todolist/utils"
	"todolist/models"
	"log"
)


var ShowTodosCmd = &cobra.Command{
	Use:   "show",
	Short: "Show todos",
	Long:  "Show all the todos information",
	Run:   showTodos,
}

var AddTodoCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new todo",
	Long:  "Add a new todo with description",
	Args:  cobra.MinimumNArgs(1),
	Run:   addTodo,
}

var UpdateTodoCmd = &cobra.Command{
	Use: "update [id] [description]",
	Short: "Update todo",
  Long: "Update todo with id",
  Args: cobra.MinimumNArgs(2),
  Run: updateTodo,
}

var CompleteTodoCmd = &cobra.Command{
  Use: "complete [id]",
  Short: "Complete todo",
  Long: "Complete todo with id",
  Args: cobra.MinimumNArgs(1),
  Run: completeTodo,
}


func showTodos(cmd *cobra.Command, args []string) {
	fileName, _ := cmd.Flags().GetString("file")

	todos, errTodos := utils.LoadTodos(fileName)
	tabWriter := utils.InitTabWriter()

	if errTodos != nil {
		log.Fatal(errTodos)
	}


	if len(todos) == 0 {
    fmt.Println("No todos found")
    os.Exit(0)
  }

	fmt.Fprintln(tabWriter, "ID\tDescription\tCreatedAt\tIsComplete")

	for _, todo := range todos{
		remainingTime, err := utils.GetRemaningTimeInfo(todo.CreatedAt)

		if err != nil {
			log.Fatal(err)
    }

		fmt.Fprintf(tabWriter, "%d\t%s\t%s\t%v\n",
					todo.ID,
					todo.Description,
					remainingTime,
					todo.IsComplete,
		)
	}

	tabWriter.Flush()
}


func addTodo(cmd *cobra.Command, args []string) {
	description := strings.Join(args, " ")
	fileName, _ := cmd.Flags().GetString("file")


	todos, errTodos := utils.LoadTodos(fileName)

	if errTodos != nil {
    log.Fatalf("Error loading todos: %s", errTodos)
  }


	lenTodos := len(todos)-1
	lastId := todos[lenTodos].ID

	newID := lastId + 1


	newTodo := models.Todo{
		ID: newID,
		Description: description,
	  CreatedAt: utils.GetCurrentTime(),
	  IsComplete: false,
	}

	todos = append(todos, newTodo)


	if err := utils.SaveTodos(fileName, todos); err != nil {
			log.Fatalf("Error saving todos: %s", err)
	}

	fmt.Printf("Todo with id %d created successfully\n", newID)
}



func updateTodo(cmd *cobra.Command, args []string) {
	ID, errArg := strconv.Atoi(args[0])
	description := strings.Join(args[1:], " ")
	fileName, _ := cmd.Flags().GetString("file")

	if errArg != nil {
		log.Fatalf("Invalid task ID: %s\n", args[0])
	}


	todos, errTodos := utils.LoadTodos(fileName)


	if errTodos != nil {
		log.Fatalf("Error loading todos: %s", errTodos)
	}



	updated := false
	for i := range todos {
		todo := &todos[i]

    if todo.ID == ID {
			todo.Description = description
			updated = true
			break
    }
  }

	if !updated {
    log.Fatalf("Todo with ID %d not found\n", ID)
  }

	if err := utils.SaveTodos(fileName, todos); err != nil {
    log.Fatalf("Error saving todos: %s", err)
  }

	fmt.Printf("Todo with id %d updated successfully\n", ID)
}






func completeTodo(cmd *cobra.Command, args []string) {
	ID, errArg := strconv.Atoi(args[0])
	fileName, _ := cmd.Flags().GetString("file")

	if errArg != nil {
		log.Fatalf("Invalid task ID: %s\n", args[0])
	}


	todos, errTodos := utils.LoadTodos(fileName)

	if errTodos != nil {
		log.Fatalf("Error loading todos: %s", errTodos)
	}

	updated := false
	for i := range todos {
		todo := &todos[i]

    if todo.ID == ID {
			if todo.IsComplete  {
        log.Printf("Todo with id %d is already completed\n", ID)
        break
      }

			todo.IsComplete = true
			updated = true
			break
    }
  }


	if !updated {
		log.Fatalf("Todo with ID %d not found\n", ID)
  }

	if err := utils.SaveTodos(fileName, todos); err != nil {
		log.Fatalf("Error saving todos: %s", err)
	}

	fmt.Printf("Todo with id %d completed successfully\n", ID)
}



