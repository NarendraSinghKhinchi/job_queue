Project: Async Email Job Queue

Imagine you're building the backend for:

a SaaS product
an e-commerce site
a social network

When a user signs up, you don't want:

User Signup
   ↓
Send Email (3 seconds)
   ↓
Response

because the user waits.

Instead:

User Signup
   ↓
Create Job
   ↓
Return Response Immediately

Background Worker
   ↓
Send Email

This is how real systems work.

V1 Requirements
Create a Job
POST /jobs

Request:

{
  "email": "test@example.com"
}

Response:

{
  "id": 1,
  "status": "pending"
}
Get Job Status
GET /jobs?id=1

Response:

{
  "id": 1,
  "email": "test@example.com",
  "status": "completed"
}
Worker Pool

When a job is created:

Create Job
   ↓
Push Into Queue

Background workers are always running:

Worker 1
Worker 2
Worker 3

and they consume jobs.

Fake Email Sending

Instead of SMTP:

time.Sleep(3 * time.Second)
fmt.Printf("Email sent to %s\n", email)

This simulates real work.

Architecture
cmd/
    main.go

models/
    job.go

repository/
    job_repository.go

service/
    job_queue.go

handlers/
    job_handler.go

Notice something:

Handler
 ↓
Service
 ↓
Repository

This is your first layered application.

Job Model

Create:

type Job struct {
	ID     int    `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

Status can be:

pending
processing
completed
Repository

Very similar to your TaskRepository.

Need:

CreateJob(email string) Job

GetJobByID(id int) (Job, bool)

UpdateJob(job Job)

Use:

map[int]Job

for storage.

New Concept You'll Learn

The queue itself:

jobs chan Job

This is where Go starts becoming interesting.

Workers will do:

for job := range jobs {
    // process job
}

You've already seen all the individual pieces needed for this.

Now you'll see them working together.

Your First Task

Create only:

models/job.go

with:

type Job struct {
	ID     int
	Email  string
	Status string
}

and then build:

repository/job_repository.go

containing:

type JobRepository struct {
	jobs map[int]models.Job
}

and implement:

CreateJob
GetJobByID
UpdateJob

Don't write the queue yet.

Once you've done that, show me the code and we'll build the worker pool. That's where the fun begins and where you'll see channels solving a real problem rather than toy examples.