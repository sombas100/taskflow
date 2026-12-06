package main

import (
	"fmt"
	"log"

	"taskflow/internal/job"
)

func main() {
	newJob, err := job.NewJob(
		"job-001",
		"send_email",
		[]byte(`{"to":"user@example.com"}`),
		3,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Job ID: %s\n", newJob.ID)
	fmt.Printf("Job Type: %s\n", newJob.Type)
	fmt.Printf("Job Status: %s\n", newJob.Status)
	fmt.Printf("Attempts: %d\n", newJob.Attempts)
	fmt.Printf("Max Attempts: %d\n", newJob.MaxAttempts)
	fmt.Printf("Payload: %s\n", newJob.Payload)
	fmt.Printf("Created At: %s\n", newJob.CreatedAt)
}
