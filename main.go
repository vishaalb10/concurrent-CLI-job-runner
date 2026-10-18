package main

import (
	"fmt"
	"os/exec"
	"time"
)

func main() {
	// `&&` runs the next step only if the previous one succeeds.
	cmdstr := "echo 'Starting the task' && sleep 2 && echo 'Done'"

	start := time.Now()

	// Run cmdstr through Bash so shell features such as && and sleep work.
	cmd := exec.Command("bash", "-c", cmdstr)
	op, err := cmd.CombinedOutput()

	duration := time.Since(start)
	errcode := 0

	if err != nil {
		// ProcessState is set when the process started and contains its final exit code.
		if cmd.ProcessState != nil {
			errcode = cmd.ProcessState.ExitCode()
		} else {
			// The executable could not start, so no exit code exists.
			fmt.Println("Failed to run the command:", err)
			return
		}
	}

	fmt.Println("OUTPUT:", string(op))
	fmt.Println("Duration Took:", duration)
	fmt.Println("Error code:", errcode)
}