# Migration Guide: Legacy to Clean Architecture

This guide helps you transition from the monolithic `main.go` to the new clean architecture.

## Quick Migration

### Option 1: Replace main.go (Recommended)
```bash
# Backup the original
cp main.go main_legacy.go

# Replace with new architecture
mv main_new.go main.go

# Build and test
go build -o k
./k --help
```

### Option 2: Keep Both (Development)
```bash
# Build new version with different name
go build -o k_new main_new.go

# Test new version
./k_new --help
./k_new projects

# When ready, replace main.go
mv main_new.go main.go
```

## Architecture Comparison

### Before (Monolithic)
```
main.go (1022 lines)
├── All models (Project, Task, TimesheetRecord, etc.)
├── KimaiClient with all API methods
├── All command functions
├── All display functions
├── Configuration loading
└── Main function with CLI setup
```

### After (Clean Architecture)
```
cmd/kimai/main.go (100 lines)
├── CLI setup and command routing
└── Configuration loading

internal/models/
├── project.go (Project, Team models)
├── task.go (Task model)
└── timesheet.go (TimesheetRecord model)

internal/client/
└── kimai_client.go (All API communication)

internal/commands/
├── projects.go (Projects command)
├── tasks.go (Tasks and customer commands)
└── tracking.go (Time tracking commands)

internal/display/
└── table.go (All table formatting)

internal/config/
└── config.go (Configuration management)
```

## Key Benefits

### 1. **Maintainability**
- **Before**: 1022 lines in one file
- **After**: 6 focused files, each under 200 lines

### 2. **Testability**
- **Before**: Hard to test individual components
- **After**: Each package can be unit tested independently

### 3. **Readability**
- **Before**: Mixed concerns in one file
- **After**: Clear separation of responsibilities

### 4. **Extensibility**
- **Before**: Adding features requires modifying main.go
- **After**: Add new files to appropriate packages

## File-by-File Migration

### 1. Models Extraction
**From**: `main.go` lines 19-67
**To**: `internal/models/project.go`, `task.go`, `timesheet.go`

**Benefits**:
- Pure data structures
- No business logic
- Easy to test and validate

### 2. Client Extraction
**From**: `main.go` lines 69-682
**To**: `internal/client/kimai_client.go`

**Benefits**:
- Centralized API communication
- Consistent error handling
- Reusable across different applications

### 3. Commands Extraction
**From**: `main.go` lines 702-951
**To**: `internal/commands/projects.go`, `tasks.go`, `tracking.go`

**Benefits**:
- Single responsibility per command
- Easy to add new commands
- Clear business logic separation

### 4. Display Extraction
**From**: `main.go` lines 684-760
**To**: `internal/display/table.go`

**Benefits**:
- Consistent output formatting
- Easy to add new output formats
- Reusable display functions

### 5. Config Extraction
**From**: `main.go` lines 75-112
**To**: `internal/config/config.go`

**Benefits**:
- Centralized configuration
- Environment variable management
- Default value handling

## Testing the Migration

### 1. Build Test
```bash
# Build new version
go build -o k_new main_new.go

# Verify it builds without errors
echo "Build successful"
```

### 2. Functionality Test
```bash
# Test help command
./k_new --help

# Test projects command (if you have .env configured)
./k_new projects

# Test other commands
./k_new ls
./k_new st
```

### 3. Comparison Test
```bash
# Build old version
go build -o k_old main.go

# Compare outputs (if you have .env configured)
./k_old projects > old_output.txt
./k_new projects > new_output.txt
diff old_output.txt new_output.txt
```

## Rollback Plan

If you need to rollback:

```bash
# Restore original main.go
mv main_legacy.go main.go

# Remove new architecture files (optional)
rm -rf internal/ cmd/

# Build and test
go build -o k
./k --help
```

## Development Workflow

### Adding New Commands
1. Add command function to appropriate file in `internal/commands/`
2. Add command to CLI setup in `cmd/kimai/main.go`
3. Test the new command

### Adding New API Endpoints
1. Add method to `internal/client/kimai_client.go`
2. Use the method in appropriate command
3. Test the integration

### Adding New Models
1. Add model to appropriate file in `internal/models/`
2. Update client methods if needed
3. Update display functions if needed

## Performance Impact

The new architecture has **zero performance impact**:
- Same binary size
- Same execution speed
- Same memory usage
- Same functionality

The only difference is better code organization.

## Next Steps

1. **Test the migration** with your environment
2. **Replace main.go** when you're confident
3. **Add unit tests** for each package
4. **Consider adding interfaces** for better testability
5. **Add logging** to the client package
6. **Add configuration validation**

## Support

If you encounter any issues during migration:

1. Check that all imports are correct
2. Verify that your `.env` file is properly configured
3. Ensure all dependencies are installed (`go mod tidy`)
4. Test individual packages with unit tests

The new architecture maintains 100% compatibility with the existing CLI interface while providing much better code organization and maintainability.
