package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"k/internal/config"
	"k/internal/models"

	"github.com/PuerkitoBio/goquery"
)

// KimaiClient handles API communication
type KimaiClient struct {
	config *config.Config
	client *http.Client
}

// NewKimaiClient creates a new Kimai client
func NewKimaiClient(cfg *config.Config) *KimaiClient {
	return &KimaiClient{
		config: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetProjects fetches projects from the API
func (c *KimaiClient) GetProjects() ([]models.Project, error) {
	url := fmt.Sprintf("%s/projects?visible=1&start=&end=", c.config.BaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	c.addAPIHeaders(req)

	resp, err := c.client.Do(req)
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

	var projects []models.Project
	if err := json.Unmarshal(body, &projects); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return projects, nil
}

// GetCustomerIDByName fetches customer ID by customer name
func (c *KimaiClient) GetCustomerIDByName(customerName string) (int, error) {
	projects, err := c.GetProjects()
	if err != nil {
		return 0, err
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
	projects, err := c.GetProjects()
	if err != nil {
		return nil, err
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
func (c *KimaiClient) GetTasks(customerID ...int) ([]models.Task, error) {
	token := c.config.TasksToken
	url := fmt.Sprintf("%s?users%%5B%%5D=10&status%%5B%%5D=pending&status%%5B%%5D=progress&size=50&page=1&orderBy=end&order=ASC&searchTerm=&_token=%s&performSearch=performSearch", c.config.TasksURL, token)

	// Add customer filter if provided
	if len(customerID) > 0 && customerID[0] > 0 {
		url += fmt.Sprintf("&customers%%5B%%5D=%d", customerID[0])
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for tasks request
	c.addTasksHeaders(req)

	resp, err := c.client.Do(req)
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

	var tasks []models.Task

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
			tasks = append(tasks, models.Task{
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
	c.addTaskActionHeaders(req)

	resp, err := c.client.Do(req)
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

	// Add headers for task stop request
	c.addTaskActionHeaders(req)

	resp, err := c.client.Do(req)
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
func (c *KimaiClient) GetTimesheetRecords() ([]models.TimesheetRecord, error) {
	token := c.config.TimesheetToken
	url := fmt.Sprintf("%s?daterange=&state=1&billable=0&exported=1&size=50&page=1&orderBy=begin&order=DESC&searchTerm=&_token=%s&performSearch=performSearch", c.config.TimesheetURL, token)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for timesheet request
	c.addTimesheetHeaders(req)

	resp, err := c.client.Do(req)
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

	var records []models.TimesheetRecord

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
			records = append(records, models.TimesheetRecord{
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
	token := c.config.TimesheetToken
	url := fmt.Sprintf("%s?daterange=&state=1&billable=0&exported=1&size=50&page=1&orderBy=begin&order=DESC&searchTerm=&_token=%s&performSearch=performSearch", c.config.TimesheetURL, token)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers for timesheet request
	c.addTimesheetHeaders(req)

	resp, err := c.client.Do(req)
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

// addAPIHeaders adds headers for API requests
func (c *KimaiClient) addAPIHeaders(req *http.Request) {
	req.Header.Set("accept", c.config.Accept)
	req.Header.Set("accept-language", c.config.AcceptLanguage)
	req.Header.Set("content-type", c.config.ContentType)
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://timetracker.cloudparallax.com/en/tasks?customers%5B%5D=34&users%5B%5D=10&status%5B%5D=pending&status%5B%5D=progress&size=50&page=1&orderBy=end&order=ASC&searchTerm=&_token="+c.config.ProjectsToken+"&performSearch=performSearch")
	req.Header.Set("sec-ch-ua", `"Not;A=Brand";v="99", "Google Chrome";v="139", "Chromium";v="139"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("user-agent", c.config.UserAgent)
	req.Header.Set("x-requested-with", "Kimai")
	req.Header.Set("Cookie", c.config.SessionCookie)
}

// addTasksHeaders adds headers for tasks requests
func (c *KimaiClient) addTasksHeaders(req *http.Request) {
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("accept-language", c.config.AcceptLanguage)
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
	req.Header.Set("user-agent", c.config.UserAgent)
	req.Header.Set("Cookie", c.config.SessionCookie)
}

// addTaskActionHeaders adds headers for task start/stop requests
func (c *KimaiClient) addTaskActionHeaders(req *http.Request) {
	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", c.config.AcceptLanguage)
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
	req.Header.Set("user-agent", c.config.UserAgent)
	req.Header.Set("x-requested-with", "Kimai")
	req.Header.Set("Cookie", c.config.SessionCookie)
}

// addTimesheetHeaders adds headers for timesheet requests
func (c *KimaiClient) addTimesheetHeaders(req *http.Request) {
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7")
	req.Header.Set("accept-language", c.config.AcceptLanguage)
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
	req.Header.Set("user-agent", c.config.UserAgent)
	req.Header.Set("Cookie", c.config.SessionCookie)
}
