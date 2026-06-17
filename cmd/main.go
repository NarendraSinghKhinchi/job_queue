package main

import (
	"fmt"
	"job_queue/repository"
	"job_queue/service"
	"time"
)

func main() {

	repo := repository.NewJobRepository()

	queue := service.NewJobQueue(repo)

	go queue.StartWorker(1)
	go queue.StartWorker(2)
	go queue.StartWorker(3)

	for i := 1; i <= 10; i++ {

		job := repo.CreateJob(
			fmt.Sprintf("user%d@example.com", i),
		)

		queue.Enqueue(job)
	}

	time.Sleep(20 * time.Second)

	fmt.Println("Final Job States")

	for _, status := range []string{
		"pending",
		"processing",
		"completed",
		"failed",
	} {

		jobs := repo.GetJobsByStatus(status)

		fmt.Printf(
			"%s: %d jobs\n",
			status,
			len(jobs),
		)
	}
}
