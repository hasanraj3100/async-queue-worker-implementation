package main

import (
	"asyncApp/tasks"
	"log"
	"time"

	"github.com/hibiken/asynq"
)

const redisAddr = "127.0.0.1:7000"

func main() {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	defer client.Close()

	welcomeEmail, err := tasks.NewWelcomeEmailTask("raj@example.com", "Welcome to our platform", "Hi raj, welcome")
	if err != nil {
		log.Fatalf("could not create welcome email task: %v", err)
	}

	passwordResetEmail, err := tasks.NewPasswordResetEmailTask("user@example.com", "Password Reset Request", "Click the link to reset your password")
	if err != nil {
		log.Fatalf("could not create password reset email task: %v", err)
	}

	info, err := client.Enqueue(welcomeEmail, asynq.ProcessIn(30*time.Second))
	if err != nil {
		log.Fatalf("could not enqueue welcome email task: %v", err)
	}
	log.Printf("enqueued welcome email task: id=%s queue=%s", info.ID, info.Queue)

	info, err = client.Enqueue(passwordResetEmail)
	if err != nil {
		log.Fatalf("could not enqueue password reset email task: %v", err)
	}
	log.Printf("enqueued password reset email task: id=%s queue=%s", info.ID, info.Queue)
}
