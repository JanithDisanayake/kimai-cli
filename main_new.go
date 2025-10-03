package main

import (
	"fmt"
	"os"

	"k/internal/commands"
	"k/internal/config"

	"github.com/spf13/cobra"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	var rootCmd = &cobra.Command{
		Use:   "k",
		Short: "Kimai Terminal - A terminal client for Kimai time tracking",
		Long:  "Kimai Terminal is a command-line tool for interacting with Kimai time tracking system.",
	}

	var projectsCmd = &cobra.Command{
		Use:   "projects",
		Short: "List all visible projects",
		Long:  "List all visible projects from the Kimai system in a formatted table",
		Run: func(cmd *cobra.Command, args []string) {
			commands.ProjectsCommand(cfg)
		},
	}

	var lsCmd = &cobra.Command{
		Use:   "ls",
		Short: "List all tasks",
		Long:  "List all tasks from the Kimai system in a formatted table",
		Run: func(cmd *cobra.Command, args []string) {
			commands.LsCommand(cfg)
		},
	}

	var startCmd = &cobra.Command{
		Use:   "start",
		Short: "Start time tracking for a task",
		Long:  "Start time tracking for a specific task by its ID",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				fmt.Fprintf(os.Stderr, "Error: Task ID is required\n")
				fmt.Fprintf(os.Stderr, "Usage: k start {taskID}\n")
				os.Exit(1)
			}
			commands.StartCommand(cfg, args[0])
		},
	}

	var stopCmd = &cobra.Command{
		Use:   "stop",
		Short: "Stop time tracking for the active task",
		Long:  "Stop time tracking for the topmost (most recent) active timesheet record",
		Run: func(cmd *cobra.Command, args []string) {
			commands.StopCommand(cfg)
		},
	}

	var todayCmd = &cobra.Command{
		Use:   "today",
		Short: "Show today's timesheet records",
		Long:  "Display all timesheet records for today in a formatted table",
		Run: func(cmd *cobra.Command, args []string) {
			commands.TodayCommand(cfg)
		},
	}

	var statusCmd = &cobra.Command{
		Use:   "st",
		Short: "Show current tracking status",
		Long:  "Display the current tracking status - shows active task if tracking, or 'no task tracking' if not",
		Run: func(cmd *cobra.Command, args []string) {
			commands.StatusCommand(cfg)
		},
	}

	rootCmd.AddCommand(projectsCmd)
	rootCmd.AddCommand(lsCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(todayCmd)
	rootCmd.AddCommand(statusCmd)

	// Handle customer-specific commands like "k 1courier ls"
	// Check if the command is in the format "k {customer} ls"
	if len(os.Args) >= 3 && os.Args[2] == "ls" {
		// This is a customer-specific ls command
		commands.CustomerLsCommand(cfg, os.Args[1])
		return
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
