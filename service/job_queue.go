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
		jobs: make(chan models.Job, 100),
	}
}

func (q *JobQueue) Enqueue(job models.Job) {
	q.jobs <- job
}

func (q *JobQueue) StartWorker(workerID int) {

	for job := range q.jobs {

		job.Status = "processing"
		q.repo.UpdateJob(job)

		fmt.Printf(
			"Worker %d processing job %d\n",
			workerID,
			job.ID,
		)

		err := SendEmail(job.Email)

		if err != nil {
			job.Status = "failed"

			fmt.Printf(
				"Worker %d failed job %d\n",
				workerID,
				job.ID,
			)
		} else {
			job.Status = "completed"

			fmt.Printf(
				"Worker %d completed job %d\n",
				workerID,
				job.ID,
			)
		}

		q.repo.UpdateJob(job)
	}
}
