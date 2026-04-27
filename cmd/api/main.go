package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"github.com/vyom1225/disque/internal/models"
	"time"
	"sync"
	"sync/atomic"
	"errors"
	"math/rand"
	"strings"
)

type CreateJobRequest struct {
	Payload string `json:"payload"`
}

var (
	jobQueue = make(chan *models.Job , 100)
	jobCounter int32 = 0
	jobStore = make(map[string]*models.Job)
	jobStoreMu sync.RWMutex
)

func nextJobID() string{
	id := atomic.AddInt32(&jobCounter, 1)
	return fmt.Sprintf("job-%d" , id)
}

func simulateFailure() error {
	if rand.Intn(2) == 0 {
		return errors.New("randome failure")
	}
	return nil
}

func worker (workerID int , jobs <- chan *models.Job){

	for job := range jobs{

		//marking Running
		jobStoreMu.Lock()
		job.Status = models.Running
		job.UpdatedAt = time.Now()
		jobStoreMu.Unlock()

		fmt.Println("Picked job" , job.ID , "by" , workerID)
		fmt.Println("Processing Payload" , job.Payload)


		//simulating work
		time.Sleep(5 * time.Second)

		err := simulateFailure()

		if err != nil {
			jobStoreMu.Lock()
			job.LastError = err.Error()
			job.Retries++;
			job.UpdatedAt = time.Now()

			if job.Retries < job.MaxRetries {

				job.Status = models.Queued
				jobStoreMu.Unlock()

				fmt.Println("Retrying job" , job.ID , "retry" , job.Retries)
				jobQueue <- job
				
			}else{

				job.Status = models.Failed
				jobStoreMu.Unlock()
				fmt.Println("Job permanently failed :" , job.ID)
			}
			continue;

		}

		// marking Success
		jobStoreMu.Lock()
		job.Status = models.Success
		job.UpdatedAt = time.Now()
		job.LastError = ""
		jobStoreMu.Unlock()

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

	now := time.Now()

	job := &models.Job{
		ID : nextJobID(),
		Payload : req.Payload,
		Status : models.Queued,
		Retries : 0,
		MaxRetries : 2,
		CreatedAt : now,
		UpdatedAt : now,
	}

	jobStoreMu.Lock()
	jobStore[job.ID] = job
	jobStoreMu.Unlock()


	jobQueue <- job

	fmt.Println("Queued Job :" , job.ID)

	w.WriteHeader(http.StatusCreated) // we can also status code 201 for creating the new resource
	fmt.Fprintln(w , "Job Received")



}

func getJobHandler(w http.ResponseWriter , r *http.Request){
	
	if r.Method != http.MethodGet {
		http.Error(w , "Invalid Method" , http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path , "/")

	if len(parts) != 3 || parts[1] != "jobs" || parts[2] == "" {
		http.Error(w , "Invalid Path. Use /jobs/{id}" , http.StatusBadRequest)
		return
	}

	requestedJobID := parts[2]
	jobID := fmt.Sprintf("job-%s" , requestedJobID)

	jobStoreMu.RLock()
	job, ok := jobStore[jobID]
	jobStoreMu.RUnlock()
    
	if !ok {
		http.Error(w , "Job not found" , http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type" , "application/json")
	_ = json.NewEncoder(w).Encode(job)
	
}

func main(){

	http.HandleFunc("/jobs" , createJobHandler)
	http.HandleFunc("/jobs/" , getJobHandler)

	for i := 0 ;i < 3 ;i++ {
		go worker(i , jobQueue)
	}

	err := http.ListenAndServe(":8000" , nil)

	if err != nil {
		fmt.Println("Server goes brrrrr")
	}

}