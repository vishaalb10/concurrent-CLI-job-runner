package main
import (
	"fmt"
	"time"
	"sync"
)

func main(){
	jobs:=[]string{"Task 1", "Task 2", "Task 3", "Task 4", "Task 5"}
	var wg sync.WaitGroup
	gg:=make(chan struct{},2) //we are allowing gg channel to only hold 2 jobs of struct type only
	start:=time.Now()
	for _,job:=range jobs {
	wg.Add(1)
	gg<-struct{}{} //passing a empty struct , it holds two vale at a time 
	go func(name string){
		defer wg.Done()
		defer func(){<-gg}()//throws the value in to garbage type to allow a diff job to take the place
		fmt.Println("starting : ",name)
		time.Sleep(1*time.Second)
		fmt.Println("completed : ",name)
	}(job)
	} 
	wg.Wait()
	fmt.Printf("\nAll jobs completed in total time: %v\n", time.Since(start))
}