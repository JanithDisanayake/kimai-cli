# Kimai Terminal

A terminal application for interacting with Kimai time tracking system.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

---

## 👥 For Users

### Features

- `k projects` - List all visible projects in a formatted table
- `k ls` - List all tasks
- `k {customer} ls` - List tasks for a specific customer (with auto-completion)
- `k start {taskID}` - Start time tracking for a task
- `k stop {taskID}` - Stop time tracking for a task

### Quick Start

1. **Install the application:**
   ```bash
   # From personal repository
   go install github.com/JanithDisanayake/kimai-cli@latest
   
   # Or from company repository
   go install github.com/CloudParallax/kimai-terminal@latest
   ```

2. **Set up your environment:**
   ```bash
   # Copy the example configuration
   cp .env.example .env
   
   # Edit .env with your Kimai credentials
   nano .env
   ```

3. **Start using:**
   ```bash
   k projects
   k ls
   k cl ls  # Short for cloudparallax
   k start 123
   k stop 123
   ```

### Installation

1. Make sure you have Go 1.21 or later installed
2. Clone this repository
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Install the application globally:
   ```bash
   go install .
   ```

This will install the `k` command to your `$GOPATH/bin` directory (usually `~/go/bin`), which should be in your PATH.

### Configuration

Create a `.env` file in your project directory with your Kimai credentials:

```bash
# Copy the example
cp .env.example .env

# Edit with your details
nano .env
```

Required environment variables:
- `KIMAI_BASE_URL` - Your Kimai API base URL
- `KIMAI_SESSION_COOKIE` - Your session cookie
- `KIMAI_PROJECTS_TOKEN` - API token for projects
- `KIMAI_TASKS_TOKEN` - API token for tasks

### Usage Examples

```bash
# List all projects
k projects

# List all tasks
k ls

# List tasks for a specific customer (full name)
k cloudparallax ls

# List tasks for a customer (partial name - auto-completion)
k cl ls
k 1c ls
k tr ls

# Start time tracking
k start 123

# Stop time tracking
k stop 123
```

### Command Aliases

The tool supports intelligent customer name matching:

- `k cl ls` → `cloudparallax`
- `k 1c ls` → `1courier`
- `k tr ls` → `tripvasco`
- `k t ls` → `tripvasco` (first match)

### Troubleshooting

#### Command Not Found
If you get `k: command not found`, make sure:
1. Go is installed and `go install .` completed successfully
2. `$GOPATH/bin` is in your PATH
3. You've restarted your terminal after installation

#### API Errors
- Check your internet connection
- Verify the Kimai server is accessible
- Ensure your session cookies are valid
- Check your `.env` file configuration

---

## 👨‍💻 For Developers

### Development Setup

1. **Clone the repository:**
   ```bash
   # From personal repository
   git clone https://github.com/JanithDisanayake/kimai-cli.git
   cd kimai-cli
   
   # Or from company repository
   git clone https://github.com/CloudParallax/kimai-terminal.git
   cd kimai-terminal
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Set up environment:**
   ```bash
   cp .env.example .env
   # Edit .env with your test credentials
   ```

4. **Build and test:**
   ```bash
   go build -o k
   ./k projects
   ```

### Project Structure

```
kimai-terminal/
├── main.go           # Main application code
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
├── .env.example     # Environment configuration template
├── .env             # Your environment variables (gitignored)
├── .gitignore       # Git ignore rules
├── LICENSE          # MIT License
└── README.md        # This file
```

### Dependencies

- **cobra** - CLI framework
- **go-pretty** - Table formatting
- **goquery** - HTML parsing
- **godotenv** - Environment variable loading

### Development Workflow

1. **Make changes** to the source code
2. **Test locally:**
   ```bash
   go run main.go projects
   ```
3. **Build and test:**
   ```bash
   go build -o k
   ./k ls
   ```
4. **Install globally:**
   ```bash
   go install .
   ```

### Multiple Repository Management

This project supports both personal and company repositories. Use the included helper script:

```bash
# Load helper functions
source git-helpers.sh

# Push to both repositories
push_all

# Check sync status
sync_check

# Show status overview
status_all

# Setup remotes (first time only)
setup_remotes
```

**Available Commands:**
- `push_all` - Push to both personal and company repositories
- `sync_check` - Check sync status between repositories  
- `status_all` - Show status of both repositories
- `setup_remotes` - Setup both personal and company remotes

### Updating the Application

When you make changes to the code, follow these steps to update the installed binary:

1. **Make your code changes** in the source files
2. **Update dependencies** (if you added new ones):
   ```bash
   go mod tidy
   ```
3. **Reinstall the application**:
   ```bash
   go install .
   ```

The `go install .` command will:
- Compile the updated code
- Replace the existing binary in `$GOPATH/bin`
- Make the new version available globally

### Development History

This project was developed with organized commits reflecting each development step:

#### Commit History

1. **Initial Setup** (`166e19c`)
   - Set up Go project with dependencies
   - Added cobra, go-pretty, goquery, and godotenv
   - Created .gitignore for Go projects

2. **Basic Project Structure** (`ba2c929`)
   - Implemented Project and Team structs
   - Created KimaiClient for API communication
   - Added GetProjects method and projects command
   - Implemented table formatting with go-pretty

3. **Tasks Listing** (`f39cb85`)
   - Added Task struct for task data
   - Implemented GetTasks with HTML parsing using goquery
   - Created ls command (k ls) to list all tasks
   - Added regex extraction for task ID, title, and customer

4. **Customer Filtering** (`d27d194`)
   - Added GetCustomerIDByName method
   - Implemented customer-specific task filtering
   - Created customerLsCommand for 'k {customer} ls'
   - Added custom argument parsing for customer commands

5. **Partial Name Matching** (`6ca44b6`)
   - Added GetAllCustomerNames method
   - Implemented FindCustomerByName with intelligent matching
   - Support for exact, prefix, and contains matching
   - Added case-insensitive matching and user feedback

6. **Time Tracking** (`00a2aec`)
   - Implemented StartTask and StopTask methods
   - Added start and stop commands for time tracking
   - Support for PATCH requests to Kimai API
   - Added comprehensive error handling

7. **Environment Configuration** (`927b529`)
   - Added .env.example template
   - Implemented environment variable support
   - Added godotenv integration
   - Support for secure credential management

### Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Test your changes: `go test ./...`
5. Commit your changes: `git commit -m "Add feature"`
6. Push to the branch: `git push origin feature-name`
7. Submit a pull request

### Code Style

- Follow Go standard formatting: `gofmt -s -w .`
- Use meaningful variable names
- Add comments for complex logic
- Handle errors appropriately
- Write tests for new features

### Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestFunctionName
```

### Building for Different Platforms

```bash
# Build for current platform
go build -o k

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o k-linux

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o k.exe

# Build for macOS
GOOS=darwin GOARCH=amd64 go build -o k-macos
```

### License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.