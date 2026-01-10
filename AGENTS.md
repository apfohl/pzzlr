# AGENTS.md

Agent guide for working in the **pzzlr** codebase - a programming puzzle solving suite with a TUI interface.

## Project Overview

**pzzlr** is a Go-based terminal UI application for solving programming puzzles from:

- Advent of Code (2023, 2024, 2025)
- Everybody Codes (2025)
- FlipFlop Codes (2025)

The project uses:

- Go 1.25.5
- Bubble Tea TUI framework (charmbracelet/bubbletea, bubbles, lipgloss)
- File watching with fsnotify
- Embedded file system for puzzle inputs

## Architecture

### Main Application (`main.go`)

- TUI application with three views: project list → task list → task running
- Uses Bubble Tea Model-View-Update pattern
- File watcher that auto-rebuilds tasks on `.go` file changes
- Displays solutions and execution timings in side panels
- Keyboard navigation: `↑/k`, `↓/j` (navigate), `enter` (select), `esc` (back), `q`/`ctrl+c` (quit)

### Project Structure

```
pzzlr/
├── main.go                    # TUI application entry point
├── library/                   # Shared utilities
│   ├── files/files.go        # Iterator-based file reading
│   ├── ipc/ipc.go            # Task output IPC structures
│   ├── seq/iter.go           # Generic sequence utilities
│   ├── structures/queue.go   # Generic queue implementation
│   └── task/                 # Task execution framework
│       ├── part.go           # Part type definitions
│       └── run.go            # Task runner with timing
├── advent-of-code-YYYY/
│   ├── inputs/               # Embedded puzzle inputs
│   │   ├── inputs.go         # embed.FS declaration
│   │   └── *.txt             # Input files
│   └── dayXX/main.go         # Individual puzzle solutions
├── everybody-codes-YYYY/
│   └── questXX/main.go
└── flipflop-codes-YYYY/
    └── puzzleXX/main.go
```

**Important**: The `library` directory and `inputs` directories are excluded from the TUI project list (see
`getSubDirectories()` in `main.go:164-178`).

## Commands

### Build and Run

```bash
# Build the main TUI application
go build -o pzzlr

# Run the TUI
./pzzlr
# Or directly:
go run main.go

# Run a specific puzzle solution directly
cd advent-of-code-2025/day01
go run main.go
```

### Dependencies

```bash
# Install/update dependencies
go mod download

# Tidy dependencies
go mod tidy
```

### Testing

No test suite currently exists in the codebase.

### Linting

No explicit linter configuration exists. The LSP shows some hints:

- Prefers `fmt.Fprintf` over `WriteString(fmt.Sprintf(...))`
- Suggests using `range` over int for simple loops (Go 1.22+)
- Suggests `SplitSeq` over `strings.Split` for efficiency

## Code Patterns and Conventions

### Puzzle Solution Structure

Every puzzle follows this exact pattern:

```go
package main

import (
	"fmt"
	"github.com/apfohl/pzzlr/<project>/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	// Read input
	for _, line := range files.Lines(inputs.Inputs, "day01.txt") {
		// Process line
	}
	
	// Return result as string
	return fmt.Sprintf("%d", result)
}

func solvePart2() string {
	// Similar structure
	return fmt.Sprintf("%d", result)
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
		// Optional: solvePart3, etc.
	}))
}
```

**Critical requirements**:

1. Package must be `main` with a `main()` function
2. Each part must be a `func() string` (no parameters, returns string)
3. Must call `task.Run([]task.Part{...})` in main
4. Must output the JSON result to stdout via `fmt.Println`
5. Input files must be in the `inputs/` directory at the project level
6. Each project has its own `inputs/inputs.go` with `//go:embed *.txt` directive

### Library Usage

#### Reading Input Files

```go
import (
	"github.com/apfohl/pzzlr/<project>/inputs"
	"github.com/apfohl/pzzlr/library/files"
)

// Iterate over lines (returns iter.Seq2[int, string])
for lineNum, line := range files.Lines(inputs.Inputs, "filename.txt") {
	// lineNum is 1-indexed
	// line is the string content
}

// Get first line
firstLine := seq.First(files.Lines(inputs.Inputs, "filename.txt"))
```

#### Sequence Utilities

```go
import "github.com/apfohl/pzzlr/library/seq"

// Map over a sequence
mapped := seq.Map(
	files.Lines(inputs.Inputs, "file.txt"),
	func(idx int, line string) (direction, int) {
		// Transform each element
		return parseLine(idx, line)
	},
)

// Split strings (returns iter.Seq[string])
for part := range seq.Split("a,b,c", ',') {
	// Process part
}

// Get first element from Seq2
first := seq.First(someSeq2)
```

#### Data Structures

```go
import "github.com/apfohl/pzzlr/library/structures"

// Generic queue
q := structures.NewQueue[int]()
q.Push(42)
length := q.Length()
value := q.Pop()
```

### Task Output Protocol

The TUI expects JSON output on stdout with this exact structure:

```json
{
  "parts": [
    {
      "name": "Part 1",
      "solution": "12345",
      "duration": 1523
    }
  ]
}
```

- `duration` is in **microseconds**
- The `library/task/run.go` handles this automatically
- Solutions must be strings (use `fmt.Sprintf` to format numbers)

### File Watching Behavior

The TUI watches puzzle directories for `.go` file changes and automatically reruns tasks:

- Only watches for `fsnotify.Write` and `fsnotify.Create` events
- Only reacts to `.go` file extensions
- Has a 100ms debounce to avoid multiple rapid rebuilds
- Displays a spinner while running the task

## Naming Conventions

- **Packages**: All puzzle solutions use `package main`
- **Functions**: Puzzle solutions named `solvePart1`, `solvePart2`, etc.
- **Variables**: Standard Go camelCase
- **Constants**: camelCase for most, UPPER_CASE not commonly used
- **Types**: PascalCase (e.g., `TaskOutput`, `PartResult`)

## Input File Management

### Adding New Puzzle Inputs

1. Place input file in the appropriate `inputs/` directory:
    - `advent-of-code-YYYY/inputs/dayXX.txt`
    - `everybody-codes-YYYY/inputs/everybody_codes_e2025_qXX_pY.txt`
    - `flipflop-codes-YYYY/inputs/puzzleXX.txt`

2. The `inputs.go` in each project uses `//go:embed *.txt` to embed all `.txt` files

3. Reference in code:

```go
import "github.com/apfohl/pzzlr/<project>/inputs"
files.Lines(inputs.Inputs, "dayXX.txt")
```

**Note**: Input files follow different naming conventions:

- **Advent of Code**: `day01.txt`, `day02.txt`, etc.
- **Everybody Codes**: `everybody_codes_e2025_q01_p1.txt` (quest + part)
- **FlipFlop Codes**: `puzzle01.txt`, `demo.txt`

## Creating New Puzzles

### Step-by-Step

1. **Create directory structure**:

```bash
mkdir -p <project>/dayXX
# or questXX, puzzleXX depending on project
```

2. **Create main.go** with the standard structure (see "Puzzle Solution Structure" above)

3. **Add input file** to `<project>/inputs/dayXX.txt`

4. **Test directly**:

```bash
cd <project>/dayXX
go run main.go
```

5. **Run in TUI**: Launch `./pzzlr` and select the project and task

### Example: New Advent of Code Day

```bash
# 1. Create directory
mkdir -p advent-of-code-2025/day13

# 2. Add input
touch advent-of-code-2025/inputs/day13.txt
# (add actual input content)

# 3. Create solution
cat > advent-of-code-2025/day13/main.go << 'EOF'
package main

import (
	"fmt"
	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/task"
)

func solvePart1() string {
	for _, line := range files.Lines(inputs.Inputs, "day13.txt") {
		// TODO: Implement
	}
	return "0"
}

func solvePart2() string {
	return "0"
}

func main() {
	fmt.Println(task.Run([]task.Part{
		solvePart1,
		solvePart2,
	}))
}
EOF

# 4. Test
cd advent-of-code-2025/day13
go run main.go
```

## Important Gotchas

### 1. **Directory Filtering in TUI**

The main TUI excludes `library` and `inputs` directories from the project list. If you add new shared directories,
they'll show up as projects unless you update `getSubDirectories()` in `main.go:172`.

### 2. **Embedded File System**

Input files are embedded at compile time. If you add new `.txt` files to an `inputs/` directory, you don't need to
update `inputs.go` (the `//go:embed *.txt` directive catches them), but you must rebuild the puzzle solution for it to
see the new files.

### 3. **stdout is for JSON Only**

Puzzle solutions must only output the JSON result to stdout. Use `log.Printf()` for debugging (it goes to stderr), not
`fmt.Println()`. The TUI parses stdout as JSON.

### 4. **Iterator Pattern**

The codebase heavily uses Go 1.23+ iterators (`iter.Seq`, `iter.Seq2`). When working with `files.Lines()` or
`seq.Map()`, remember these return iterators, not slices.

To collect into a slice:

```go
var lines []string
for _, line := range files.Lines(inputs.Inputs, "file.txt") {
	lines = append(lines, line)
}
```

### 5. **Task Execution Timing**

The task runner measures execution time in **microseconds** and includes:

- The actual solution computation
- Any file I/O
- JSON marshaling overhead is **excluded** (happens after timing)

Times are displayed in the TUI as milliseconds (divided by 1000.0).

### 6. **File Watching Only Tracks Current Task**

When you navigate back from a running task, the watcher is closed. Navigating to a different task sets up a new watcher
for that directory. There's no global watching of all puzzle directories.

### 7. **Project Naming Convention**

Projects follow the pattern `<event>-<year>`:

- `advent-of-code-2025`
- `everybody-codes-2025`
- `flipflop-codes-2025`

This is hardcoded in import paths. Don't use underscores or different separators.

### 8. **No Tests = Manual Verification**

There's no automated testing. You must verify solutions manually against expected outputs. Consider adding example
inputs to test with before running on full inputs.

## Common Tasks

### Adding a New Library Utility

```bash
# 1. Create new file in library/
mkdir -p library/myutil
cat > library/myutil/myutil.go << 'EOF'
package myutil

func MyFunc() {
	// Implementation
}
EOF

# 2. Use in puzzle solutions
import "github.com/apfohl/pzzlr/library/myutil"
```

### Debugging a Puzzle Solution

```go
import "log"

func solvePart1() string {
	for _, line := range files.Lines(inputs.Inputs, "file.txt") {
		log.Printf("Processing: %s", line) // Goes to stderr
	}
	return fmt.Sprintf("%d", result)
}
```

Run directly to see logs:

```bash
cd <project>/<task>
go run main.go 2>&1 | head
```

Or view build output in the TUI (stderr shows in the main panel).

### Measuring Performance

The TUI automatically shows timing for each part. To see more granular timing:

```go
import "time"
import "log"

func solvePart1() string {
	start := time.Now()
	// ... computation ...
	log.Printf("Step 1 took: %v", time.Since(start))
	
	start = time.Now()
	// ... more computation ...
	log.Printf("Step 2 took: %v", time.Since(start))
	
	return result
}
```

## Module and Dependencies

- **Module**: `github.com/apfohl/pzzlr`
- **Go version**: 1.25.5 (requires 1.23+ for iterator support)
- **Key dependencies**:
    - `github.com/charmbracelet/bubbletea` - TUI framework
    - `github.com/charmbracelet/bubbles` - TUI components
    - `github.com/charmbracelet/lipgloss` - Terminal styling
    - `github.com/fsnotify/fsnotify` - File watching

No external dependencies for puzzle solving (standard library only).

## Git Workflow

The `.gitignore` excludes:

- Compiled binary: `pzzlr`
- Standard Go build artifacts: `*.exe`, `*.so`, `*.dylib`
- Test artifacts: `*.test`, `*.out`, coverage files

**No pre-commit hooks or CI/CD** are configured.

## Code Style

- **Formatting**: Use `gofmt` (standard Go formatting)
- **Error handling**: Most puzzle code uses simple error ignoring (`_`) since puzzle inputs are trusted. For library
  code, prefer proper error handling with `log.Printf()`.
- **Comments**: Minimal. Code should be self-documenting. Add comments for non-obvious algorithms.
- **Line length**: No hard limit, but keep reasonable (<120 chars)
- **Imports**: Group standard library, then external, then local (gofmt handles this)

## Key Code References

- **TUI state management**: `main.go:44-62` (model struct)
- **Task execution**: `main.go:333-384` (runTask function)
- **File watching**: `main.go:386-447` (watchTaskDir function)
- **Task runner implementation**: `library/task/run.go:12-37`
- **File reading iterator**: `library/files/files.go:10-36`
- **Sequence utilities**: `library/seq/iter.go`
- **IPC protocol**: `library/ipc/ipc.go:3-11`

## Future Considerations

- No test framework exists - consider adding if the library grows
- No benchmarking framework - timing is done via the task runner
- No CI/CD - manual testing only
- Input validation is minimal - puzzle inputs are trusted
- Error handling in puzzle solutions is often omitted for brevity
