package commands

import (
	"fmt"
	"os"

	"k/internal/client"
	"k/internal/config"
	"k/internal/display"
)

// LsCommand handles the 'kimai ls' command
func LsCommand(cfg *config.Config) {
	kimaiClient := client.NewKimaiClient(cfg)

	tasks, err := kimaiClient.GetTasks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching tasks: %v\n", err)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	display.DisplayTasksAsTable(tasks)
}

// CustomerLsCommand handles the 'k {customer} ls' command
func CustomerLsCommand(cfg *config.Config, partialCustomerName string) {
	kimaiClient := client.NewKimaiClient(cfg)

	// Find customer by partial name match
	customerName, err := kimaiClient.FindCustomerByName(partialCustomerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding customer matching '%s': %v\n", partialCustomerName, err)
		os.Exit(1)
	}

	// Get customer ID by full name
	customerID, err := kimaiClient.GetCustomerIDByName(customerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding customer '%s': %v\n", customerName, err)
		os.Exit(1)
	}

	// Get tasks filtered by customer
	tasks, err := kimaiClient.GetTasks(customerID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching tasks for customer '%s': %v\n", customerName, err)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Printf("No tasks found for customer '%s'.\n", customerName)
		return
	}

	// Show which customer was matched if it was a partial match
	if partialCustomerName != customerName {
		fmt.Printf("Matched '%s' to customer '%s':\n", partialCustomerName, customerName)
	} else {
		fmt.Printf("Tasks for customer '%s':\n", customerName)
	}
	display.DisplayTasksAsTable(tasks)
}
