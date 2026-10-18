package main

import (
	"fmt"
	"time"
	"os/exec"
	"context"
)

type result struct{
	command string
	duration time.Duration
	output string
	Exitcode int
}

func main(){
	res1:=runjob("echo 'Task 4 running successfully' && sleep 1",3*time.Second,)
	fmt.Println(
	"------Test Result 1------",
	"\nDuration:", res1.duration,
	"\nOutput:", res1.output,
	"\nExitCode:", res1.Exitcode,
)
	res2 := runjob("sleep 3", 1*time.Second)
	fmt.Printf(
		"--- Test 2 (Timeout) Result ---\nCommand: %s\nOutput: %sExitCode: %d\nDuration: %v\n",
		res2.command,
		res2.output,
		res2.Exitcode,
		res2.duration,
	)
}


func runjob(cmdstr string , timeout time.Duration)result{

	ctx,cancel := context.WithTimeout(context.Background(),timeout)

	defer cancel()

	start:=time.Now()

	cmd:=exec.CommandContext(ctx,"bash","-c",cmdstr)
	op,err:=cmd.CombinedOutput()

	ggs:=time.Since(start)
	exitcode:=0

	if err!=nil {
		if ctx.Err()==context.DeadlineExceeded {
			exitcode=-1
		}else if cmd.ProcessState !=nil {
			exitcode=  cmd.ProcessState.ExitCode()
		}else {
			exitcode = 1
		}
	}
	return result {
	command: cmdstr,
	duration: ggs,
	output: string(op),
	Exitcode: exitcode,
	}
}

