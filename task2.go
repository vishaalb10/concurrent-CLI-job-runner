package main 
import(
	"sync"
	"fmt"
	"time"
)

func main(){
	jobs:=[]string{"taskA","taskB","taskC","taskD"}
	var wg sync.WaitGroup
	start:=time.Now()
	for _,job:=range jobs {
		wg.Add(1)
		go func(s string){
			defer wg.Done()
			fmt.Println("running : ",s)
			time.Sleep(1*time.Second)
			fmt.Println("Finished running  : ",s)
		}(job)
	}
	wg.Wait()
	fmt.Println("All Jobs Are Completed in : ",time.Since(start))
}