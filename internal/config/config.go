package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	BaseURL        string
	SessionCookie  string
	ProjectsToken  string
	TasksToken     string
	TimesheetToken string
	TasksURL       string
	TimesheetURL   string
	Accept         string
	AcceptLanguage string
	ContentType    string
	UserAgent      string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	return &Config{
		BaseURL:        getEnvOrDefault("KIMAI_BASE_URL", "https://timetracker.cloudparallax.com/api"),
		SessionCookie:  getEnvOrDefault("KIMAI_SESSION_COOKIE", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758087550%3AqDGBBuwjLiT-zwPgSuVxFy4JJBKz26nuCkx-lD5zJRc~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=05o8g5ji7oa0t8n6krvcfkvno4"),
		ProjectsToken:  getEnvOrDefault("KIMAI_PROJECTS_TOKEN", "28003854.B6gQWPPqxQc9IMBqb4DOWkbUX5V8U2QBlNSL3Mx2wos.PppIGrW4l24Oeq4iPPihNQWwG8EuHxAswqL6ib0Gpf1F_ykSvqmIaWRj9A"),
		TasksToken:     getEnvOrDefault("KIMAI_TASKS_TOKEN", "d6dce48eecbb3c322e5.spAf-inAqheUFks3ciaOB5IxVOXHxePASjPf4tQvCr8.-chbinn5nXnAYiwBM079c950edygibGQMnbsq6NocPHAqDK2ULH6Wd8hJA"),
		TimesheetToken: getEnvOrDefault("KIMAI_TIMESHEET_TOKEN", "5b80cf.hVVxv3VLJI7RYcrD5ljZjHXODTAfXaONuLu9VicoOn8.7Dsa_TAtdva-DrmkryiY6wL9Q0RUatHn3o_sIWUQCCWwFzvvRnNRwYIThw"),
		TasksURL:       getEnvOrDefault("KIMAI_TASKS_URL", "https://timetracker.cloudparallax.com/en/tasks"),
		TimesheetURL:   getEnvOrDefault("KIMAI_TIMESHEET_URL", "https://timetracker.cloudparallax.com/en/timesheet/"),
		Accept:         getEnvOrDefault("KIMAI_ACCEPT", "*/*"),
		AcceptLanguage: getEnvOrDefault("KIMAI_ACCEPT_LANGUAGE", "en-GB,en-US;q=0.9,en;q=0.8"),
		ContentType:    getEnvOrDefault("KIMAI_CONTENT_TYPE", "application/json"),
		UserAgent:      getEnvOrDefault("KIMAI_USER_AGENT", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36"),
	}, nil
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
