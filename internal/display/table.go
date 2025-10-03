package display

import (
	"os"
	"time"

	"k/internal/models"

	"github.com/jedib0t/go-pretty/v6/table"
)

// DisplayProjectsAsTable displays projects in a formatted table
func DisplayProjectsAsTable(projects []models.Project) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Customer", "Parent Title", "Comment"})

	for _, project := range projects {
		t.AppendRow(table.Row{
			project.Customer,
			project.ParentTitle,
			project.Comment,
		})
	}

	t.SetStyle(table.StyleColoredBright)
	t.Render()
}

// DisplayTasksAsTable displays tasks in a formatted table
func DisplayTasksAsTable(tasks []models.Task) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Task ID", "Title", "Customer"})

	for _, task := range tasks {
		t.AppendRow(table.Row{
			task.ID,
			task.Title,
			task.Customer,
		})
	}

	t.SetStyle(table.StyleColoredBright)
	t.Render()
}

// DisplayTimesheetAsTable displays timesheet records in a formatted table
func DisplayTimesheetAsTable(records []models.TimesheetRecord) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Date", "Start", "End", "Duration", "Customer", "Project", "Activity", "Billable", "Exported"})

	for _, record := range records {
		t.AppendRow(table.Row{
			record.Date,
			record.StartTime,
			record.EndTime,
			record.Duration,
			record.Customer,
			record.Project,
			record.Activity,
			record.Billable,
			record.Exported,
		})
	}

	t.SetStyle(table.StyleColoredBright)
	t.Render()
}

// DisplayTodayTimesheetAsTable displays today's timesheet records in a formatted table
func DisplayTodayTimesheetAsTable(records []models.TimesheetRecord) {
	today := time.Now().Format("1/2/2006") // Format: M/D/YYYY (without leading zeros)

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Date", "Start", "End", "Duration", "Customer", "Project", "Activity", "Billable", "Exported"})

	for _, record := range records {
		if record.Date == today {
			t.AppendRow(table.Row{
				record.Date,
				record.StartTime,
				record.EndTime,
				record.Duration,
				record.Customer,
				record.Project,
				record.Activity,
				record.Billable,
				record.Exported,
			})
		}
	}

	t.SetStyle(table.StyleColoredBright)
	t.Render()
}
