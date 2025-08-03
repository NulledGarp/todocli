package cmd

import (
	"fmt"
	"strconv"
	"todocli/tasks"

	"github.com/spf13/cobra"
)

var completeCmd = &cobra.Command{
	Use:   "complete [task ID]",
	Short: "Mark a task as completed",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, _ := strconv.Atoi(args[0])
		all := tasks.LoadTasks()
		all = tasks.CompleteTask(all, id)
		tasks.SaveTasks(all)
		fmt.Println("Completed task:", id)
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
