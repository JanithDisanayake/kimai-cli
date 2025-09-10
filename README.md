# Kimai Terminal

A terminal application for interacting with Kimai time tracking system.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Features

- `k projects` - List all visible projects in a formatted table
- `k ls` - List all tasks
- `k {customer} ls` - List tasks for a specific customer

## Development Journey: From Local Binary to Global Command

Here's the complete journey from creating a local binary to making it a global terminal command:

### Step 1: Create the Go Module
```bash
# Initialize Go module
go mod init kimai

# Add dependencies
go mod tidy
```

### Step 2: Build and Test Locally
```bash
# Build the binary locally
go build -o k

# Test with ./ prefix
./k projects
```

### Step 3: Make it a Global Command
```bash
# Install globally (this is the key step!)
go install .

# Now you can use it from anywhere
k projects
```

### Step 4: Verify Installation
```bash
# Check if k is in your PATH
which k

# Should output something like: /Users/username/go/bin/k
```

### Step 5: Update When You Make Changes
```bash
# After making code changes, just reinstall
go install .

# The command is immediately updated
k projects
```

### Key Points:
- **`go build -o k`** creates a local binary that needs `./` prefix
- **`go install .`** installs to `$GOPATH/bin` (usually `~/go/bin`) which is in your PATH
- **Module name matters** - it determines the binary name (`k` in this case)
- **No manual PATH setup needed** - Go handles it automatically

## Renaming the Command

To rename the command from `k` to something else (e.g., `kimai`):

### Step 1: Update Module Name
```bash
# Edit go.mod file and change:
module k
# to:
module kimai
```

### Step 2: Remove Old Binary and Reinstall
```bash
# Remove the old command
rm /Users/janith/go/bin/k

# Install with new name
go install .
```

### Step 3: Update Documentation
Update all references in README.md from `k` to `kimai`:
- Command examples: `kimai projects` instead of `k projects`
- Installation instructions
- Usage examples

### Result:
- Old command: `k projects` (no longer works)
- New command: `kimai projects` (works from anywhere)

**Note:** The module name in `go.mod` is what controls the final command name - that's the only thing you need to change!

## Installation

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

This will install the `kimai` command to your `$GOPATH/bin` directory (usually `~/go/bin`), which should be in your PATH.

## Updating the Application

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
- Make the changes immediately available as the `kimai` command

**Note:** No need to manually delete the old binary - `go install` will overwrite it automatically.

## Usage

### List Projects
```bash
k projects
```

### List All Tasks
```bash
k ls
```

### List Tasks for Specific Customer
```bash
k 1courier ls
k tripvasco ls
k cloudparallax ls
```

This will display a table with the following columns:
- Customer
- Parent Title  
- Comment

## Configuration

The application uses hardcoded API credentials and headers. To use with your own Kimai instance, modify the headers in the `NewKimaiClient()` function in `main.go`.

## Dependencies

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [go-pretty](https://github.com/jedib0t/go-pretty) - Table formatting

## Development History

This project was developed with organized commits reflecting each development step:

### Commit History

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
