# task-cli

A lightweight command-line interface (CLI) task tracker written in Go for managing tasks and tracking their progress directly from the terminal.

## Project page URL

https://roadmap.sh/projects/task-tracker

## Prerequisites

- [Go](https://go.dev/dl/) 1.21 or higher
- Linux / macOS terminal

## Installation

1. **Clone the repository:**
   ```bash
   git clone [https://github.com/ookioy/task-cli.git](https://github.com/ookioy/task-cli.git)
   cd task-cli
   ```

2. **Build the binary:**
   ```bash
   go build -o task-cli ./cmd/task-cli
   ```

3. **Move the binary to `/usr/local/bin/`** so you can run `task-cli` globally without `./`:
   ```bash
   sudo mv task-cli /usr/local/bin/
   ```

## Usage

```bash
# Add a new task
task-cli add "Buy groceries"

# Update an existing task
task-cli update 1 "Buy groceries and cook dinner"

# Delete a task
task-cli delete 1

# Mark a task as in progress or done
task-cli mark-in-progress 1
task-cli mark-done 1

# List all tasks
task-cli list

# Filter tasks by status
task-cli list done
task-cli list todo
task-cli list in-progress
```