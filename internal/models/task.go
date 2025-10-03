package models

// Task represents a Kimai task
type Task struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Customer string `json:"customer"`
}
