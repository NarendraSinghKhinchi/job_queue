package service

import (
	"fmt"
	"job_queue/models"
	"job_queue/repository"
)

type JobQueue struct {
	repo *repository.JobRepository
	jobs chan models.Job
}

func NewJobQueue(repo *repository.JobRepository) *JobQueue {
	return &JobQueue{
		repo: repo,
		jobs: make(chan models.Job),
	}
}

func (q *JobQueue) Enqueue(job models.Job) {
	q.jobs <- job
}

func (q *JobQueue) StartWorker() {

	for job := range q.jobs {
		job.Status = "processing"
		q.repo.UpdateJob(job)

		fmt.Printf("Processing job %d\n", job.ID)

		job.Status = "completed"
		q.repo.UpdateJob(job)

		fmt.Printf("Completed job %d\n", job.ID)
	}

}
