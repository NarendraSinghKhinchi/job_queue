package repository

import "job_queue/models"

type JobRepository struct {
	jobs map[int]models.Job
}

func NewJobRepository() *JobRepository {
	return &JobRepository{
		jobs: make(map[int]models.Job),
	}
}

func (repo *JobRepository) CreateJob(
	email string,
) models.Job {
	id := len(repo.jobs) + 1
	job := models.Job{
		ID:     id,
		Email:  email,
		Status: "pending",
	}
	repo.jobs[id] = job
	return job
}

func (repo *JobRepository) GetJobByID(
	id int,
) (models.Job, bool) {

	job, exists := repo.jobs[id]
	return job, exists
}

func (repo *JobRepository) UpdateJob(
	job models.Job,
) {
	repo.jobs[job.ID] = job
}
