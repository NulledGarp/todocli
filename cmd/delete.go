package cmd

import (
	"fmt"
	"strconv"
	"todocli/tasks"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [task ID]",
	Short: "Delete a task",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := strconv.Atoi(args[0])
		all := tasks.LoadTasks()
		all = tasks.DeleteTask(all, id)
		tasks.SaveTasks(all)
		fmt.Println("Deleted task:", id)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
