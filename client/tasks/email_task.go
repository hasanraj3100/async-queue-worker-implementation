package tasks

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

const (
	TypeEmailDelivery      = "email:delivery"
	TypeWelcomeEmail       = "email:welcome"
	TypePasswordResetEmail = "email:password_reset"
)

type EmailDeliveryPayload struct {
	RecipientEmail string `json:"recipient_email"`
	Subject        string `json:"subject"`
	Body           string `json:"body"`
}

func NewEmailDeliveryTask(recipientEmail, subject, body string) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailDeliveryPayload{
		RecipientEmail: recipientEmail,
		Subject:        subject,
		Body:           body,
	})
	if err != nil {
		panic("Failed to marshal email delivery payload: " + err.Error())
	}

	return asynq.NewTask(TypeEmailDelivery, payload), nil
}

func NewWelcomeEmailTask(recipientEmail, subject, body string) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailDeliveryPayload{
		RecipientEmail: recipientEmail,
		Subject:        subject,
		Body:           body,
	})
	if err != nil {
		panic("Failed to marshal welcome email payload: " + err.Error())
	}

	return asynq.NewTask(TypeWelcomeEmail, payload), nil
}

func NewPasswordResetEmailTask(recipientEmail, subject, body string) (*asynq.Task, error) {
	payload, err := json.Marshal(EmailDeliveryPayload{
		RecipientEmail: recipientEmail,
		Subject:        subject,
		Body:           body,
	})
	if err != nil {
		panic("Failed to marshal password reset email payload: " + err.Error())
	}

	return asynq.NewTask(TypePasswordResetEmail, payload), nil
}
