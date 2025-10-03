package models

// TimesheetRecord represents a timesheet entry from HTML
type TimesheetRecord struct {
	ID          string
	Date        string
	StartTime   string
	EndTime     string
	Duration    string
	Customer    string
	Project     string
	Activity    string
	Description string
	Tags        []string
	Billable    string
	Exported    string
}
