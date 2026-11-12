# Concurrent-Runner

A small Go command-line tool that reads shell commands from `jobs.txt` and runs them concurrently, with a limit on how many run at once and a timeout for each one.

## Files

```
Concurrent-Runner/
├── main.go       # Job runner and CLI
├── main_test.go  # Tests for runjob
└── jobs.txt      # One shell command per line
```

This folder is part of a larger Go workspace (`gorunner/`) that also contains practice files. The `go.mod` used to build this project lives in the parent folder.

## Requirements

- Go 1.21 or newer
- Linux, or WSL2 on Windows. The process-group handling uses `syscall`, which does not work in native Windows, PowerShell, or Git Bash.

## Usage

Put one shell command per line in `jobs.txt`. Blank lines are ignored.

```
echo hello
sleep 2 && echo done
exit 3
sleep 10
```

Run with the defaults (10 concurrent jobs, 5-second timeout):

```
go run .
```

Run with custom settings:

```
go run . -c 5 -t 3
```

| Flag | Default | Meaning                          |
|------|---------|----------------------------------|
| `-c` | 10      | Maximum number of jobs at once   |
| `-t` | 5       | Timeout in seconds for each job  |

Each job prints its result as it finishes:

```
[RAN] COMMAND: sleep 10
       Exit Code: -1 | Duration: 5.001s
----------------------------------------
```

Exit codes:

- `0`: the job succeeded
- A positive number: the command's own exit code, such as `3` for `exit 3`
- `-1`: the job hit its timeout and was killed

## Testing

```
go test -v
```

The tests cover a successful command with output, a timeout, and a non-zero exit code.

To check the concurrency limit, compare two runs with 12 one-second jobs in `jobs.txt`:

```
go run . -c 1     # about 12 seconds
go run . -c 10    # about 2 seconds
```

## How It Works

1. `main` reads the flags and loads `jobs.txt` into a slice.
2. A buffered channel `sem` acts as a semaphore. Each job sends into it before starting and receives from it when done, so at most `-c` jobs run at once.
3. Each job runs in its own goroutine. A `sync.WaitGroup` waits for all of them to finish.
4. `runjob` runs the command with `bash -c` inside a context with a timeout. The job gets its own process group, so the timeout kills `bash` and every child it started.
5. `signal.NotifyContext` cancels the context on Ctrl+C, so running jobs are killed and no new ones start.

## Notes

- Output from different jobs can interleave, because results print as they finish.
- If you interrupt a run, check for leftover processes with `ps aux | grep sleep`. It should show only the `grep` line.

## Learning Note

I built this little command-line tool while learning Go concurrency, goroutines, channels, context, and process management. I also spent time understanding how the different parts of the code work together rather than just getting the program running.

I'm still learning, so if you have any suggestions or ideas for improvement, I'd be happy to hear them and try to implement them
