package models

// Project represents a Kimai project
type Project struct {
	ID               int           `json:"id"`
	Name             string        `json:"name"`
	ParentTitle      string        `json:"parentTitle"`
	Customer         int           `json:"customer"`
	Comment          string        `json:"comment"`
	Visible          bool          `json:"visible"`
	Billable         bool          `json:"billable"`
	OrderNumber      *int          `json:"orderNumber"`
	Start            *string       `json:"start"`
	End              *string       `json:"end"`
	MetaFields       []interface{} `json:"metaFields"`
	Teams            []Team        `json:"teams"`
	GlobalActivities bool          `json:"globalActivities"`
	Number           *int          `json:"number"`
	Color            *string       `json:"color"`
}

// Team represents a project team
type Team struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Color *string `json:"color"`
}
