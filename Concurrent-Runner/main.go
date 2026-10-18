package main

import (
	"fmt"
	"time"
	"os"
	"os/exec"
	"sync"
	"context"
	"strings"
	"flag"
	"syscall"
	"bufio"
)

type Result struct{
	Command string
	Output  string
	ExitCode int
	Duration time.Duration
}

func runjob(cmdstr string,timeout time.Duration)Result{
	ctx,cancel:=context.WithTimeout(context.Background(),timeout)
	defer cancel()
	start:=time.Now()
	cmd:=exec.CommandContext(ctx,"bash","-c",cmdstr)

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	// On timeout, kill the entire process group.
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	op,err:=cmd.CombinedOutput()

	duration:=time.Since(start)

		exitcode:=0

		if err!=nil {
			if ctx.Err()==context.DeadlineExceeded{
				exitcode=-1
			}else if cmd.ProcessState!=nil{
					exitcode=cmd.ProcessState.ExitCode()	
			}else{
				exitcode= 1
			}

		}

		return Result{
			Command: cmdstr,
			Output: string(op),
			ExitCode: exitcode,
			Duration: duration,
		}
}

func main (){

	concurrencyLimit:=flag.Int("c",10,"Maximum concurency jobs at a time ")
	timeoutSeconds:=flag.Int("t",5,"Timeout in seconds for each job ")
	flag.Parse()

	if *concurrencyLimit<1 {
		fmt.Println("Concurrency Must be At Least 1")
		return 
	}
	if *timeoutSeconds<1 {
		fmt.Println("TimeOut Must at Least be 1")
		return 
	}

	timeoutDuration:=time.Duration(*timeoutSeconds)*time.Second

	file,err:=os.Open("jobs.txt")
	if err!=nil {
		fmt.Println("AN ERROR OCCURED WHILE OPNING THE FILE : ",err)
		return
	}
	defer file.Close()

	jobs:=make([]string,0)
	
	scanner:=bufio.NewScanner(file)
	for scanner.Scan() {
		line:=strings.TrimSpace(scanner.Text())

		if line!=""{
			jobs=append(jobs,line)
		}
	}
	if err:=scanner.Err();err!=nil{
		fmt.Println("There Was a Error Reading The File :  ",err)
		return
	}

	if len(jobs) == 0 {
		fmt.Println("No jobs found in jobs.txt!")
		return
	}
	fmt.Printf("Loaded %d Jobs \nConcurrency: %d | TimeOut: %v\n\n",len(jobs),*concurrencyLimit,timeoutDuration)
	var wg sync.WaitGroup

	sem:=make(chan struct{},*concurrencyLimit)// The channel holds one empty ticket for each running job.
	startTotal:=time.Now()
	
	for _,jobcmd:=range jobs {
		wg.Add(1)
		sem<-struct{}{}// Wait until a worker slot is available.
		go func(cmdToRun string){
			defer wg.Done()
			// Free this worker slot when the job finishes.
			defer func(){<-sem}()

			result:= runjob(cmdToRun,timeoutDuration)
			
			fmt.Printf("[RAN] COMMAND: %s\n",result.Command)
			fmt.Printf(
				"       Exit Code: %d | Duration: %v\n",
				result.ExitCode,
				result.Duration,
			)

			if result.Output!="" {
				fmt.Printf("       Output:\n%s\n", result.Output)
				
			}
			fmt.Println("----------------------------------------")

		}(jobcmd)

	}
	wg.Wait()
	fmt.Printf(
		"\nAll %d jobs completed in total time: %v\n",
		len(jobs),
		time.Since(startTotal),
	)

}