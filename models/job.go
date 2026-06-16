package models

type Job struct {
	ID     int    `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}
