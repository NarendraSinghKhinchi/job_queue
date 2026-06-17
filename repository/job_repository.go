package repository

import (
	"job_queue/models"
	"sync"
)

type JobRepository struct {
	jobs   map[int]models.Job
	nextID int
	mu     sync.RWMutex
}

func NewJobRepository() *JobRepository {
	return &JobRepository{
		jobs:   make(map[int]models.Job),
		nextID: 1,
	}
}

func (repo *JobRepository) CreateJob(email string) models.Job {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	job := models.Job{
		ID:         repo.nextID,
		Email:      email,
		Status:     "pending",
		RetryCount: 0,
	}

	repo.jobs[job.ID] = job
	repo.nextID++

	return job
}

func (repo *JobRepository) GetJobByID(id int) (models.Job, bool) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	job, exists := repo.jobs[id]
	return job, exists
}

func (repo *JobRepository) UpdateJob(job models.Job) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	repo.jobs[job.ID] = job
}

func (repo *JobRepository) GetJobsByStatus(status string) []models.Job {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	jobs := make([]models.Job, 0)

	for _, job := range repo.jobs {
		if job.Status == status {
			jobs = append(jobs, job)
		}
	}

	return jobs
}
