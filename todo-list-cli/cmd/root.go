package cmd

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
)

var fileName string

var RootCmd = &cobra.Command{
	Use:   "todolist",
	Short: "Personal todo list manager",
	Long: `TodoList is a CLI todo manager that helps you organize your work.`,
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	RootCmd.PersistentFlags().StringVar(&fileName, "file", "data.csv", "File to store the todos")
	RootCmd.AddCommand(ShowTodosCmd)
	RootCmd.AddCommand(AddTodoCmd)
	RootCmd.AddCommand(UpdateTodoCmd)
  RootCmd.AddCommand(CompleteTodoCmd)
}
