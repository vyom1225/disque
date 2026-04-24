package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"github.com/vyom1225/disque/internal/models"
	"time"
	"sync/atomic"
)

type CreateJobRequest struct {
	Payload string `json:"payload"`
}

var (
	jobQueue = make(chan models.Job , 100)
	jobCounter int32 = 0
)

func nextJobID() string{
	id := atomic.AddInt32(&jobCounter, 1)
	return fmt.Sprintf("job-%d" , id)
}

func worker (workerID int , jobs <- chan models.Job){

	for job := range jobs{

		fmt.Println("Picked job" , job.ID , "by" , worker.ID)
		fmt.Println("Processing Payload" , job.Payload)

		time.Sleep(60 * time.Second)

		fmt.Println("Completed job :" , job.ID)

	}
}



func createJobHandler(w http.ResponseWriter , r *http.Request){

	if r.Method != http.MethodPost {
		http.Error(w , "Invalid Method" , http.StatusMethodNotAllowed)
		return
	}

	var req CreateJobRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w , "Invalid Json" , http.StatusBadRequest)
		return
	}


	job := models.Job{
		ID : nextJobID(),
		Payload : req.Payload,
		Status : models.Pending,
		Retries : 0,
		MaxRetries : 0,
		CreatedAt : time.Now(),
	}

	jobQueue <- job

	fmt.Println("Queued Job :" , job.ID)

	w.WriteHeader(http.StatusCreated) // we can also status code 201 for creating the new resource
	fmt.Fprintln(w , "Job Received")



}

func main(){

	http.HandleFunc("/jobs" , createJobHandler)

	for i := 0 ;i < 3 ;i++ {
		go worker(i , jobQueue)
	}

	err := http.ListenAndServe(":8000" , nil)

	if err != nil {
		fmt.Println("Server goes brrrrr")
	}

}