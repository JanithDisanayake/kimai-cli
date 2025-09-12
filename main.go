package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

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

// Task represents a Kimai task
type Task struct {
	ID string `json:"id"`

	Title    string `json:"title"`
	Customer string `json:"customer"`
}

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

// KimaiClient handles API communication
type KimaiClient struct {
	BaseURL string
	Headers map[string]string
}

// NewKimaiClient creates a new Kimai client
func NewKimaiClient() *KimaiClient {
	// Load environment variables
	godotenv.Load()

	baseURL := os.Getenv("KIMAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://timetracker.cloudparallax.com/api"
	}

	return &KimaiClient{
		BaseURL: baseURL,
		Headers: map[string]string{
			"accept":             getEnvOrDefault("KIMAI_ACCEPT", "*/*"),
			"accept-language":    getEnvOrDefault("KIMAI_ACCEPT_LANGUAGE", "en-GB,en-US;q=0.9,en;q=0.8"),
			"content-type":       getEnvOrDefault("KIMAI_CONTENT_TYPE", "application/json"),
			"priority":           "u=1, i",
			"referer":            "https://timetracker.cloudparallax.com/en/tasks?customers%5B%5D=34&users%5B%5D=10&status%5B%5D=pending&status%5B%5D=progress&size=50&page=1&orderBy=end&order=ASC&searchTerm=&_token=" + getEnvOrDefault("KIMAI_PROJECTS_TOKEN", "28003854.B6gQWPPqxQc9IMBqb4DOWkbUX5V8U2QBlNSL3Mx2wos.PppIGrW4l24Oeq4iPPihNQWwG8EuHxAswqL6ib0Gpf1F_ykSvqmIaWRj9A") + "&performSearch=performSearch",
			"sec-ch-ua":          `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`,
			"sec-ch-ua-mobile":   "?0",
			"sec-ch-ua-platform": `"macOS"`,
			"sec-fetch-dest":     "empty",
			"sec-fetch-mode":     "cors",
			"sec-fetch-site":     "same-origin",
			"user-agent":         getEnvOrDefault("KIMAI_USER_AGENT", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36"),
			"x-requested-with":   "Kimai",
			"Cookie":             getEnvOrDefault("KIMAI_SESSION_COOKIE", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758087550%3AqDGBBuwjLiT-zwPgSuVxFy4JJBKz26nuCkx-lD5zJRc~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=05o8g5ji7oa0t8n6krvcfkvno4"),
		},
	}
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetProjects fetches projects from the API
func (c *KimaiClient) GetProjects() ([]Project, error) {
	url := fmt.Sprintf("%s/projects?visible=1&start=&end=", c.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(body, &projects); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return projects, nil
}

// GetCustomerIDByName fetches customer ID by customer name
func (c *KimaiClient) GetCustomerIDByName(customerName string) (int, error) {
	url := fmt.Sprintf("%s/projects?visible=1&start=&end=", c.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response body: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(body, &projects); err != nil {
		return 0, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Find customer ID by name
	for _, project := range projects {
		if project.ParentTitle == customerName {
			return project.Customer, nil
		}
	}

	return 0, fmt.Errorf("customer '%s' not found", customerName)
}

// GetAllCustomerNames fetches all customer names from projects
func (c *KimaiClient) GetAllCustomerNames() ([]string, error) {
	url := fmt.Sprintf("%s/projects?visible=1&start=&end=", c.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(body, &projects); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Extract unique customer names
	customerMap := make(map[string]bool)
	for _, project := range projects {
		customerMap[project.ParentTitle] = true
	}

	var customers []string
	for customer := range customerMap {
		customers = append(customers, customer)
	}

	return customers, nil
}

// FindCustomerByName finds a customer by partial name match
func (c *KimaiClient) FindCustomerByName(partialName string) (string, error) {
	customers, err := c.GetAllCustomerNames()
	if err != nil {
		return "", err
	}

	partialName = strings.ToLower(partialName)

	// First try exact match
	for _, customer := range customers {
		if strings.ToLower(customer) == partialName {
			return customer, nil
		}
	}

	// Then try prefix match
	for _, customer := range customers {
		if strings.HasPrefix(strings.ToLower(customer), partialName) {
			return customer, nil
		}
	}

	// Then try contains match
	for _, customer := range customers {
		if strings.Contains(strings.ToLower(customer), partialName) {
			return customer, nil
		}
	}

	return "", fmt.Errorf("no customer found matching '%s'", partialName)
}

// GetTasks fetches tasks from the HTML page
func (c *KimaiClient) GetTasks(customerID ...int) ([]Task, error) {
	tasksURL := os.Getenv("KIMAI_TASKS_URL")
	if tasksURL == "" {
		tasksURL = "https://timetracker.cloudparallax.com/en/tasks"
	}

	token := getEnvOrDefault("KIMAI_TASKS_TOKEN", "d6dce48eecbb3c322e5.spAf-inAqheUFks3ciaOB5IxVOXHxePASjPf4tQvCr8.-chbinn5nXnAYiwBM079c950edygibGQMnbsq6NocPHAqDK2ULH6Wd8hJA")
	url := fmt.Sprintf("%s?users%%5B%%5D=10&status%%5B%%5D=pending&status%%5B%%5D=progress&size=50&page=1&orderBy=end&order=ASC&searchTerm=&_token=%s&performSearch=performSearch", tasksURL, token)

	// Add customer filter if provided
	if len(customerID) > 0 && customerID[0] > 0 {
		url += fmt.Sprintf("&customers%%5B%%5D=%d", customerID[0])
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for tasks request
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("priority", "u=0, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/tasks")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "document")
	req.Header.Set("sec-fetch-mode", "navigate")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-fetch-user", "?1")
	req.Header.Set("upgrade-insecure-requests", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36")
	req.Header.Set("Cookie", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758098665%3Aotj0hJjbxDzqM8upGnx41k8SJhSUEhES3i01X7NTpQs~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=m0ghuue1td0ibj9psk69ijdvn6")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var tasks []Task

	// Extract task data from HTML table rows
	doc.Find("tbody tr").Each(func(i int, s *goquery.Selection) {
		// Extract task ID from data-href attribute
		href, exists := s.Attr("data-href")
		if !exists {
			return
		}

		// Extract ID from href like "/en/tasks/470/details"
		re := regexp.MustCompile(`/en/tasks/(\d+)/details`)
		matches := re.FindStringSubmatch(href)
		if len(matches) < 2 {
			return
		}
		taskID := matches[1]

		// Extract title from the title column
		title := s.Find("td.col_title span").First().Text()
		title = strings.TrimSpace(title)

		// Extract customer from the customer column
		customer := s.Find("td.col_customer span.label-customer").Text()
		customer = strings.TrimSpace(customer)

		if taskID != "" && title != "" && customer != "" {
			tasks = append(tasks, Task{
				ID:       taskID,
				Title:    title,
				Customer: customer,
			})
		}
	})

	return tasks, nil
}

// StartTask starts time tracking for a task
func (c *KimaiClient) StartTask(taskID string) error {
	url := fmt.Sprintf("https://timetracker.cloudparallax.com/api/tasks/%s/start", taskID)

	req, err := http.NewRequest("PATCH", url, strings.NewReader("{}"))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for task start request
	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("origin", "https://timetracker.cloudparallax.com")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/timesheet/")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36")
	req.Header.Set("x-requested-with", "Kimai")
	req.Header.Set("Cookie", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758098665%3Aotj0hJjbxDzqM8upGnx41k8SJhSUEhES3i01X7NTpQs~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=m0ghuue1td0ibj9psk69ijdvn6")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	return nil
}

// StopTask stops time tracking for a task
func (c *KimaiClient) StopTask(taskID string) error {
	url := fmt.Sprintf("https://timetracker.cloudparallax.com/api/timesheets/%s/stop", taskID)

	req, err := http.NewRequest("PATCH", url, strings.NewReader("{}"))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for task stop request (updated with correct headers from curl)
	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("content-type", "application/json")
	req.Header.Set("origin", "https://timetracker.cloudparallax.com")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/timesheet/")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36")
	req.Header.Set("x-requested-with", "Kimai")
	req.Header.Set("Cookie", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758098665%3Aotj0hJjbxDzqM8upGnx41k8SJhSUEhES3i01X7NTpQs~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=m0ghuue1td0ibj9psk69ijdvn6; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758106828%3A_hnQIY_Uy4pJakcKY5kFoPoseGgRS6nbPjgGeS3xF0Y~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	return nil
}

// GetTimesheetRecords fetches timesheet records from the HTML page
func (c *KimaiClient) GetTimesheetRecords() ([]TimesheetRecord, error) {
	timesheetURL := os.Getenv("KIMAI_TIMESHEET_URL")
	if timesheetURL == "" {
		timesheetURL = "https://timetracker.cloudparallax.com/en/timesheet/"
	}

	token := getEnvOrDefault("KIMAI_TIMESHEET_TOKEN", "5b80cf.hVVxv3VLJI7RYcrD5ljZjHXODTAfXaONuLu9VicoOn8.7Dsa_TAtdva-DrmkryiY6wL9Q0RUatHn3o_sIWUQCCWwFzvvRnNRwYIThw")
	url := fmt.Sprintf("%s?daterange=&state=1&billable=0&exported=1&size=50&page=1&orderBy=begin&order=DESC&searchTerm=&_token=%s&performSearch=performSearch", timesheetURL, token)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for timesheet request
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("priority", "u=0, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/timesheet/")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "document")
	req.Header.Set("sec-fetch-mode", "navigate")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-fetch-user", "?1")
	req.Header.Set("upgrade-insecure-requests", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36")
	req.Header.Set("Cookie", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758106759%3Apn8DqGIbNnxq19JMhVD7QEHdv3X51KNd5BP2kG_DisY~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=9aqg2e32uf8r04t7pc5eunkk2i")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var records []TimesheetRecord

	// Extract timesheet data from HTML table rows
	doc.Find("tbody tr").Each(func(i int, s *goquery.Selection) {
		// Skip empty rows (rows with only empty cells)
		if s.Find("td").Length() == 0 {
			return
		}

		// Extract ID from checkbox value
		checkbox := s.Find("input[type='checkbox'][name='id']")
		id := ""
		if val, exists := checkbox.Attr("value"); exists {
			id = val
		}

		// Extract date
		date := strings.TrimSpace(s.Find("td.col_date").Text())

		// Extract start time
		startTime := strings.TrimSpace(s.Find("td.col_starttime").Text())

		// Extract end time
		endTime := strings.TrimSpace(s.Find("td.col_endtime").Text())

		// Extract duration
		duration := strings.TrimSpace(s.Find("td.col_duration").Text())

		// Extract customer
		customer := strings.TrimSpace(s.Find("td.col_customer span.label-customer").Text())

		// Extract project
		project := strings.TrimSpace(s.Find("td.col_project span.label-project").Text())

		// Extract activity
		activity := strings.TrimSpace(s.Find("td.col_activity span.label-activity").Text())

		// Extract description
		description := strings.TrimSpace(s.Find("td.col_description").Text())

		// Extract tags
		var tags []string
		s.Find("td.col_tags .tag").Each(func(j int, tag *goquery.Selection) {
			tagText := strings.TrimSpace(tag.Text())
			if tagText != "" {
				tags = append(tags, tagText)
			}
		})

		// Extract billable status
		billable := strings.TrimSpace(s.Find("td.col_billable .badge").Text())

		// Extract exported status
		exported := strings.TrimSpace(s.Find("td.col_exported .badge").Text())

		// Only add records that have essential data
		if id != "" && date != "" {
			records = append(records, TimesheetRecord{
				ID:          id,
				Date:        date,
				StartTime:   startTime,
				EndTime:     endTime,
				Duration:    duration,
				Customer:    customer,
				Project:     project,
				Activity:    activity,
				Description: description,
				Tags:        tags,
				Billable:    billable,
				Exported:    exported,
			})
		}
	})

	return records, nil
}

// GetTopmostTimesheetRecordID gets the ID of the topmost (most recent) timesheet record
func (c *KimaiClient) GetTopmostTimesheetRecordID() (string, error) {
	timesheetURL := os.Getenv("KIMAI_TIMESHEET_URL")
	if timesheetURL == "" {
		timesheetURL = "https://timetracker.cloudparallax.com/en/timesheet/"
	}

	token := getEnvOrDefault("KIMAI_TIMESHEET_TOKEN", "5b80cf.hVVxv3VLJI7RYcrD5ljZjHXODTAfXaONuLu9VicoOn8.7Dsa_TAtdva-DrmkryiY6wL9Q0RUatHn3o_sIWUQCCWwFzvvRnNRwYIThw")
	url := fmt.Sprintf("%s?daterange=&state=1&billable=0&exported=1&size=50&page=1&orderBy=begin&order=DESC&searchTerm=&_token=%s&performSearch=performSearch", timesheetURL, token)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for timesheet request
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("cache-control", "max-age=0")
	req.Header.Set("priority", "u=0, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/tasks")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?1")
	req.Header.Set("sec-ch-ua-platform", `"Android"`)
	req.Header.Set("sec-fetch-dest", "document")
	req.Header.Set("sec-fetch-mode", "navigate")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-fetch-user", "?1")
	req.Header.Set("upgrade-insecure-requests", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Linux; Android 6.0; Nexus 5 Build/MRA58N) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Mobile Safari/537.36")
	req.Header.Set("Cookie", "_ga=GA1.1.1380672675.1729249784; _hjSessionUser_5226489=eyJpZCI6IjliNzVhOGNhLWUxMmQtNWQyYy1iMzlkLWMzYzNhMzY1OTg4MSIsImNyZWF0ZWQiOjE3MzMyMDA4MTIwNjgsImV4aXN0aW5nIjp0cnVlfQ==; ph_phc_v6Dfahcyfx1WAMbqqH4LD2RjCUhzq9TX7JGIA0twmyP_posthog=%7B%22distinct_id%22%3A%220197f2e2-14ce-7963-82b5-93f8bb05ea0a%22%2C%22%24sesid%22%3A%5B1752127682174%2C%220197f2e2-14cb-7565-a82a-c241da7a817c%22%2C1752126592203%5D%2C%22%24initial_person_info%22%3A%7B%22r%22%3A%22%24direct%22%2C%22u%22%3A%22https%3A%2F%2Ftourexter.cloudparallax.com%2F%22%7D%7D; _ga_CTV9J3CQDK=GS2.1.s1756710268$o55$g0$t1756710268$j60$l0$h0; K2P=desktop; REMEMBERME=App.Entity.User%3ASmFuaXRo%3A1758106759%3Apn8DqGIbNnxq19JMhVD7QEHdv3X51KNd5BP2kG_DisY~RWNAP-PIAwhAAzCjVJx1ihrc75LbVktEDR7t3NqAsBU~; PHPSESSID=9aqg2e32uf8r04t7pc5eunkk2i")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Find the first table row with a checkbox (topmost record)
	var taskID string
	doc.Find("tbody tr").Each(func(i int, s *goquery.Selection) {
		if taskID != "" {
			return // Already found the first one
		}

		// Extract ID from checkbox value
		checkbox := s.Find("input[type='checkbox'][name='id']")
		if val, exists := checkbox.Attr("value"); exists && val != "" {
			taskID = val
		}
	})

	if taskID == "" {
		return "", fmt.Errorf("no active timesheet record found to stop")
	}

	return taskID, nil
}

// DisplayProjectsAsTable displays projects in a formatted table
func DisplayProjectsAsTable(projects []Project) {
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

// projectsCommand handles the 'kimai projects' command
func projectsCommand(cmd *cobra.Command, args []string) {
	client := NewKimaiClient()

	projects, err := client.GetProjects()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching projects: %v\n", err)
		os.Exit(1)
	}

	if len(projects) == 0 {
		fmt.Println("No projects found.")
		return
	}

	DisplayProjectsAsTable(projects)
}

// DisplayTasksAsTable displays tasks in a formatted table
func DisplayTasksAsTable(tasks []Task) {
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
func DisplayTimesheetAsTable(records []TimesheetRecord) {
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

// lsCommand handles the 'kimai ls' command
func lsCommand(cmd *cobra.Command, args []string) {
	client := NewKimaiClient()

	tasks, err := client.GetTasks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching tasks: %v\n", err)
		os.Exit(1)
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	DisplayTasksAsTable(tasks)
}

// customerLsCommand handles the 'k {customer} ls' command
func customerLsCommand(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: Customer name is required\n")
		fmt.Fprintf(os.Stderr, "Usage: k {customer} ls\n")
		os.Exit(1)
	}

	partialCustomerName := args[0]
	client := NewKimaiClient()

	// Find customer by partial name match
	customerName, err := client.FindCustomerByName(partialCustomerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding customer matching '%s': %v\n", partialCustomerName, err)
		os.Exit(1)
	}

	// Get customer ID by full name
	customerID, err := client.GetCustomerIDByName(customerName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding customer '%s': %v\n", customerName, err)
		os.Exit(1)
	}

	// Get tasks filtered by customer
	tasks, err := client.GetTasks(customerID)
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
	DisplayTasksAsTable(tasks)
}

// startCommand handles the 'k start {taskID}' command
func startCommand(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: Task ID is required\n")
		fmt.Fprintf(os.Stderr, "Usage: k start {taskID}\n")
		os.Exit(1)
	}

	taskID := args[0]
	client := NewKimaiClient()

	err := client.StartTask(taskID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error starting task %s: %v\n", taskID, err)
		os.Exit(1)
	}

	fmt.Printf("✅ Started time tracking for task %s\n", taskID)
}

// stopCommand handles the 'k stop' command
func stopCommand(cmd *cobra.Command, args []string) {
	client := NewKimaiClient()

	// Get the topmost timesheet record ID
	fmt.Println("Finding active timesheet record...")
	taskID, err := client.GetTopmostTimesheetRecordID()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding active timesheet record: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found active timesheet record: %s\n", taskID)

	err = client.StopTask(taskID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping task %s: %v\n", taskID, err)
		os.Exit(1)
	}

	fmt.Printf("⏹️  Stopped time tracking for task %s\n", taskID)
}

// todayCommand handles the 'k today' command
func todayCommand(cmd *cobra.Command, args []string) {
	client := NewKimaiClient()

	records, err := client.GetTimesheetRecords()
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
	var todayRecords []TimesheetRecord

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
	DisplayTimesheetAsTable(todayRecords)
}

// statusCommand handles the 'k st' command
func statusCommand(cmd *cobra.Command, args []string) {
	client := NewKimaiClient()

	records, err := client.GetTimesheetRecords()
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
	var todayRecords []TimesheetRecord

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

func main() {
	var rootCmd = &cobra.Command{
		Use:   "k",
		Short: "Kimai Terminal - A terminal client for Kimai time tracking",
		Long:  "Kimai Terminal is a command-line tool for interacting with Kimai time tracking system.",
	}

	var projectsCmd = &cobra.Command{
		Use:   "projects",
		Short: "List all visible projects",
		Long:  "List all visible projects from the Kimai system in a formatted table",
		Run:   projectsCommand,
	}

	var lsCmd = &cobra.Command{
		Use:   "ls",
		Short: "List all tasks",
		Long:  "List all tasks from the Kimai system in a formatted table",
		Run:   lsCommand,
	}

	var startCmd = &cobra.Command{
		Use:   "start",
		Short: "Start time tracking for a task",
		Long:  "Start time tracking for a specific task by its ID",
		Run:   startCommand,
	}

	var stopCmd = &cobra.Command{
		Use:   "stop",
		Short: "Stop time tracking for the active task",
		Long:  "Stop time tracking for the topmost (most recent) active timesheet record",
		Run:   stopCommand,
	}

	var todayCmd = &cobra.Command{
		Use:   "today",
		Short: "Show today's timesheet records",
		Long:  "Display all timesheet records for today in a formatted table",
		Run:   todayCommand,
	}

	var statusCmd = &cobra.Command{
		Use:   "st",
		Short: "Show current tracking status",
		Long:  "Display the current tracking status - shows active task if tracking, or 'no task tracking' if not",
		Run:   statusCommand,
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
		customerLsCommand(nil, []string{os.Args[1]})
		return
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
