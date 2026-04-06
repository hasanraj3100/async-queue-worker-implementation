package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/hibiken/asynq"
)

const redisAddr = "127.0.0.1:7000"

type EmailDeliveryPayload struct {
	RecipientEmail string `json:"recipient_email"`
	Subject        string `json:"subject"`
	Body           string `json:"body"`
}

func main() {
	srv := asynq.NewServer(asynq.RedisClientOpt{
		Addr: redisAddr,
	},
		asynq.Config{
			Concurrency: 10,
		},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc("email:welcome", sendWelcomeEmail)
	mux.HandleFunc("email:password_reset", sendPasswordResetEmail)

	if err := srv.Run(mux); err != nil {
		log.Fatalf("could not run server: %v", err)
	}
}

func sendWelcomeEmail(ctx context.Context, t *asynq.Task) error {
	var p EmailDeliveryPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		log.Printf("could not unmarshal payload: %v", err)
		return err
	}
	log.Printf("Sending welcome email to %s with subject %q", p.RecipientEmail, p.Subject)
	return nil
}

func sendPasswordResetEmail(ctx context.Context, t *asynq.Task) error {
	var p EmailDeliveryPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		log.Printf("could not unmarshal payload: %v", err)
		return err
	}
	log.Printf("Sending password reset email to %s with subject %q", p.RecipientEmail, p.Subject)
	return nil
}
