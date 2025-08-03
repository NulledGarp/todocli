package cmd

import (
	"fmt"
	"strings"
	"todocli/tasks"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := strings.Join(args, " ")
		all := tasks.LoadTasks()
		all = tasks.AddTask(all, title)
		tasks.SaveTasks(all)
		fmt.Println("Task added:", title)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
