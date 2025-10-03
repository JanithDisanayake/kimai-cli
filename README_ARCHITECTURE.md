# Kimai Terminal - Architecture Documentation

This document describes the clean architecture implementation of the Kimai Terminal project.

## Project Structure

```
kimai-terminal/
├── cmd/
│   └── kimai/
│       └── main.go              # Main application entry point
├── internal/
│   ├── models/                  # Data models
│   │   ├── project.go          # Project and Team models
│   │   ├── task.go             # Task model
│   │   └── timesheet.go        # TimesheetRecord model
│   ├── client/                  # API client
│   │   └── kimai_client.go     # Kimai API client implementation
│   ├── commands/                # CLI commands
│   │   ├── projects.go         # Projects command
│   │   ├── tasks.go            # Tasks and customer-specific commands
│   │   └── tracking.go         # Time tracking commands
│   ├── display/                 # Display utilities
│   │   └── table.go            # Table formatting functions
│   └── config/                  # Configuration management
│       └── config.go           # Configuration loading and management
├── pkg/                         # Public packages (if any)
├── main.go                      # Legacy main file (to be removed)
├── main_new.go                  # New main file with clean architecture
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── Makefile                     # Build automation
└── README.md                    # Project documentation
```

## Architecture Principles

### 1. Clean Architecture
The project follows clean architecture principles with clear separation of concerns:

- **Models**: Pure data structures with no business logic
- **Client**: Handles all external API communication
- **Commands**: Business logic for each CLI command
- **Display**: Presentation layer for output formatting
- **Config**: Configuration management and environment handling

### 2. Dependency Inversion
- High-level modules (commands) depend on abstractions (interfaces)
- Low-level modules (client, config) implement these abstractions
- Dependencies are injected rather than hard-coded

### 3. Single Responsibility Principle
Each package has a single, well-defined responsibility:
- `models`: Data representation
- `client`: API communication
- `commands`: Business logic
- `display`: Output formatting
- `config`: Configuration management

## Package Details

### Models Package (`internal/models/`)
Contains all data structures used throughout the application:

- **Project**: Represents Kimai projects with all fields
- **Team**: Represents project teams
- **Task**: Represents Kimai tasks
- **TimesheetRecord**: Represents timesheet entries

### Client Package (`internal/client/`)
Handles all communication with the Kimai API:

- **KimaiClient**: Main client struct with HTTP client
- **API Methods**: GetProjects, GetTasks, StartTask, StopTask, etc.
- **Header Management**: Centralized header configuration for different request types
- **Error Handling**: Consistent error handling across all API calls

### Commands Package (`internal/commands/`)
Contains the business logic for each CLI command:

- **ProjectsCommand**: Lists all visible projects
- **LsCommand**: Lists all tasks
- **CustomerLsCommand**: Lists tasks for a specific customer
- **StartCommand**: Starts time tracking for a task
- **StopCommand**: Stops time tracking
- **TodayCommand**: Shows today's timesheet records
- **StatusCommand**: Shows current tracking status

### Display Package (`internal/display/`)
Handles all output formatting:

- **Table Functions**: Format data into pretty tables
- **Consistent Styling**: Uses go-pretty for consistent table formatting
- **Output Management**: Handles different output types

### Config Package (`internal/config/`)
Manages application configuration:

- **Environment Variables**: Loads from .env files
- **Default Values**: Provides sensible defaults
- **Centralized Config**: Single source of truth for all configuration

## Benefits of This Architecture

### 1. Maintainability
- Clear separation of concerns makes code easier to understand and modify
- Each package can be modified independently
- Easy to add new features without affecting existing code

### 2. Testability
- Each package can be unit tested in isolation
- Dependencies can be easily mocked
- Business logic is separated from external dependencies

### 3. Scalability
- Easy to add new commands or API endpoints
- Simple to extend with new features
- Clear patterns for new developers to follow

### 4. Reusability
- Client can be reused in other applications
- Display functions can be used for different output formats
- Models can be shared across different parts of the application

## Migration from Legacy Code

The new architecture maintains full compatibility with the existing CLI interface while providing:

1. **Better Organization**: Code is logically grouped by responsibility
2. **Easier Testing**: Each component can be tested independently
3. **Improved Maintainability**: Changes are isolated to specific packages
4. **Enhanced Readability**: Clear structure makes code easier to understand

## Usage

### Building
```bash
# Build the new architecture
make build

# Or build specific platform
make build-linux
make build-windows
make build-macos
```

### Running
```bash
# Run with new architecture
./k projects
./k ls
./k start 123
./k stop
```

### Development
```bash
# Run tests
make test

# Format code
make fmt

# Install globally
make install
```

## Future Enhancements

This architecture makes it easy to add:

1. **New Commands**: Add new files to the commands package
2. **New API Endpoints**: Extend the client package
3. **New Output Formats**: Add new functions to the display package
4. **Configuration Options**: Extend the config package
5. **Testing**: Add comprehensive unit tests for each package

## Dependencies

- **cobra**: CLI framework
- **go-pretty**: Table formatting
- **goquery**: HTML parsing
- **godotenv**: Environment variable loading

All dependencies are properly managed through Go modules and are clearly separated by their usage in different packages.
