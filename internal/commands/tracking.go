package commands

import (
	"fmt"
	"os"
	"time"

	"k/internal/client"
	"k/internal/config"
	"k/internal/display"
	"k/internal/models"
)

// StartCommand handles the 'k start {taskID}' command
func StartCommand(cfg *config.Config, taskID string) {
	kimaiClient := client.NewKimaiClient(cfg)

	err := kimaiClient.StartTask(taskID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error starting task %s: %v\n", taskID, err)
		os.Exit(1)
	}

	fmt.Printf("✅ Started time tracking for task %s\n", taskID)
}

// StopCommand handles the 'k stop' command
func StopCommand(cfg *config.Config) {
	kimaiClient := client.NewKimaiClient(cfg)

	// Get the topmost timesheet record ID
	fmt.Println("Finding active timesheet record...")
	taskID, err := kimaiClient.GetTopmostTimesheetRecordID()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding active timesheet record: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found active timesheet record: %s\n", taskID)

	err = kimaiClient.StopTask(taskID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping task %s: %v\n", taskID, err)
		os.Exit(1)
	}

	fmt.Printf("⏹️  Stopped time tracking for task %s\n", taskID)
}

// TodayCommand handles the 'k today' command
func TodayCommand(cfg *config.Config) {
	kimaiClient := client.NewKimaiClient(cfg)

	records, err := kimaiClient.GetTimesheetRecords()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching timesheet records: %v\n", err)
		os.Exit(1)
	}

	if len(records) == 0 {
		fmt.Println("No timesheet records found.")
		return
	}

	// Filter records for today
	today := time.Now().Format("1/2/2006") // Format: M/D/YYYY (without leading zeros)
	var todayRecords []models.TimesheetRecord

	for _, record := range records {
		if record.Date == today {
			todayRecords = append(todayRecords, record)
		}
	}

	if len(todayRecords) == 0 {
		fmt.Printf("No timesheet records found for today (%s).\n", today)
		return
	}

	fmt.Printf("Timesheet records for today (%s):\n", today)
	display.DisplayTimesheetAsTable(todayRecords)
}

// StatusCommand handles the 'k st' command
func StatusCommand(cfg *config.Config) {
	kimaiClient := client.NewKimaiClient(cfg)

	records, err := kimaiClient.GetTimesheetRecords()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching timesheet records: %v\n", err)
		os.Exit(1)
	}

	if len(records) == 0 {
		fmt.Println("No timesheet records found.")
		return
	}

	// Filter records for today
	today := time.Now().Format("1/2/2006") // Format: M/D/YYYY (without leading zeros)
	var todayRecords []models.TimesheetRecord

	for _, record := range records {
		if record.Date == today {
			todayRecords = append(todayRecords, record)
		}
	}

	if len(todayRecords) == 0 {
		fmt.Printf("No timesheet records found for today (%s).\n", today)
		return
	}

	// Get the first row (most recent record)
	firstRecord := todayRecords[0]

	// Check if end time exists (handle various dash characters and empty strings)
	if firstRecord.EndTime == "" || firstRecord.EndTime == "-" || firstRecord.EndTime == "‐" {
		// No end time - task is currently tracking
		fmt.Println("Currently tracking:")
		fmt.Printf("  Task: %s\n", firstRecord.Activity)
		fmt.Printf("  Project: %s\n", firstRecord.Project)
		fmt.Printf("  Customer: %s\n", firstRecord.Customer)
		fmt.Printf("  Started: %s\n", firstRecord.StartTime)
		if firstRecord.Description != "" {
			fmt.Printf("  Description: %s\n", firstRecord.Description)
		}
	} else {
		// End time exists - no task is tracking
		fmt.Println("No task is currently tracking.")
	}
}
