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

	fmt.Println("Initial status:", newJob.Status)

	if err := newJob.Start(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Current status:", newJob.Status)
	fmt.Println("Attempts:", newJob.Attempts)

	if err := newJob.Complete(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Final status:", newJob.Status)

	if err := newJob.Start(); err != nil {
		fmt.Println("Expected error:", err)
	}
	fmt.Println("---------------------------------------")
	fmt.Printf("Job address: %p\n", newJob)

	fmt.Println("First start:", newJob.Start())
	fmt.Printf("Job address: %p\n", newJob)

	fmt.Println("Second start:", newJob.Start())
	fmt.Printf("Job address: %p\n", newJob)

	fmt.Println("Complete:", newJob.Complete())
	fmt.Printf("Job address: %p\n", newJob)

	fmt.Println("Final status:", newJob.Status)
	fmt.Println("Attempts:", newJob.Attempts)
}
