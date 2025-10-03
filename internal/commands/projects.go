package commands

import (
	"fmt"
	"os"

	"k/internal/client"
	"k/internal/config"
	"k/internal/display"
)

// ProjectsCommand handles the 'kimai projects' command
func ProjectsCommand(cfg *config.Config) {
	kimaiClient := client.NewKimaiClient(cfg)

	projects, err := kimaiClient.GetProjects()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching projects: %v\n", err)
		os.Exit(1)
	}

	if len(projects) == 0 {
		fmt.Println("No projects found.")
		return
	}

	display.DisplayProjectsAsTable(projects)
}
